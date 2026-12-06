package localplanner

import (
	"testing"
)

func TestParseNvidiaSMI(t *testing.T) {
	raw := []byte("\"NVIDIA GeForce RTX 4070, Laptop GPU\", 12282, 8192, 4090, 23, 560.94\nNVIDIA A10, N/A, N/A, N/A, N/A, 550.54\n")
	gpus, err := parseNvidiaSMI(raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(gpus) != 2 {
		t.Fatalf("got %d GPUs, want 2", len(gpus))
	}
	first := gpus[0]
	if first.Vendor != "NVIDIA" || first.Name != "NVIDIA GeForce RTX 4070, Laptop GPU" || first.DriverVersion != "560.94" {
		t.Fatalf("unexpected identity: %+v", first)
	}
	if !first.MemoryKnown || !first.MemoryTotalKnown || !first.MemoryUsageKnown || first.MemoryTotalBytes != 12282*1024*1024 || first.MemoryFreeBytes != 8192*1024*1024 || first.MemoryUsedBytes != 4090*1024*1024 {
		t.Fatalf("unexpected memory metrics: %+v", first)
	}
	if !first.UtilizationKnown || first.UtilizationPercent != 23 {
		t.Fatalf("unexpected utilization: %+v", first)
	}
	if gpus[1].MemoryKnown || gpus[1].MemoryTotalKnown || gpus[1].MemoryUsageKnown || gpus[1].UtilizationKnown {
		t.Fatalf("N/A metrics must remain unknown: %+v", gpus[1])
	}
}

func TestParseNvidiaSMIRejectsMalformedRows(t *testing.T) {
	for _, raw := range [][]byte{
		nil,
		[]byte(""),
		[]byte("NVIDIA GPU, 1024, 512\n"),
		[]byte("NVIDIA GPU, , 512, 512, 20, 550.1\\n"),
		[]byte(" , 1024, 512, 512, 20, 550.1\n"),
		[]byte("NVIDIA GPU, 18446744073709551615, 512, 512, 20, 550.1\n"),
		[]byte("NVIDIA GPU, 1024, 2048, 512, 20, 550.1\n"),
	} {
		if _, err := parseNvidiaSMI(raw); err == nil {
			t.Fatalf("expected invalid telemetry for %q", raw)
		}
	}
}

func TestParseNvidiaSMIAllowsUnknownOptionalMetrics(t *testing.T) {
	gpus, err := parseNvidiaSMI([]byte("NVIDIA GPU, 8192, N/A, N/A, N/A, N/A\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(gpus) != 1 || gpus[0].MemoryKnown || !gpus[0].MemoryTotalKnown || gpus[0].MemoryUsageKnown || gpus[0].UtilizationKnown {
		t.Fatalf("unknown metrics were misreported: %+v", gpus)
	}
}

func TestClassifyAdapterVendor(t *testing.T) {
	cases := map[string]string{
		"NVIDIA GeForce RTX 4070": "NVIDIA",
		"AMD Radeon RX 7900 XTX":  "AMD",
		"Intel(R) Arc Graphics":   "Intel",
		"Intel UHD Graphics":      "Intel",
		"Microsoft Basic Display Adapter": "Unknown",
	}
	for name, want := range cases {
		if got := classifyAdapterVendor(name); got != want {
			t.Errorf("classifyAdapterVendor(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestVirtualDisplayAdapterFilter(t *testing.T) {
	for _, name := range []string{
		"Microsoft Remote Display Adapter",
		"Indirect Display Adapter",
		"Mirroring Driver",
		"Microsoft Basic Render Driver",
	} {
		if !isVirtualDisplayAdapter(name) {
			t.Errorf("expected %q to be filtered", name)
		}
	}
	if isVirtualDisplayAdapter("Microsoft Basic Display Adapter") {
		t.Fatal("generic hardware display adapter should remain visible")
	}
}

func TestMergeGPUAdaptersKeepsMeasuredNVIDIAAndAddsOtherVendors(t *testing.T) {
	measured := []GPUInfo{{Vendor: "NVIDIA", Name: "GeForce RTX", MemoryKnown: true, MemoryTotalKnown: true, MemoryUsageKnown: true, MemoryTotalBytes: 8192}}
	discovered := []GPUInfo{
		{Vendor: "NVIDIA", Name: "NVIDIA GPU (PCI 10de:2684)"},
		{Vendor: "AMD", Name: "AMD GPU (PCI 1002:73bf)"},
		{Vendor: "Intel", Name: "Intel Arc"},
	}
	combined := mergeGPUAdapters(measured, discovered)
	if len(combined) != 3 {
		t.Fatalf("got %d adapters, want measured NVIDIA plus AMD and Intel: %+v", len(combined), combined)
	}
	if combined[0].Name != "GeForce RTX" || !combined[0].MemoryKnown {
		t.Fatalf("measured NVIDIA telemetry was not preserved: %+v", combined[0])
	}
	if combined[1].Vendor != "AMD" || combined[2].Vendor != "Intel" {
		t.Fatalf("other vendors were not retained: %+v", combined)
	}
}

func TestMergeGPUAdaptersUsesDiscoveryWhenNVIDIANotMeasured(t *testing.T) {
	discovered := []GPUInfo{{Vendor: "NVIDIA", Name: "NVIDIA GPU (PCI 10de:2684)"}, {Vendor: "AMD", Name: "AMD GPU"}}
	combined := mergeGPUAdapters(nil, discovered)
	if len(combined) != 2 || combined[0].Vendor != "NVIDIA" || combined[1].Vendor != "AMD" {
		t.Fatalf("unmeasured adapter discovery was lost: %+v", combined)
	}
}

func TestParseNvidiaSMIReportsUsageWhenFreeCounterIsUnavailable(t *testing.T) {
	gpus, err := parseNvidiaSMI([]byte("NVIDIA GPU, 8192, N/A, 1024, N/A, 550.1\n"))
	if err != nil {
		t.Fatal(err)
	}
	if len(gpus) != 1 || !gpus[0].MemoryTotalKnown || !gpus[0].MemoryUsageKnown ||
		gpus[0].MemoryKnown || gpus[0].MemoryUsedBytes != 1024*1024*1024 {
		t.Fatalf("known usage should survive an unavailable free counter: %+v", gpus)
	}
}
