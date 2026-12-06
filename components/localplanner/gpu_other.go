//go:build !windows && !linux

package localplanner

import "context"

func detectGPUs(ctx context.Context) ([]GPUInfo, string, string) {
	return detectNvidiaGPUs(ctx)
}
