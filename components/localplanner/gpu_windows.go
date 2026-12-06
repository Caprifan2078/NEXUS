//go:build windows

package localplanner

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

const (
	displayDeviceMirroringDriver       = 0x00000008
	kmtQueryAdapterInfoGetSegmentSize = 3
)

type displayDeviceW struct {
	Cb           uint32
	DeviceName   [32]uint16
	DeviceString [128]uint16
	StateFlags   uint32
	DeviceID     [128]uint16
	DeviceKey    [128]uint16
}

type d3dkmtLUID struct {
	LowPart  uint32
	HighPart int32
}

type d3dkmtOpenAdapterFromGDI struct {
	DeviceName    [32]uint16
	Adapter       uint32
	AdapterLUID   d3dkmtLUID
	VidPnSourceID uint32
}

type d3dkmtQueryAdapterInfo struct {
	Adapter               uint32
	Type                  uint32
	PrivateDriverData     uintptr
	PrivateDriverDataSize uint32
}

type d3dkmtCloseAdapter struct {
	Adapter uint32
}

type d3dkmtSegmentSizeInfo struct {
	DedicatedVideoMemorySize  uint64
	DedicatedSystemMemorySize uint64
	SharedSystemMemorySize    uint64
}

type d3dkmtCalls struct {
	open  func(*d3dkmtOpenAdapterFromGDI) uint32
	query func(*d3dkmtQueryAdapterInfo, *d3dkmtSegmentSizeInfo) uint32
	close func(*d3dkmtCloseAdapter) uint32
}

var (
	enumDisplayDevicesW              = syscall.NewLazyDLL("user32.dll").NewProc("EnumDisplayDevicesW")
	d3dkmtOpenAdapterProc            = syscall.NewLazyDLL("gdi32.dll").NewProc("D3DKMTOpenAdapterFromGdiDisplayName")
	d3dkmtQueryAdapterInfoProc       = syscall.NewLazyDLL("gdi32.dll").NewProc("D3DKMTQueryAdapterInfo")
	d3dkmtCloseAdapterProc           = syscall.NewLazyDLL("gdi32.dll").NewProc("D3DKMTCloseAdapter")
)

func windowsD3DKMTCalls() d3dkmtCalls {
	if d3dkmtOpenAdapterProc.Find() != nil ||
		d3dkmtQueryAdapterInfoProc.Find() != nil ||
		d3dkmtCloseAdapterProc.Find() != nil {
		return d3dkmtCalls{}
	}
	return d3dkmtCalls{
		open: func(data *d3dkmtOpenAdapterFromGDI) uint32 {
			status, _, _ := d3dkmtOpenAdapterProc.Call(uintptr(unsafe.Pointer(data)))
			runtime.KeepAlive(data)
			return uint32(status)
		},
		query: func(data *d3dkmtQueryAdapterInfo, segments *d3dkmtSegmentSizeInfo) uint32 {
			status, _, _ := d3dkmtQueryAdapterInfoProc.Call(uintptr(unsafe.Pointer(data)))
			runtime.KeepAlive(data)
			runtime.KeepAlive(segments)
			return uint32(status)
		},
		close: func(data *d3dkmtCloseAdapter) uint32 {
			status, _, _ := d3dkmtCloseAdapterProc.Call(uintptr(unsafe.Pointer(data)))
			runtime.KeepAlive(data)
			return uint32(status)
		},
	}
}

// queryWindowsDedicatedVideoMemory reads the adapter's dedicated-video segment
// size. It does not report current usage or shared system memory as VRAM.
func queryWindowsDedicatedVideoMemory(deviceName [32]uint16, calls d3dkmtCalls) (uint64, bool, string) {
	if deviceName[0] == 0 || calls.open == nil || calls.query == nil || calls.close == nil {
		return 0, false, ""
	}
	opened := d3dkmtOpenAdapterFromGDI{DeviceName: deviceName}
	if status := calls.open(&opened); status != 0 || opened.Adapter == 0 {
		return 0, false, ""
	}
	luidKey := fmt.Sprintf("0x%08x_0x%08x", uint32(opened.AdapterLUID.HighPart), opened.AdapterLUID.LowPart)
	closed := d3dkmtCloseAdapter{Adapter: opened.Adapter}
	defer calls.close(&closed)

	var segments d3dkmtSegmentSizeInfo
	query := d3dkmtQueryAdapterInfo{
		Adapter:               opened.Adapter,
		Type:                  kmtQueryAdapterInfoGetSegmentSize,
		PrivateDriverData:     uintptr(unsafe.Pointer(&segments)),
		PrivateDriverDataSize: uint32(unsafe.Sizeof(segments)),
	}
	if status := calls.query(&query, &segments); status != 0 {
		runtime.KeepAlive(&segments)
		return 0, false, luidKey
	}
	runtime.KeepAlive(&segments)
	return segments.DedicatedVideoMemorySize, true, luidKey
}

