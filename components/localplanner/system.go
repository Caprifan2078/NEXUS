package localplanner

import (
	"context"
	"runtime"
)

type SystemInfo struct {
	OS                    string    `json:"os"`
	Arch                  string    `json:"arch"`
	CPUThreads            int       `json:"cpuThreads"`
	MemoryTotalBytes      uint64    `json:"memoryTotalBytes"`
	MemoryAvailableBytes  uint64    `json:"memoryAvailableBytes"`
	MemoryKnown           bool      `json:"memoryKnown"`
	GPUs                  []GPUInfo `json:"gpus"`
	GPUStatus             string    `json:"gpuStatus"`
	GPUStatusNote         string    `json:"gpuStatusNote"`
}

func System() SystemInfo {
	return SystemContext(context.Background())
}

func SystemContext(ctx context.Context) SystemInfo {
	total, available, memoryOK := physicalMemory()
	gpus, gpuStatus, gpuNote := detectGPUs(ctx)
	return SystemInfo{
		OS: runtime.GOOS, Arch: runtime.GOARCH, CPUThreads: runtime.NumCPU(),
		MemoryTotalBytes: total, MemoryAvailableBytes: available, MemoryKnown: memoryOK,
		GPUs: gpus, GPUStatus: gpuStatus, GPUStatusNote: gpuNote,
	}
}

type ModelInfo struct {
	Name          string `json:"name"`
	SizeBytes     uint64 `json:"sizeBytes"`
	ParameterSize string `json:"parameterSize,omitempty"`
	Quantization  string `json:"quantization,omitempty"`
	Fit           string `json:"fit"`
}

func assessModel(size, available uint64, known bool) string {
	if !known || available == 0 || size == 0 {
		return "unknown"
	}
	// Deliberately conservative file-size heuristic, not a promise about VRAM or runtime use.
	if size <= available/2 {
		return "headroom"
	}
	tightLimit := available/4*3 + (available%4)*3/4
	if size <= tightLimit {
		return "tight"
	}
	return "pressure"
}
