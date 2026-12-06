//go:build !windows && !linux

package localplanner

func physicalMemory()(uint64,uint64,bool){return 0,0,false}