func windowsDisplayAdapters(ctx context.Context) []GPUInfo {
	if ctx == nil {
		ctx = context.Background()
	}
	if ctx.Err() != nil {
		return []GPUInfo{}
	}
	calls := windowsD3DKMTCalls()
	adapters := make([]GPUInfo, 0, 2)
	seen := make(map[string]bool)
	for index := uint32(0); index < 32; index++ {
		if ctx.Err() != nil {
			break
		}
		var device displayDeviceW
		device.Cb = uint32(unsafe.Sizeof(device))
		result, _, _ := enumDisplayDevicesW.Call(
			0,
			uintptr(index),
			uintptr(unsafe.Pointer(&device)),
			0,
		)
		runtime.KeepAlive(&device)
		if result == 0 {
			break
		}
		if device.StateFlags&displayDeviceMirroringDriver != 0 {
			continue
		}
		name := strings.TrimSpace(syscall.UTF16ToString(device.DeviceString[:]))
		if name == "" || len(name) > 256 {
			continue
		}
		if isVirtualDisplayAdapter(name) {
			continue
		}
		key := strings.ToLower(name)
		if seen[key] {
			continue
		}
		seen[key] = true

		adapter := GPUInfo{
			Vendor: classifyAdapterVendor(name),
			Name:   name,
		}
		total, known, luid := queryWindowsDedicatedVideoMemory(device.DeviceName, calls)
		adapter.adapterLUID = luid
		if known {
			adapter.MemoryTotalBytes = total
			adapter.MemoryTotalKnown = true
		}
		adapters = append(adapters, adapter)
	}
	return adapters
}

func windowsAdaptersHaveDedicatedMemory(adapters []GPUInfo) bool {
	for _, adapter := range adapters {
		if adapter.MemoryTotalKnown {
			return true
		}
	}
	return false
}

func windowsGPUResult(gpus, adapters []GPUInfo, status, note string) ([]GPUInfo, string, string) {
	hasCapacity := windowsAdaptersHaveDedicatedMemory(adapters)
	hasAdditionalCapacity := false
	for _, adapter := range adapters {
		if adapter.Vendor != "NVIDIA" && adapter.MemoryTotalKnown {
			hasAdditionalCapacity = true
			break
		}
	}
	if len(gpus) > 0 {
		combined := mergeGPUAdapters(gpus, adapters)
		if len(combined) > len(gpus) {
			if hasAdditionalCapacity {
				return combined, "detected", "NVIDIA VRAM и текущая занятость измеряются через nvidia-smi; выделенная память дополнительных адаптеров получена через Windows D3DKMT, текущая занятость для них неизвестна."
			}
			return combined, "detected", "NVIDIA VRAM измеряется через nvidia-smi; дополнительные адаптеры обнаружены через Windows Display Devices без догадок о VRAM."
		}
		return gpus, status, note
	}
	if len(adapters) > 0 {
		if hasCapacity {
			return adapters, "detected", "Для адаптеров, где драйвер поддерживает запрос, размер выделенной видеопамяти получен через Windows D3DKMT; текущая занятость VRAM этим запросом не измеряется."
		}
		return adapters, "detected", "Имена графических адаптеров получены через Windows Display Devices; этот источник не измеряет VRAM."
	}
	return gpus, status, note
}

func detectGPUs(ctx context.Context) ([]GPUInfo, string, string) {
	gpus, status, note := detectNvidiaGPUs(ctx)
	adapters := windowsDisplayAdapters(ctx)
	return windowsGPUResult(gpus, adapters, status, note)
}
