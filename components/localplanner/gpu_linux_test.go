//go:build linux

package localplanner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func writeSysfsFixture(t *testing.T, root, card, name, value string) {
	t.Helper()
	path := filepath.Join(root, card, "device", name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(value), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestReadLinuxDRMGPUsAtReportsAMDVRAMAndIntelUnknownMemory(t *testing.T) {
	root := t.TempDir()
	for _, item := range []struct {
		card, file, value string
	}{
		{"card0", "vendor", "0x1002\n"},
		{"card0", "device", "0x73bf\n"},
		{"card0", "product_name", "AMD Radeon RX Test\n"},
		{"card0", "mem_info_vram_total", "8589934592\n"},
		{"card0", "mem_info_vram_used", "2147483648\n"},
		{"card0", "gpu_busy_percent", "37\n"},
		{"card1", "vendor", "0x8086\n"},
		{"card1", "device", "0x56a0\n"},
	} {
		writeSysfsFixture(t, root, item.card, item.file, item.value)
	}

	gpus := readLinuxDRMGPUsAt(context.Background(), root)
	if len(gpus) != 2 {
		t.Fatalf("got %d adapters, want 2: %+v", len(gpus), gpus)
	}
	amd := gpus[0]
	if amd.Vendor != "AMD" || amd.Name != "AMD Radeon RX Test" {
		t.Fatalf("unexpected AMD identity: %+v", amd)
	}
	if !amd.MemoryKnown || !amd.MemoryTotalKnown || !amd.MemoryUsageKnown || amd.MemoryTotalBytes != 8*1024*1024*1024 ||
		amd.MemoryUsedBytes != 2*1024*1024*1024 || amd.MemoryFreeBytes != 6*1024*1024*1024 {
		t.Fatalf("incorrect AMD VRAM: %+v", amd)
	}
	if !amd.UtilizationKnown || amd.UtilizationPercent != 37 {
		t.Fatalf("incorrect AMD utilization: %+v", amd)
	}
	intel := gpus[1]
	if intel.Vendor != "Intel" || intel.Name != "Intel GPU (PCI 8086:56a0)" {
		t.Fatalf("unexpected Intel identity: %+v", intel)
	}
	if intel.MemoryKnown || intel.MemoryTotalKnown || intel.MemoryUsageKnown || intel.UtilizationKnown {
		t.Fatalf("missing Intel telemetry must remain unknown: %+v", intel)
	}
}

func TestReadLinuxDRMGPUsAtRejectsContradictoryMetricsAndVirtualEntries(t *testing.T) {
	root := t.TempDir()
	for _, item := range []struct {
		card, file, value string
	}{
		{"card0", "vendor", "0x1002"},
		{"card0", "device", "0x73bf"},
		{"card0", "mem_info_vram_total", "1024"},
		{"card0", "mem_info_vram_used", "2048"},
		{"card0", "gpu_busy_percent", "101"},
		{"card1", "vendor", "0x10de"},
		{"card1", "device", "0x2684"},
		{"card1", "mem_info_vram_total", "not-a-number"},
		{"card1", "mem_info_vram_used", "512"},
		{"card2", "vendor", "0x1002"},
		{"card2", "device", "0x73bf"},
		{"card2", "mem_info_vram_total", "18446744073709551616"},
		{"card2", "mem_info_vram_used", "1"},
		{"card0-DP-1", "vendor", "0x1002"},
		{"card0-DP-1", "device", "0x73bf"},
		{"cardX", "vendor", "0x1002"},
		{"cardX", "device", "0x73bf"},
	} {
		writeSysfsFixture(t, root, item.card, item.file, item.value)
	}
	gpus := readLinuxDRMGPUsAt(context.Background(), root)
	if len(gpus) != 3 {
		t.Fatalf("connector or malformed entries were included: %+v", gpus)
	}
	if !gpus[0].MemoryTotalKnown || gpus[0].MemoryTotalBytes != 1024 {
		t.Fatalf("valid capacity should survive contradictory usage: %+v", gpus[0])
	}
	if gpus[1].MemoryTotalKnown || gpus[2].MemoryTotalKnown ||
		!gpus[1].MemoryUsageKnown || !gpus[2].MemoryUsageKnown ||
		gpus[1].MemoryUsedBytes != 512 || gpus[2].MemoryUsedBytes != 1 {
		t.Fatalf("usage-only telemetry should survive missing capacity: %+v", gpus[1:])
	}
	for _, gpu := range gpus {
		if gpu.MemoryKnown || gpu.UtilizationKnown {
			t.Fatalf("contradictory or malformed complete metrics must remain unknown: %+v", gpu)
		}
	}
	if gpus[0].MemoryUsageKnown {
		t.Fatalf("usage above known capacity must remain unknown: %+v", gpus[0])
	}
}

func TestReadLinuxDRMGPUsAtDeduplicatesSamePCIAdapter(t *testing.T) {
	root := t.TempDir()
	writeSysfsFixture(t, root, "card0", "vendor", "0x1002")
	writeSysfsFixture(t, root, "card0", "device", "0x73bf")
	if err := os.MkdirAll(filepath.Join(root, "card1"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(root, "card0", "device"), filepath.Join(root, "card1", "device")); err != nil {
		t.Fatal(err)
	}
	gpus := readLinuxDRMGPUsAt(context.Background(), root)
	if len(gpus) != 1 {
		t.Fatalf("same sysfs device should be reported once, got %+v", gpus)
	}
}

func TestReadLinuxDRMGPUsAtHonorsCancellation(t *testing.T) {
	root := t.TempDir()
	writeSysfsFixture(t, root, "card0", "vendor", "0x1002")
	writeSysfsFixture(t, root, "card0", "device", "0x73bf")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if gpus := readLinuxDRMGPUsAt(ctx, root); len(gpus) != 0 {
		t.Fatalf("canceled detection should not continue: %+v", gpus)
	}
}

func TestReadLinuxDRMGPUsAtCapsAdapterCount(t *testing.T) {
	root := t.TempDir()
	for index := 0; index < maxDRMAdapters+5; index++ {
		card := fmt.Sprintf("card%d", index)
		writeSysfsFixture(t, root, card, "vendor", "0x1002")
		writeSysfsFixture(t, root, card, "device", "0x73bf")
	}
	gpus := readLinuxDRMGPUsAt(context.Background(), root)
	if len(gpus) != maxDRMAdapters {
		t.Fatalf("got %d adapters, want cap %d", len(gpus), maxDRMAdapters)
	}
}
