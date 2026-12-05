//go:build linux

package localplanner

import (
 "os"
 "strconv"
 "strings"
)
func physicalMemory()(uint64,uint64,bool){
 raw,e:=os.ReadFile("/proc/meminfo");if e!=nil{return 0,0,false}
 values:=map[string]uint64{}
 for _,line:=range strings.Split(string(raw),"\n"){
  fields:=strings.Fields(line);if len(fields)<2{continue}
  if fields[0]!="MemTotal:"&&fields[0]!="MemAvailable:"{continue}
  n,e:=strconv.ParseUint(fields[1],10,64);if e!=nil{continue}
  if len(fields)<3||fields[2]!="kB"||n>^uint64(0)/1024{continue}
  values[fields[0]]=n*1024
 }
 total,t:=values["MemTotal:"];available,a:=values["MemAvailable:"]
 return total,available,t&&a&&total>0&&available<=total
}
