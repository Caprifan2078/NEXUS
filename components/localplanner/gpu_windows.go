//go:build windows

package localplanner

import (
	"context"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

const displayDeviceMirroringDriver = 0x00000008

type displayDeviceW struct {
	Cb           uint32
	DeviceName   [32]uint16
	DeviceString [128]uint16
	StateFlags   uint32
	DeviceID     [128]uint16
	DeviceKey    [128]uint16
}

var enumDisplayDevicesW = syscall.NewLazyDLL("user32.dll").NewProc("EnumDisplayDevicesW")

// windowsDisplayAdapters reads adapter names from the built-in Windows display API.
// That API does not expose VRAM capacity; runtime allocation still comes from Ollama.
func windowsDisplayAdapters(ctx context.Context) []GPUInfo {
	if ctx != nil && ctx.Err() != nil {
		return []GPUInfo{}
	}
	adapters := make([]GPUInfo, 0, 2)
	seen := make(map[string]bool)
	for index := uint32(0); index < 32; index++ {
		if ctx != nil && ctx.Err() != nil {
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
		adapters = append(adapters, GPUInfo{
			Vendor: classifyAdapterVendor(name),
			Name:   name,
		})
	}
	return adapters
}

func windowsGPUResult(gpus, adapters []GPUInfo, status, note string) ([]GPUInfo, string, string) {
	if len(gpus) > 0 {
		combined := mergeGPUAdapters(gpus, adapters)
		if len(combined) > len(gpus) {
			return combined, "detected", "NVIDIA VRAM измеряется через nvidia-smi; дополнительные адаптеры обнаружены через Windows Display Devices без догадок о VRAM."
		}
		return gpus, status, note
	}
	if len(adapters) > 0 {
		return adapters, "detected", "Имена графических адаптеров получены через Windows Display Devices; этот источник не измеряет VRAM."
	}
	return gpus, status, note
}

func detectGPUs(ctx context.Context) ([]GPUInfo, string, string) {
	gpus, status, note := detectNvidiaGPUs(ctx)
	adapters := windowsDisplayAdapters(ctx)
	return windowsGPUResult(gpus, adapters, status, note)
}
