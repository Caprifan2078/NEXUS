//go:build windows

package localplanner

import (
	"context"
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
