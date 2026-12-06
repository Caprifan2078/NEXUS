//go:build linux

package localplanner

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

const maxDRMAdapters = 32

func isDRMCardEntry(name string) bool {
	if !strings.HasPrefix(name, "card") || len(name) == 4 {
		return false
	}
	for _, r := range name[4:] {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func readSysfsUint(path string, base int) (uint64, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	value, err := strconv.ParseUint(strings.TrimSpace(string(raw)), base, 64)
	return value, err == nil
}

func readPCIID(path string) (uint64, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return 0, false
	}
	value := strings.TrimSpace(string(raw))
	value = strings.TrimPrefix(strings.ToLower(value), "0x")
	if value == "" || len(value) > 4 {
		return 0, false
	}
	parsed, err := strconv.ParseUint(value, 16, 16)
	return parsed, err == nil
}

func linuxVendorName(id uint64) string {
	switch id {
	case 0x10de:
		return "NVIDIA"
	case 0x1002:
		return "AMD"
	case 0x8086:
		return "Intel"
	default:
		return "Unknown"
	}
}

func readLinuxDRMGPUsAt(ctx context.Context, root string) []GPUInfo {
	if ctx == nil {
		ctx = context.Background()
	}
	if ctx.Err() != nil {
		return []GPUInfo{}
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return []GPUInfo{}
	}
	gpus := make([]GPUInfo, 0, 4)
	seen := make(map[string]bool)
	for _, entry := range entries {
		if ctx.Err() != nil || len(gpus) >= maxDRMAdapters {
			break
		}
		if !isDRMCardEntry(entry.Name()) {
			continue
		}
		devicePath := filepath.Join(root, entry.Name(), "device")
		vendorID, vendorOK := readPCIID(filepath.Join(devicePath, "vendor"))
		deviceID, deviceOK := readPCIID(filepath.Join(devicePath, "device"))
		if !vendorOK || !deviceOK {
			continue
		}

		identity, err := filepath.EvalSymlinks(devicePath)
		if err != nil {
			identity = entry.Name()
		}
		if seen[identity] {
			continue
		}
		seen[identity] = true

		vendor := linuxVendorName(vendorID)
		name := ""
		for _, candidate := range []string{"product_name", "label"} {
			if raw, err := os.ReadFile(filepath.Join(devicePath, candidate)); err == nil {
				value := strings.TrimSpace(string(raw))
				if value != "" && len(value) <= 256 && !strings.ContainsAny(value, "\r\n\x00") {
					name = value
					break
				}
			}
		}
		if name == "" {
			if vendor == "Unknown" {
				name = fmt.Sprintf("GPU (PCI %04x:%04x)", vendorID, deviceID)
			} else {
				name = fmt.Sprintf("%s GPU (PCI %04x:%04x)", vendor, vendorID, deviceID)
			}
		}

		gpu := GPUInfo{Vendor: vendor, Name: name}
		total, totalOK := readSysfsUint(filepath.Join(devicePath, "mem_info_vram_total"), 10)
		used, usedOK := readSysfsUint(filepath.Join(devicePath, "mem_info_vram_used"), 10)
		if totalOK {
			gpu.MemoryTotalBytes = total
			gpu.MemoryTotalKnown = true
		}
		if usedOK && (!totalOK || used <= total) {
			gpu.MemoryUsedBytes = used
			gpu.MemoryUsageKnown = true
		}
		if totalOK && usedOK && used <= total {
			gpu.MemoryFreeBytes = total - used
			gpu.MemoryKnown = true
		}
		if busy, ok := readSysfsUint(filepath.Join(devicePath, "gpu_busy_percent"), 10); ok && busy <= 100 {
			gpu.UtilizationPercent = int(busy)
			gpu.UtilizationKnown = true
		}
		gpus = append(gpus, gpu)
	}
	return gpus
}

func detectGPUs(ctx context.Context) ([]GPUInfo, string, string) {
	nvidia, nvidiaStatus, nvidiaNote := detectNvidiaGPUs(ctx)
	if ctx != nil && ctx.Err() != nil {
		return nvidia, nvidiaStatus, nvidiaNote
	}
	adapters := readLinuxDRMGPUsAt(ctx, "/sys/class/drm")
	if len(nvidia) > 0 {
		combined := mergeGPUAdapters(nvidia, adapters)
		if len(combined) > len(nvidia) {
			return combined, "detected", "NVIDIA VRAM измерена через nvidia-smi; дополнительные адаптеры и доступные метрики прочитаны из Linux DRM sysfs."
		}
		return combined, "detected", nvidiaNote
	}
	if len(adapters) > 0 {
		return adapters, "detected", "Графические адаптеры обнаружены через Linux DRM sysfs; VRAM и загрузка показаны только если драйвер экспортирует соответствующие метрики."
	}
	return nvidia, nvidiaStatus, nvidiaNote
}
