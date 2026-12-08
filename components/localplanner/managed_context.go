package localplanner

import "strconv"

const managedContextTokens=8192

// Smaller context is currently experiment-only. Keep the public startup
// behavior fixed until real long-context and memory comparisons are complete.
func validManagedContext(tokens int)bool{return tokens==4096||tokens==managedContextTokens}
func managedArgumentsWithContext(model string,port,gpu,tokens int)[]string{
 return []string{"--model",model,"--alias",managedAlias,"--host","127.0.0.1","--port",strconv.Itoa(port),"--ctx-size",strconv.Itoa(tokens),"--parallel","1","--n-gpu-layers",strconv.Itoa(gpu),"--no-webui"}
}
