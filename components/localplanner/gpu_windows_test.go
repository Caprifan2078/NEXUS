//go:build windows

package localplanner

import (
	"context"
	"encoding/binary"
	"math"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

func TestWindowsDisplayAdapterEnumerationIsBoundedAndCapacityOnly(t *testing.T) {
	adapters := windowsDisplayAdapters(context.Background())
	if len(adapters) > 32 {
		t.Fatalf("enumerated %d adapters; cap is 32", len(adapters))
	}
	for _, adapter := range adapters {
		if adapter.Name == "" || len(adapter.Name) > 256 {
			t.Fatalf("invalid adapter name: %+v", adapter)
		}
		if adapter.MemoryKnown || adapter.MemoryUsageKnown || adapter.UtilizationKnown {
			t.Fatalf("D3DKMT capacity query must not invent live usage: %+v", adapter)
		}
		if !adapter.MemoryTotalKnown && adapter.MemoryTotalBytes != 0 {
			t.Fatalf("unknown dedicated capacity must remain zero: %+v", adapter)
		}
		if !adapter.MemoryKnown && (adapter.MemoryFreeBytes != 0 || adapter.MemoryUsedBytes != 0) {
			t.Fatalf("D3DKMT capacity must not invent live usage: %+v", adapter)
		}
	}
}

func TestWindowsGPUResultDoesNotClaimNVIDIAMetricsForNameOnlyFallback(t *testing.T) {
	adapters := []GPUInfo{{Vendor: "AMD", Name: "AMD Radeon"}}
	gpus, status, note := windowsGPUResult(nil, adapters, "unsupported", "nvidia-smi недоступен.")
	if status != "detected" || len(gpus) != 1 || gpus[0].Vendor != "AMD" {
		t.Fatalf("unexpected adapter fallback: status=%q gpus=%+v", status, gpus)
	}
	if strings.Contains(note, "NVIDIA VRAM измеряется") {
		t.Fatalf("fallback note falsely claims NVIDIA measurements: %q", note)
	}
	if !strings.Contains(note, "метрики памяти и загрузки недоступны") {
		t.Fatalf("fallback should explain name-only telemetry: %q", note)
	}
}

func TestWindowsGPUResultExplainsMixedMeasuredAndNameOnlyAdapters(t *testing.T) {
	measured := []GPUInfo{{Vendor: "NVIDIA", Name: "GeForce RTX", MemoryKnown: true, MemoryTotalKnown: true, MemoryUsageKnown: true}}
	adapters := []GPUInfo{{Vendor: "NVIDIA", Name: "NVIDIA PCI adapter"}, {Vendor: "Intel", Name: "Intel Arc"}}
	gpus, status, note := windowsGPUResult(measured, adapters, "detected", "nvidia-smi")
	if status != "detected" || len(gpus) != 2 || gpus[0].Vendor != "NVIDIA" || gpus[1].Vendor != "Intel" {
		t.Fatalf("unexpected mixed adapter result: status=%q gpus=%+v", status, gpus)
	}
	if !strings.Contains(note, "NVIDIA: nvidia-smi") {
		t.Fatalf("mixed result should identify measured NVIDIA data: %q", note)
	}
}

func TestQueryWindowsDedicatedVideoMemoryUsesD3DKMTAndClosesHandle(t *testing.T) {
	var deviceName [32]uint16
	deviceName[0] = '\\'
	deviceName[1] = '\\'
	deviceName[2] = '.'
	deviceName[3] = '\\'
	deviceName[4] = 'D'
	deviceName[5] = 'I'
	deviceName[6] = 'S'
	deviceName[7] = 'P'
	deviceName[8] = 'L'
	deviceName[9] = 'A'
	deviceName[10] = 'Y'
	deviceName[11] = '1'

	opened, queried, closed := false, false, false
	calls := d3dkmtCalls{
		open: func(data *d3dkmtOpenAdapterFromGDI) uint32 {
			opened = true
			if data.DeviceName != deviceName {
				t.Fatalf("unexpected GDI display name: %+v", data.DeviceName)
			}
			data.Adapter = 77
			data.AdapterLUID = d3dkmtLUID{LowPart: 0xD3A0, HighPart: 0}
			return 0
		},
		query: func(data *d3dkmtQueryAdapterInfo, segments *d3dkmtSegmentSizeInfo) uint32 {
			queried = true
			if data.Adapter != 77 || data.Type != kmtQueryAdapterInfoGetSegmentSize {
				t.Fatalf("unexpected adapter query: %+v", data)
			}
			if data.PrivateDriverDataSize != uint32(unsafe.Sizeof(d3dkmtSegmentSizeInfo{})) {
				t.Fatalf("wrong segment buffer size: %d", data.PrivateDriverDataSize)
			}
			if data.PrivateDriverData == 0 {
				t.Fatal("D3DKMT query received a nil output buffer")
			}
			segments.DedicatedVideoMemorySize = 8 * 1024 * 1024 * 1024
			segments.SharedSystemMemorySize = 32 * 1024 * 1024 * 1024
			return 0
		},
		close: func(data *d3dkmtCloseAdapter) uint32 {
			closed = true
			if data.Adapter != 77 {
				t.Fatalf("closed unexpected adapter handle: %+v", data)
			}
			return 0
		},
	}

	total, known, luid := queryWindowsDedicatedVideoMemory(deviceName, calls)
	if !opened || !queried || !closed {
		t.Fatalf("D3DKMT lifecycle incomplete: opened=%v queried=%v closed=%v", opened, queried, closed)
	}
	if !known || total != 8*1024*1024*1024 || luid != "0x00000000_0x0000d3a0" {
		t.Fatalf("unexpected dedicated video memory: total=%d known=%v luid=%q", total, known, luid)
	}
}

func TestQueryWindowsDedicatedVideoMemoryClosesAdapterWhenQueryFails(t *testing.T) {
	var deviceName [32]uint16
	deviceName[0] = 'D'
	closed := false
	calls := d3dkmtCalls{
		open: func(data *d3dkmtOpenAdapterFromGDI) uint32 {
			data.Adapter = 9
			data.AdapterLUID = d3dkmtLUID{LowPart: 9, HighPart: 0}
			return 0
		},
		query: func(data *d3dkmtQueryAdapterInfo, segments *d3dkmtSegmentSizeInfo) uint32 { return 0xC000000D },
		close: func(data *d3dkmtCloseAdapter) uint32 {
			closed = true
			if data.Adapter != 9 {
				t.Fatalf("unexpected adapter close: %+v", data)
			}
			return 0
		},
	}
	if total, known, luid := queryWindowsDedicatedVideoMemory(deviceName, calls); known || total != 0 || luid != "0x00000000_0x00000009" {
		t.Fatalf("failed query must not report memory: total=%d known=%v", total, known)
	}
	if !closed {
		t.Fatal("adapter handle leaked after failed query")
	}
}

func TestQueryWindowsDedicatedVideoMemoryRejectsOpenFailureAndEmptyName(t *testing.T) {
	var deviceName [32]uint16
	called := false
	calls := d3dkmtCalls{
		open: func(data *d3dkmtOpenAdapterFromGDI) uint32 {
			called = true
			return 0xC000000D
		},
		query: func(data *d3dkmtQueryAdapterInfo, segments *d3dkmtSegmentSizeInfo) uint32 {
			t.Fatal("query must not run after open failure")
			return 0
		},
		close: func(data *d3dkmtCloseAdapter) uint32 {
			t.Fatal("close must not run without an opened adapter")
			return 0
		},
	}
	if total, known, luid := queryWindowsDedicatedVideoMemory(deviceName, calls); known || total != 0 || luid != "" {
		t.Fatalf("empty GDI name must remain unknown: total=%d known=%v", total, known)
	}
	if called {
		t.Fatal("empty GDI name should not call D3DKMT")
	}
	deviceName[0] = 'D'
	if total, known, luid := queryWindowsDedicatedVideoMemory(deviceName, calls); known || total != 0 || luid != "" {
		t.Fatalf("failed adapter open must remain unknown: total=%d known=%v", total, known)
	}
}

func TestQueryWindowsDedicatedVideoMemoryPreservesKnownZeroForIntegratedGPU(t *testing.T) {
	var deviceName [32]uint16
	deviceName[0] = 'D'
	calls := d3dkmtCalls{
		open: func(data *d3dkmtOpenAdapterFromGDI) uint32 {
			data.Adapter = 11
			data.AdapterLUID = d3dkmtLUID{LowPart: 11, HighPart: 1}
			return 0
		},
		query: func(data *d3dkmtQueryAdapterInfo, segments *d3dkmtSegmentSizeInfo) uint32 { return 0 },
		close: func(data *d3dkmtCloseAdapter) uint32 { return 0 },
	}
	total, known, luid := queryWindowsDedicatedVideoMemory(deviceName, calls)
	if !known || total != 0 || luid != "0x00000001_0x0000000b" {
		t.Fatalf("successful zero dedicated VRAM query should be known: total=%d known=%v", total, known)
	}
}

func TestWindowsGPUResultExplainsD3DKMTCapacityWithoutLiveUsage(t *testing.T) {
	adapters := []GPUInfo{{Vendor: "AMD", Name: "AMD Radeon", MemoryTotalBytes: 8 * 1024 * 1024 * 1024, MemoryTotalKnown: true}}
	gpus, status, note := windowsGPUResult(nil, adapters, "unsupported", "nvidia-smi unavailable")
	if status != "detected" || len(gpus) != 1 || !gpus[0].MemoryTotalKnown {
		t.Fatalf("dedicated capacity was lost: status=%q gpus=%+v", status, gpus)
	}
	if !strings.Contains(note, "Windows D3DKMT") || !strings.Contains(note, "текущая занятость") {
		t.Fatalf("status must distinguish capacity from live usage: %q", note)
	}
}

func TestD3DKMTStructuresMatchWindowsABI(t *testing.T) {
	var opened d3dkmtOpenAdapterFromGDI
	if unsafe.Offsetof(opened.Adapter) != 64 ||
		unsafe.Offsetof(opened.AdapterLUID) != 68 ||
		unsafe.Offsetof(opened.VidPnSourceID) != 76 ||
		unsafe.Sizeof(opened) != 80 {
		t.Fatalf("unexpected D3DKMT_OPENADAPTERFROMGDIDISPLAYNAME layout: size=%d adapter=%d luid=%d source=%d",
			unsafe.Sizeof(opened), unsafe.Offsetof(opened.Adapter), unsafe.Offsetof(opened.AdapterLUID), unsafe.Offsetof(opened.VidPnSourceID))
	}
	var query d3dkmtQueryAdapterInfo
	wantPointerOffset := uintptr(8)
	wantSizeOffset := wantPointerOffset + unsafe.Sizeof(uintptr(0))
	wantQuerySize := wantSizeOffset + unsafe.Sizeof(uint32(0))
	if remainder := wantQuerySize % unsafe.Alignof(uintptr(0)); remainder != 0 {
		wantQuerySize += unsafe.Alignof(uintptr(0)) - remainder
	}
	if unsafe.Offsetof(query.PrivateDriverData) != wantPointerOffset ||
		unsafe.Offsetof(query.PrivateDriverDataSize) != wantSizeOffset ||
		unsafe.Sizeof(query) != wantQuerySize {
		t.Fatalf("unexpected D3DKMT_QUERYADAPTERINFO layout: size=%d pointer=%d dataSize=%d",
			unsafe.Sizeof(query), unsafe.Offsetof(query.PrivateDriverData), unsafe.Offsetof(query.PrivateDriverDataSize))
	}
	var segments d3dkmtSegmentSizeInfo
	if unsafe.Offsetof(segments.DedicatedSystemMemorySize) != 8 ||
		unsafe.Offsetof(segments.SharedSystemMemorySize) != 16 ||
		unsafe.Sizeof(segments) != 24 {
		t.Fatalf("unexpected D3DKMT_SEGMENTSIZEINFO layout: %+v size=%d", segments, unsafe.Sizeof(segments))
	}
}

func TestParseWindowsPDHLUIDAndEngineInstance(t *testing.T) {
	luid, ok := parseWindowsPDHLUID("pid_1234_luid_0x00000001_0x0000000B_phys_0_eng_0_engtype_3D")
	if !ok || luid != "0x00000001_0x0000000b" {
		t.Fatalf("unexpected normalized LUID: %q ok=%v", luid, ok)
	}
	engineLUID, engine, ok := parseWindowsPDHEngineInstance(
		"pid_1234_luid_0x00000001_0x0000000B_phys_2_eng_7_engtype_Compute",
	)
	if !ok || engineLUID != luid || engine != "phys_2_eng_7_engtype_compute" {
		t.Fatalf("unexpected engine identity: luid=%q engine=%q ok=%v", engineLUID, engine, ok)
	}
	for _, invalid := range []string{"", "luid_0xZZ_0x0000000b_phys_0", "gpu_0"} {
		if _, ok := parseWindowsPDHLUID(invalid); ok {
			t.Fatalf("invalid LUID accepted: %q", invalid)
		}
	}
	if _, _, ok := parseWindowsPDHEngineInstance("pid_1_luid_0x0_0x1_phys_x_eng_0_engtype_3D"); ok {
		t.Fatal("invalid physical engine index accepted")
	}
}

func TestApplyWindowsPDHValuesMapsSystemUsageAndBusiestEngineByLUID(t *testing.T) {
	const gib = uint64(1024 * 1024 * 1024)
	adapters := []GPUInfo{
		{Vendor: "AMD", Name: "AMD Radeon", adapterLUID: "0x00000000_0x0000d3a0", MemoryTotalBytes: 8 * gib, MemoryTotalKnown: true},
		{Vendor: "Intel", Name: "Intel UHD", adapterLUID: "0x00000001_0x0000000b", MemoryTotalKnown: true},
	}
	memory := []pdhCounterValue{
		{Name: "luid_0x00000000_0x0000d3a0_phys_0", LargeValue: int64(gib)},
		{Name: "luid_0x00000000_0x0000d3a0_phys_1", LargeValue: int64(gib)},
		{Name: "luid_0x00000001_0x0000000b_phys_0", LargeValue: 0},
		{Name: "luid_0x00000009_0x00000009_phys_0", LargeValue: int64(gib)},
		{Name: "luid_0x00000000_0x0000d3a0_phys_2", LargeValue: -1},
	}
	engines := []pdhCounterValue{
		{Name: "pid_10_luid_0x00000000_0x0000d3a0_phys_0_eng_0_engtype_3D", DoubleValue: 45},
		{Name: "pid_20_luid_0x00000000_0x0000d3a0_phys_0_eng_0_engtype_3D", DoubleValue: 30},
		{Name: "pid_10_luid_0x00000000_0x0000d3a0_phys_0_eng_1_engtype_Compute", DoubleValue: 50},
		{Name: "pid_99_luid_0x00000000_0x0000d3a0_phys_0_eng_0_engtype_Copy", DoubleValue: 40},
		{Name: "pid_30_luid_0x00000001_0x0000000b_phys_0_eng_0_engtype_3D", DoubleValue: 12},
		{Name: "pid_40_luid_0x00000001_0x0000000b_phys_0_eng_1_engtype_Copy", DoubleValue: 101},
	}
	applyWindowsPDHValues(adapters, memory, engines)

	amd := adapters[0]
	if !amd.MemoryKnown || !amd.MemoryTotalKnown || !amd.MemoryUsageKnown ||
		amd.MemoryUsedBytes != 2*gib || amd.MemoryFreeBytes != 6*gib {
		t.Fatalf("AMD dedicated usage was not mapped and summed correctly: %+v", amd)
	}
	if !amd.UtilizationKnown || amd.UtilizationPercent != 75 {
		t.Fatalf("AMD busiest-engine utilization should sum PIDs per engine then take max: %+v", amd)
	}
	intel := adapters[1]
	if !intel.MemoryKnown || !intel.MemoryUsageKnown || intel.MemoryUsedBytes != 0 ||
		intel.MemoryFreeBytes != 0 || !intel.UtilizationKnown || intel.UtilizationPercent != 12 {
		t.Fatalf("known-zero Intel dedicated memory or engine usage was lost: %+v", intel)
	}
}

func TestApplyWindowsPDHValuesRejectsUsageAboveCapacity(t *testing.T) {
	adapters := []GPUInfo{{
		Vendor: "AMD", Name: "AMD Radeon", adapterLUID: "0x00000000_0x00000001",
		MemoryTotalBytes: 1024, MemoryTotalKnown: true,
	}}
	memory := []pdhCounterValue{{Name: "luid_0x00000000_0x00000001_phys_0", LargeValue: 2048}}
	applyWindowsPDHValues(adapters, memory, nil)
	if adapters[0].MemoryUsageKnown || adapters[0].MemoryKnown || adapters[0].MemoryUsedBytes != 0 {
		t.Fatalf("usage above the dedicated capacity must remain unknown: %+v", adapters[0])
	}
}

func TestApplyWindowsPDHValuesCanReportUsageWithoutKnownCapacity(t *testing.T) {
	adapters := []GPUInfo{{Vendor: "Intel", Name: "Intel Arc", adapterLUID: "0x00000000_0x00000002"}}
	memory := []pdhCounterValue{{Name: "luid_0x00000000_0x00000002_phys_0", LargeValue: 512 * 1024 * 1024}}
	applyWindowsPDHValues(adapters, memory, nil)
	if !adapters[0].MemoryUsageKnown || adapters[0].MemoryKnown ||
		adapters[0].MemoryUsedBytes != 512*1024*1024 || adapters[0].MemoryTotalKnown {
		t.Fatalf("valid usage without capacity should remain separately available: %+v", adapters[0])
	}
}

func TestApplyWindowsPDHValuesRejectsMalformedAndNonFiniteCounters(t *testing.T) {
	adapters := []GPUInfo{{
		Vendor: "AMD", Name: "AMD Radeon", adapterLUID: "0x00000000_0x00000003",
		MemoryTotalBytes: 8 * 1024 * 1024 * 1024, MemoryTotalKnown: true,
	}}
	memory := []pdhCounterValue{
		{Name: "luid_0x00000000_0x00000003_phys_0", LargeValue: -1},
		{Name: "luid_0x00000000_0x00000003_phys_1", LargeValue: 4096},
		{Name: "not-a-luid", LargeValue: 4096},
	}
	engines := []pdhCounterValue{
		{Name: "pid_1_luid_0x00000000_0x00000003_phys_0_eng_0_engtype_3D", DoubleValue: math.NaN()},
		{Name: "pid_2_luid_0x00000000_0x00000003_phys_0_eng_1_engtype_3D", DoubleValue: math.Inf(1)},
		{Name: "pid_3_luid_0x00000000_0x00000003_phys_0_eng_2_engtype_3D", DoubleValue: 101},
		{Name: "pid_4_luid_0x00000000_0x00000003_phys_0_eng_3_engtype_3D", DoubleValue: -1},
		{Name: "bad-engine-instance", DoubleValue: 50},
	}
	applyWindowsPDHValues(adapters, memory, engines)
	if adapters[0].MemoryUsageKnown || adapters[0].UtilizationKnown {
		t.Fatalf("malformed PDH counters must not become telemetry: %+v", adapters[0])
	}
}

func TestReadWindowsPDHCounterArrayDecodesFormattedValue(t *testing.T) {
	name, err := syscall.StringToUTF16("luid_0x00000000_0x0000d3a0_phys_0")
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	fake := pdhCalls{
		getArray: func(_ uintptr, format uint32, bufferSize, itemCount *uint32, buffer unsafe.Pointer) uint32 {
			calls++
			if format != pdhFormatLarge {
				t.Fatalf("unexpected PDH format: %#x", format)
			}
			*bufferSize = uint32(unsafe.Sizeof(pdhFormattedCounterValueItem{}))
			*itemCount = 1
			if buffer == nil {
				return pdhStatusMoreData
			}
			items := unsafe.Slice((*pdhFormattedCounterValueItem)(buffer), 1)
			items[0].Name = &name[0]
			items[0].Value.Status = pdhStatusValidData
			binary.LittleEndian.PutUint64(items[0].Value.Value[:], 4096)
			return 0
		},
	}
	values := readWindowsPDHCounterArray(fake, 1, pdhFormatLarge)
	if calls != 2 || len(values) != 1 || values[0].Name != syscall.UTF16ToString(name) || values[0].LargeValue != 4096 {
		t.Fatalf("formatted PDH value decoded incorrectly: calls=%d values=%+v", calls, values)
	}
}

func TestPDHFormattedCounterValueMatchesWindowsABI(t *testing.T) {
	var item pdhFormattedCounterValueItem
	if unsafe.Offsetof(item.Value) != unsafe.Sizeof(uintptr(0)) ||
		unsafe.Offsetof(item.Value.Value) != 8 ||
		unsafe.Sizeof(item.Value) != 16 ||
		unsafe.Sizeof(item) != 24 {
		t.Fatalf("unexpected PDH formatted value layout: item=%d value=%d valueOffset=%d",
			unsafe.Sizeof(item), unsafe.Sizeof(item.Value), unsafe.Offsetof(item.Value.Value))
	}
}

func TestWindowsGPUResultExplainsSystemWidePDHUsageAndEngineLoad(t *testing.T) {
	adapters := []GPUInfo{{
		Vendor: "AMD", Name: "AMD Radeon",
		MemoryTotalBytes: 8 * 1024 * 1024 * 1024, MemoryTotalKnown: true,
		MemoryUsedBytes: 2 * 1024 * 1024 * 1024, MemoryFreeBytes: 6 * 1024 * 1024 * 1024,
		MemoryUsageKnown: true, MemoryKnown: true,
		UtilizationPercent: 73, UtilizationKnown: true,
	}}
	gpus, status, note := windowsGPUResult(nil, adapters, "unsupported", "nvidia-smi unavailable")
	if status != "detected" || len(gpus) != 1 || !gpus[0].MemoryKnown || !gpus[0].UtilizationKnown {
		t.Fatalf("complete PDH telemetry was lost: status=%q gpus=%+v", status, gpus)
	}
	if !strings.Contains(note, "PDH") || !strings.Contains(note, "системная занятость") ||
		!strings.Contains(note, "наиболее занятому GPU engine") {
		t.Fatalf("status should describe system-wide usage and busiest engine: %q", note)
	}
}

func TestWindowsGPUResultExplainsPDHForAdditionalAdaptersAlongsideNVIDIA(t *testing.T) {
	measured := []GPUInfo{{Vendor: "NVIDIA", Name: "GeForce RTX", MemoryKnown: true, MemoryTotalKnown: true, MemoryUsageKnown: true}}
	adapters := []GPUInfo{{
		Vendor: "NVIDIA", Name: "NVIDIA display adapter",
	}, {
		Vendor: "AMD", Name: "AMD Radeon", adapterLUID: "0x00000000_0x00000002",
		MemoryTotalBytes: 8 * 1024 * 1024 * 1024, MemoryTotalKnown: true,
		MemoryUsedBytes: 2 * 1024 * 1024 * 1024, MemoryFreeBytes: 6 * 1024 * 1024 * 1024,
		MemoryUsageKnown: true, MemoryKnown: true,
		UtilizationPercent: 40, UtilizationKnown: true,
	}}
	gpus, status, note := windowsGPUResult(measured, adapters, "detected", "nvidia-smi")
	if status != "detected" || len(gpus) != 2 || gpus[1].Vendor != "AMD" {
		t.Fatalf("hybrid telemetry was not merged: status=%q gpus=%+v", status, gpus)
	}
	if !strings.Contains(note, "NVIDIA: nvidia-smi") || !strings.Contains(note, "Windows D3DKMT") ||
		!strings.Contains(note, "PDH") {
		t.Fatalf("hybrid status should name each telemetry source: %q", note)
	}
}

func TestQueryWindowsDedicatedVideoMemoryDoesNotInventZeroLUID(t *testing.T) {
	var deviceName [32]uint16
	deviceName[0] = 'D'
	calls := d3dkmtCalls{
		open: func(data *d3dkmtOpenAdapterFromGDI) uint32 {
			data.Adapter = 13
			return 0
		},
		query: func(_ *d3dkmtQueryAdapterInfo, segments *d3dkmtSegmentSizeInfo) uint32 {
			segments.DedicatedVideoMemorySize = 4 * 1024 * 1024 * 1024
			return 0
		},
		close: func(*d3dkmtCloseAdapter) uint32 { return 0 },
	}
	total, known, luid := queryWindowsDedicatedVideoMemory(deviceName, calls)
	if !known || total != 4*1024*1024*1024 || luid != "" {
		t.Fatalf("zero adapter LUID must not be used for PDH joins: total=%d known=%v luid=%q", total, known, luid)
	}
}
