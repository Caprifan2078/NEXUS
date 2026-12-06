package localplanner

import (
	"context"
	"encoding/csv"
	"errors"
	"io"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

const gpuQueryTimeout = 2 * time.Second

type GPUInfo struct {
	Vendor             string `json:"vendor"`
	Name               string `json:"name"`
	DriverVersion      string `json:"driverVersion,omitempty"`
	MemoryTotalBytes   uint64 `json:"memoryTotalBytes"`
	MemoryTotalKnown   bool   `json:"memoryTotalKnown"`
	MemoryFreeBytes    uint64 `json:"memoryFreeBytes"`
	MemoryUsedBytes    uint64 `json:"memoryUsedBytes"`
	MemoryUsageKnown   bool   `json:"memoryUsageKnown"`
	MemoryKnown        bool   `json:"memoryKnown"`
	adapterLUID        string
	UtilizationPercent int    `json:"utilizationPercent"`
	UtilizationKnown   bool   `json:"utilizationKnown"`
}

// detectGPUs uses a fixed, read-only NVIDIA query. It never invokes a shell.
// Missing NVIDIA telemetry is reported as unsupported, not as proof that no GPU exists.
func detectNvidiaGPUs(ctx context.Context) ([]GPUInfo, string, string) {
	if ctx == nil {
		ctx = context.Background()
	}
	path, err := exec.LookPath("nvidia-smi")
	if err != nil {
		return []GPUInfo{}, "unsupported", "Телеметрия NVIDIA недоступна; это не означает, что GPU отсутствует."
	}
	queryCtx, cancel := context.WithTimeout(ctx, gpuQueryTimeout)
	defer cancel()
	output, err := exec.CommandContext(
		queryCtx,
		path,
		"--query-gpu=name,memory.total,memory.free,memory.used,utilization.gpu,driver_version",
		"--format=csv,noheader,nounits",
	).Output()
	if err != nil {
		if ctx.Err() != nil {
			return []GPUInfo{}, "unavailable", "Проверка GPU прервана."
		}
		if errors.Is(queryCtx.Err(), context.DeadlineExceeded) {
			return []GPUInfo{}, "unavailable", "Запрос телеметрии NVIDIA превысил лимит времени."
		}
		return []GPUInfo{}, "unavailable", "nvidia-smi найден, но не смог получить данные GPU."
	}
	gpus, err := parseNvidiaSMI(output)
	if err != nil {
		return []GPUInfo{}, "unavailable", "nvidia-smi вернул неполные или некорректные данные GPU."
	}
	if len(gpus) == 0 {
		return []GPUInfo{}, "not-detected", "Доступный источник телеметрии не сообщил об адаптерах NVIDIA."
	}
	return gpus, "detected", "Данные GPU получены локально через nvidia-smi."
}


func classifyAdapterVendor(name string) string {
	lower := strings.ToLower(name)
	switch {
	case strings.Contains(lower, "nvidia"), strings.Contains(lower, "geforce"), strings.Contains(lower, "quadro"), strings.Contains(lower, "tesla"):
		return "NVIDIA"
	case strings.Contains(lower, "amd"), strings.Contains(lower, "radeon"):
		return "AMD"
	case strings.Contains(lower, "intel"), strings.Contains(lower, "arc"):
		return "Intel"
	default:
		return "Unknown"
	}
}



func mergeGPUAdapters(measured, discovered []GPUInfo) []GPUInfo {
	combined := append([]GPUInfo{}, measured...)
	hasNVIDIA := false
	for _, gpu := range measured {
		if gpu.Vendor == "NVIDIA" {
			hasNVIDIA = true
			break
		}
	}
	for _, gpu := range discovered {
		if hasNVIDIA && gpu.Vendor == "NVIDIA" {
			continue
		}
		combined = append(combined, gpu)
	}
	return combined
}

func isVirtualDisplayAdapter(name string) bool {
	lower := strings.ToLower(name)
	for _, token := range []string{"remote display", "indirect display", "mirroring", "basic render driver"} {
		if strings.Contains(lower, token) {
			return true
		}
	}
	return false
}

func parseNvidiaSMI(output []byte) ([]GPUInfo, error) {
	reader := csv.NewReader(strings.NewReader(string(output)))
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1
	reader.ReuseRecord = false
	gpus := make([]GPUInfo, 0, 2)
	for {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, errors.New("invalid NVIDIA CSV")
		}
		if len(row) == 1 && strings.TrimSpace(row[0]) == "" {
			continue
		}
		if len(row) != 6 {
			return nil, errors.New("invalid NVIDIA field count")
		}
		name := strings.TrimSpace(row[0])
		if name == "" || len(name) > 256 || strings.IndexFunc(name, func(r rune) bool { return r < 32 }) >= 0 {
			return nil, errors.New("invalid GPU name")
		}
		gpu := GPUInfo{Vendor: "NVIDIA", Name: name, DriverVersion: strings.TrimSpace(row[5])}
		total, totalOK := parseMiB(row[1])
		free, freeOK := parseMiB(row[2])
		used, usedOK := parseMiB(row[3])
		for index, ok := range []bool{totalOK, freeOK, usedOK} {
			value := strings.TrimSpace(row[index+1])
			if !ok && !strings.EqualFold(value, "N/A") && !strings.EqualFold(value, "[N/A]") {
				return nil, errors.New("invalid NVIDIA memory metric")
			}
		}
		if totalOK {
			gpu.MemoryTotalBytes = total
			gpu.MemoryTotalKnown = true
		}
		if usedOK && (!totalOK || used <= total) {
			gpu.MemoryUsedBytes = used
			gpu.MemoryUsageKnown = true
		}
		if totalOK && freeOK && usedOK {
			if free > total || used > total {
				return nil, errors.New("inconsistent NVIDIA memory metrics")
			}
			gpu.MemoryFreeBytes = free
			gpu.MemoryUsedBytes = used
			gpu.MemoryUsageKnown = true
			gpu.MemoryKnown = true
		}
		if value, err := strconv.Atoi(strings.TrimSpace(row[4])); err == nil && value >= 0 && value <= 100 {
			gpu.UtilizationPercent = value
			gpu.UtilizationKnown = true
		}
		gpus = append(gpus, gpu)
	}
	if len(gpus) == 0 {
		return nil, errors.New("no GPU rows")
	}
	return gpus, nil
}

func parseMiB(raw string) (uint64, bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.EqualFold(raw, "N/A") || strings.EqualFold(raw, "[N/A]") {
		return 0, false
	}
	value, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || value > ^uint64(0)/(1024*1024) {
		return 0, false
	}
	return value * 1024 * 1024, true
}
