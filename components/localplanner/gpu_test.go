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
	if !first.MemoryKnown || first.MemoryTotalBytes != 12282*1024*1024 || first.MemoryFreeBytes != 8192*1024*1024 || first.MemoryUsedBytes != 4090*1024*1024 {
		t.Fatalf("unexpected memory metrics: %+v", first)
	}
	if !first.UtilizationKnown || first.UtilizationPercent != 23 {
		t.Fatalf("unexpected utilization: %+v", first)
	}
	if gpus[1].MemoryKnown || gpus[1].UtilizationKnown {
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
	if len(gpus) != 1 || gpus[0].MemoryKnown || gpus[0].UtilizationKnown {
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
