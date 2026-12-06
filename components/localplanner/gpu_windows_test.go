//go:build windows

package localplanner

import (
	"context"
	"encoding/binary"
	"math"
	"strings"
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
	measured := []GPUInfo{{Vendor: "NVIDIA", Name: "GeForce RTX", MemoryKnown: true, MemoryTotalKnown: true}}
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
