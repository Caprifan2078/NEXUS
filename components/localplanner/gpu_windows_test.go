//go:build windows

package localplanner

import (
	"context"
	"strings"
	"testing"
)

func TestWindowsDisplayAdapterEnumerationIsBoundedAndNameOnly(t *testing.T) {
	adapters := windowsDisplayAdapters(context.Background())
	if len(adapters) > 32 {
		t.Fatalf("enumerated %d adapters; cap is 32", len(adapters))
	}
	for _, adapter := range adapters {
		if adapter.Name == "" || len(adapter.Name) > 256 {
			t.Fatalf("invalid adapter name: %+v", adapter)
		}
		if adapter.MemoryKnown || adapter.MemoryTotalBytes != 0 || adapter.MemoryFreeBytes != 0 {
			t.Fatalf("Windows display enumeration must not invent VRAM: %+v", adapter)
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
	if !strings.Contains(note, "не измеряет VRAM") {
		t.Fatalf("fallback should explain name-only telemetry: %q", note)
	}
}

func TestWindowsGPUResultExplainsMixedMeasuredAndNameOnlyAdapters(t *testing.T) {
	measured := []GPUInfo{{Vendor: "NVIDIA", Name: "GeForce RTX", MemoryKnown: true}}
	adapters := []GPUInfo{{Vendor: "NVIDIA", Name: "NVIDIA PCI adapter"}, {Vendor: "Intel", Name: "Intel Arc"}}
	gpus, status, note := windowsGPUResult(measured, adapters, "detected", "nvidia-smi")
	if status != "detected" || len(gpus) != 2 || gpus[0].Vendor != "NVIDIA" || gpus[1].Vendor != "Intel" {
		t.Fatalf("unexpected mixed adapter result: status=%q gpus=%+v", status, gpus)
	}
	if !strings.Contains(note, "NVIDIA VRAM измеряется") {
		t.Fatalf("mixed result should identify measured NVIDIA data: %q", note)
	}
}
