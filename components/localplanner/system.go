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
	MemoryNote            string    `json:"memoryNote,omitempty"`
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
	memoryNote := ""
	if runtime.GOOS == "linux" {
		memoryNote = "RAM: оценка учитывает видимые лимиты cgroup v2 процесса NEXUS. Файловый кэш входит в использованную память. Скрытые ограничения и cgroup v1 не измеряются; отдельный Ollama может иметь другие лимиты."
	}
	return SystemInfo{
		OS: runtime.GOOS, Arch: runtime.GOARCH, CPUThreads: runtime.NumCPU(),
		MemoryTotalBytes: total, MemoryAvailableBytes: available, MemoryKnown: memoryOK, MemoryNote: memoryNote,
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
	if !known || size == 0 {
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
