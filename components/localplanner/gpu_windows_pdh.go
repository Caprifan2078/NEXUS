//go:build windows

package localplanner

import (
	"context"
	"encoding/binary"
	"fmt"
	"math"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const (
	pdhFormatDouble      = 0x00000200
	pdhFormatLarge       = 0x00000400
	pdhStatusMoreData    = 0x800007D2
	pdhStatusValidData   = 0
	pdhStatusNewData     = 1
	pdhMaxBufferBytes    = 1 << 20
	pdhMaxCounterItems   = 4096
	gpuPDHSampleInterval = time.Second
)

type pdhFormattedCounterValue struct {
	Status uint32
	_      uint32
	Value  [8]byte
}

type pdhFormattedCounterValueItem struct {
	Name  *uint16
	Value pdhFormattedCounterValue
}

type pdhCounterValue struct {
	Name        string
	Status      uint32
	LargeValue  int64
	DoubleValue float64
}

type pdhCalls struct {
	openQuery   func(*uintptr) uint32
	addCounter  func(uintptr, string, *uintptr) uint32
	collect     func(uintptr) uint32
	getArray    func(uintptr, uint32, *uint32, *uint32, unsafe.Pointer) uint32
	closeQuery  func(uintptr) uint32
}

var (
	pdhOpenQueryProc                 = syscall.NewLazyDLL("pdh.dll").NewProc("PdhOpenQueryW")
	pdhAddEnglishCounterProc         = syscall.NewLazyDLL("pdh.dll").NewProc("PdhAddEnglishCounterW")
	pdhCollectQueryDataProc          = syscall.NewLazyDLL("pdh.dll").NewProc("PdhCollectQueryData")
	pdhGetFormattedCounterArrayProc  = syscall.NewLazyDLL("pdh.dll").NewProc("PdhGetFormattedCounterArrayW")
	pdhCloseQueryProc                = syscall.NewLazyDLL("pdh.dll").NewProc("PdhCloseQuery")
)

func windowsPDHCalls() pdhCalls {
	if pdhOpenQueryProc.Find() != nil ||
		pdhAddEnglishCounterProc.Find() != nil ||
		pdhCollectQueryDataProc.Find() != nil ||
		pdhGetFormattedCounterArrayProc.Find() != nil ||
		pdhCloseQueryProc.Find() != nil {
		return pdhCalls{}
	}
	return pdhCalls{
		openQuery: func(query *uintptr) uint32 {
			status, _, _ := pdhOpenQueryProc.Call(0, 0, uintptr(unsafe.Pointer(query)))
			runtime.KeepAlive(query)
			return uint32(status)
		},
		addCounter: func(query uintptr, path string, counter *uintptr) uint32 {
			pathPointer, err := syscall.UTF16PtrFromString(path)
			if err != nil {
				return 87 // ERROR_INVALID_PARAMETER
			}
			status, _, _ := pdhAddEnglishCounterProc.Call(
				query,
				uintptr(unsafe.Pointer(pathPointer)),
				0,
				uintptr(unsafe.Pointer(counter)),
			)
			runtime.KeepAlive(pathPointer)
			runtime.KeepAlive(counter)
			return uint32(status)
		},
		collect: func(query uintptr) uint32 {
			status, _, _ := pdhCollectQueryDataProc.Call(query)
			return uint32(status)
		},
		getArray: func(counter uintptr, format uint32, bufferSize, itemCount *uint32, buffer unsafe.Pointer) uint32 {
			status, _, _ := pdhGetFormattedCounterArrayProc.Call(
				counter,
				uintptr(format),
				uintptr(unsafe.Pointer(bufferSize)),
				uintptr(unsafe.Pointer(itemCount)),
				uintptr(buffer),
			)
			runtime.KeepAlive(bufferSize)
			runtime.KeepAlive(itemCount)
			runtime.KeepAlive(buffer)
			return uint32(status)
		},
		closeQuery: func(query uintptr) uint32 {
			status, _, _ := pdhCloseQueryProc.Call(query)
			return uint32(status)
		},
	}
}

func readWindowsPDHCounterArray(calls pdhCalls, counter uintptr, format uint32) []pdhCounterValue {
	if counter == 0 || calls.getArray == nil {
		return nil
	}
	for attempt := 0; attempt < 2; attempt++ {
		var bufferSize, itemCount uint32
		status := calls.getArray(counter, format, &bufferSize, &itemCount, nil)
		if status != pdhStatusMoreData || bufferSize == 0 || bufferSize > pdhMaxBufferBytes {
			return nil
		}
		buffer := make([]byte, int(bufferSize))
		status = calls.getArray(counter, format, &bufferSize, &itemCount, unsafe.Pointer(&buffer[0]))
		runtime.KeepAlive(buffer)
		if status == pdhStatusMoreData {
			continue
		}
		if status != 0 || itemCount > pdhMaxCounterItems || bufferSize > uint32(len(buffer)) {
			return nil
		}
		itemSize := uint32(unsafe.Sizeof(pdhFormattedCounterValueItem{}))
		if itemCount > 0 && (bufferSize < itemCount*itemSize || bufferSize > pdhMaxBufferBytes) {
			return nil
		}
		if itemCount == 0 {
			return []pdhCounterValue{}
		}
		items := unsafe.Slice(
			(*pdhFormattedCounterValueItem)(unsafe.Pointer(&buffer[0])),
			int(itemCount),
		)
		values := make([]pdhCounterValue, 0, itemCount)
		for _, item := range items {
			if item.Name == nil ||
				(item.Value.Status != pdhStatusValidData && item.Value.Status != pdhStatusNewData) {
				continue
			}
			name := syscall.UTF16PtrToString(item.Name)
			if name == "" || len(name) > 512 {
				continue
			}
			value := pdhCounterValue{Name: name, Status: item.Value.Status}
			raw := binary.LittleEndian.Uint64(item.Value.Value[:])
			if format&pdhFormatLarge != 0 {
				value.LargeValue = int64(raw)
			}
			if format&pdhFormatDouble != 0 {
				value.DoubleValue = math.Float64frombits(raw)
			}
			values = append(values, value)
		}
		runtime.KeepAlive(buffer)
		return values
	}
	return nil
}

func parseWindowsPDHLUID(instance string) (string, bool) {
	lower := strings.ToLower(instance)
	index := strings.Index(lower, "luid_")
	if index < 0 {
		return "", false
	}
	parts := strings.Split(lower[index+len("luid_"):], "_")
	if len(parts) < 2 || !strings.HasPrefix(parts[0], "0x") || !strings.HasPrefix(parts[1], "0x") {
		return "", false
	}
	high, errHigh := strconv.ParseUint(strings.TrimPrefix(parts[0], "0x"), 16, 32)
	low, errLow := strconv.ParseUint(strings.TrimPrefix(parts[1], "0x"), 16, 32)
	if errHigh != nil || errLow != nil {
		return "", false
	}
	return fmt.Sprintf("0x%08x_0x%08x", uint32(high), uint32(low)), true
}

func parseWindowsPDHEngineInstance(instance string) (string, string, bool) {
	parts := strings.Split(strings.ToLower(instance), "_")
	luidIndex, physicalIndex, engineIndex, engineTypeIndex := -1, -1, -1, -1
	for index, part := range parts {
		switch part {
		case "luid":
			luidIndex = index
		case "phys":
			physicalIndex = index
		case "eng":
			engineIndex = index
		case "engtype":
			engineTypeIndex = index
		}
	}
	if luidIndex < 0 || luidIndex+2 >= len(parts) ||
		physicalIndex < luidIndex+3 || physicalIndex+1 >= len(parts) ||
		engineIndex < physicalIndex+2 || engineIndex+1 >= len(parts) ||
		engineTypeIndex < engineIndex+2 || engineTypeIndex+1 >= len(parts) {
		return "", "", false
	}
	luid, ok := parseWindowsPDHLUID("luid_" + parts[luidIndex+1] + "_" + parts[luidIndex+2])
	if !ok {
		return "", "", false
	}
	if _, err := strconv.Atoi(parts[physicalIndex+1]); err != nil {
		return "", "", false
	}
	if _, err := strconv.Atoi(parts[engineIndex+1]); err != nil {
		return "", "", false
	}
	engineKey := "phys_" + parts[physicalIndex+1] + "_eng_" + parts[engineIndex+1] + "_engtype_" + parts[engineTypeIndex+1]
	return luid, engineKey, true
}

// applyWindowsPDHValues joins system-wide adapter-memory and GPU-engine
// counters to adapters by the exact WDDM LUID returned by D3DKMT.
func applyWindowsPDHValues(adapters []GPUInfo, memoryItems, engineItems []pdhCounterValue) {
	usageByLUID := make(map[string]uint64)
	invalidUsage := make(map[string]bool)
	for _, item := range memoryItems {
		luid, ok := parseWindowsPDHLUID(item.Name)
		if !ok {
			continue
		}
		if item.LargeValue < 0 {
			delete(usageByLUID, luid)
			invalidUsage[luid] = true
			continue
		}
		if invalidUsage[luid] {
			continue
		}
		used := uint64(item.LargeValue)
		current := usageByLUID[luid]
		if used > ^uint64(0)-current {
			delete(usageByLUID, luid)
			invalidUsage[luid] = true
			continue
		}
		usageByLUID[luid] = current + used
	}
	for index := range adapters {
		luid := adapters[index].adapterLUID
		used, ok := usageByLUID[luid]
		if !ok || luid == "" {
			continue
		}
		if adapters[index].MemoryTotalKnown && used > adapters[index].MemoryTotalBytes {
			continue
		}
		adapters[index].MemoryUsedBytes = used
		adapters[index].MemoryUsageKnown = true
		if adapters[index].MemoryTotalKnown {
			adapters[index].MemoryFreeBytes = adapters[index].MemoryTotalBytes - used
			adapters[index].MemoryKnown = true
		}
	}

	engineUsage := make(map[string]map[string]float64)
	for _, item := range engineItems {
		luid, engineKey, ok := parseWindowsPDHEngineInstance(item.Name)
		if !ok || math.IsNaN(item.DoubleValue) || math.IsInf(item.DoubleValue, 0) ||
			item.DoubleValue < 0 || item.DoubleValue > 100 {
			continue
		}
		if engineUsage[luid] == nil {
			engineUsage[luid] = make(map[string]float64)
		}
		engineUsage[luid][engineKey] += item.DoubleValue
	}
	for index := range adapters {
		engines := engineUsage[adapters[index].adapterLUID]
		var busiest float64
		found := false
		for _, usage := range engines {
			if usage > busiest {
				busiest = usage
			}
			found = true
		}
		if !found {
			continue
		}
		if busiest > 100 {
			busiest = 100
		}
		adapters[index].UtilizationPercent = int(math.Round(busiest))
		adapters[index].UtilizationKnown = true
	}
}

func applyWindowsPDHTelemetry(ctx context.Context, adapters []GPUInfo) {
	if len(adapters) == 0 {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if ctx.Err() != nil {
		return
	}
	calls := windowsPDHCalls()
	if calls.openQuery == nil || calls.addCounter == nil || calls.collect == nil ||
		calls.getArray == nil || calls.closeQuery == nil {
		return
	}
	var query uintptr
	if calls.openQuery(&query) != 0 || query == 0 {
		return
	}
	defer calls.closeQuery(query)

	var memoryCounter, engineCounter uintptr
	if calls.addCounter(query, "\\GPU Adapter Memory(*)\\Dedicated Usage", &memoryCounter) != 0 {
		memoryCounter = 0
	}
	if calls.addCounter(query, "\\GPU Engine(*)\\Utilization Percentage", &engineCounter) != 0 {
		engineCounter = 0
	}
	if memoryCounter == 0 && engineCounter == 0 {
		return
	}
	if calls.collect(query) != 0 {
		return
	}
	var memoryItems []pdhCounterValue
	if memoryCounter != 0 {
		memoryItems = readWindowsPDHCounterArray(calls, memoryCounter, pdhFormatLarge)
	}
	if engineCounter == 0 {
		applyWindowsPDHValues(adapters, memoryItems, nil)
		return
	}

	// GPU Engine utilization is a rate counter; Windows requires two samples
	// at least one second apart. Adapter-memory usage is a gauge and is kept
	// even if the caller cancels before the second sample.
	timer := time.NewTimer(gpuPDHSampleInterval)
	select {
	case <-ctx.Done():
		if !timer.Stop() {
			select {
			case <-timer.C:
			default:
			}
		}
		applyWindowsPDHValues(adapters, memoryItems, nil)
		return
	case <-timer.C:
	}
	if ctx.Err() != nil || calls.collect(query) != 0 {
		applyWindowsPDHValues(adapters, memoryItems, nil)
		return
	}
	if memoryCounter != 0 && len(memoryItems) == 0 {
		memoryItems = readWindowsPDHCounterArray(calls, memoryCounter, pdhFormatLarge)
	}
	engineItems := readWindowsPDHCounterArray(calls, engineCounter, pdhFormatDouble)
	applyWindowsPDHValues(adapters, memoryItems, engineItems)
}
