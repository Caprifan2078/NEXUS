//go:build linux

package localplanner

import (
 "os"
 "path/filepath"
 "strconv"
 "strings"
)

func parseHostMemory(raw string)(uint64,uint64,bool){
 values:=map[string]uint64{}
 for _,line:=range strings.Split(raw,"\n"){
  fields:=strings.Fields(line);if len(fields)==0{continue}
  if fields[0]!="MemTotal:"&&fields[0]!="MemAvailable:"{continue}
  if _,ok:=values[fields[0]];ok||len(fields)!=3||fields[2]!="kB"{return 0,0,false}
  n,e:=strconv.ParseUint(fields[1],10,64);if e!=nil||n>^uint64(0)/1024{return 0,0,false}
  values[fields[0]]=n*1024
 }
 total,t:=values["MemTotal:"];available,a:=values["MemAvailable:"]
 if !t||!a||total==0||available>total{return 0,0,false}
 return total,available,true
}

// Mountinfo uses octal escapes for whitespace and backslashes.
var cgroupMountUnescape=strings.NewReplacer(`\040`," ",`\011`,"\t",`\012`,"\n",`\134`,`\`)

// Report the visible cgroup v2 hard-limit headroom, conservatively including
// charged page cache. Walk ancestors because a parent may be tighter than
// the leaf. The result is a budget heuristic, not process RSS or peak memory.
func constrainedMemory(total,available uint64,membership,mounts string,read func(string)([]byte,error))(uint64,uint64,bool){
 group:=""
 for _,line:=range strings.Split(membership,"\n"){
  parts:=strings.SplitN(line,":",3);if len(parts)!=3{continue}
  if parts[0]=="0"&&parts[1]==""{
   if group!=""||!filepath.IsAbs(parts[2])||filepath.Clean(parts[2])!=parts[2]{return 0,0,false}
   group=parts[2]
  }
  // Legacy memory-controller limits are not implemented. Do not report
  // host-wide headroom as an effective budget for that hierarchy.
  for _,controller:=range strings.Split(parts[1],","){if controller=="memory"{return 0,0,false}}
 }
 if group==""{return total,available,true}
 root,mount,relative:="","",""
 for _,line:=range strings.Split(mounts,"\n"){
  sides:=strings.SplitN(line," - ",2);if len(sides)!=2{continue}
  fields,fs:=strings.Fields(sides[0]),strings.Fields(sides[1]);if len(fields)<6||len(fs)<1||fs[0]!="cgroup2"{continue}
  r,m:=cgroupMountUnescape.Replace(fields[3]),cgroupMountUnescape.Replace(fields[4])
  if !filepath.IsAbs(r)||filepath.Clean(r)!=r||!filepath.IsAbs(m)||filepath.Clean(m)!=m{continue}
  rel,e:=filepath.Rel(r,group);if e!=nil||rel==".."||strings.HasPrefix(rel,"../"){continue}
  // Prefer the broadest visible mount, to include as many ancestors as possible.
  if mount==""||len(r)<len(root){root,mount,relative=r,m,rel}
 }
 if mount==""{return 0,0,false}
 for dir:=filepath.Join(mount,relative);;dir=filepath.Dir(dir){
  raw,e:=read(filepath.Join(dir,"memory.max"))
  if e!=nil&&!os.IsNotExist(e){return 0,0,false}
  if e==nil&&strings.TrimSpace(string(raw))!="max"{
   limit,e:=strconv.ParseUint(strings.TrimSpace(string(raw)),10,64);if e!=nil||limit==0{return 0,0,false}
   usage,e:=read(filepath.Join(dir,"memory.current"));if e!=nil{return 0,0,false}
   used,e:=strconv.ParseUint(strings.TrimSpace(string(usage)),10,64);if e!=nil{return 0,0,false}
   left:=uint64(0);if used<limit{left=limit-used}
   if limit<total{total=limit};if left<available{available=left}
  }
  if dir==mount{break}
 }
 return total,available,true
}

func physicalMemory()(uint64,uint64,bool){
 raw,e:=os.ReadFile("/proc/meminfo");if e!=nil{return 0,0,false}
 total,available,known:=parseHostMemory(string(raw));if !known{return 0,0,false}
 membership,e:=os.ReadFile("/proc/self/cgroup");if e!=nil{return 0,0,false}
 mounts,e:=os.ReadFile("/proc/self/mountinfo");if e!=nil{return 0,0,false}
 return constrainedMemory(total,available,string(membership),string(mounts),os.ReadFile)
}
