package localplanner

import "strconv"

// Internal CPU-only experiment parameters, not a public setting.
// Zero preserves the exact original arguments.
type managedCPUProfile struct {
 BatchThreads int
 MicroBatch int
}
func(p managedCPUProfile)valid(gpu int)bool{
 if p.BatchThreads==0&&p.MicroBatch==0{return true}
 return gpu==0&&p.BatchThreads>=0&&p.BatchThreads<=16&&(p.MicroBatch==0||p.MicroBatch==256||p.MicroBatch==512||p.MicroBatch==1024)
}
func managedProfileArguments(model string,port,gpu,tokens int,p managedCPUProfile)[]string{
 args:=managedArgumentsWithContext(model,port,gpu,tokens)
 if p.BatchThreads>0{args=append(args,"--threads-batch",strconv.Itoa(p.BatchThreads))}
 if p.MicroBatch>0{args=append(args,"--ubatch-size",strconv.Itoa(p.MicroBatch))}
 return args
}
