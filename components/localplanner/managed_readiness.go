package localplanner

import (
 "context"
 "errors"
 "time"
)

// Probe promptly during the first 250 ms, then keep the established 250 ms
// polling cadence. Authentication remains part of the caller's probe.
func waitManagedReady(ctx context.Context,done <-chan struct{},probe func(context.Context)bool)error{
 started:=time.Now()
 for{
  select{case <-ctx.Done():return errors.New("GGUF startup cancelled or timed out");case <-done:return errors.New("llama-server exited during startup; check runtime and model compatibility");default:}
  attempt,stop:=context.WithTimeout(ctx,2*time.Second)
  protected:=probe(attempt)
  stop()
  if protected{
   if ctx.Err()!=nil{return errors.New("GGUF startup cancelled or timed out")}
   select{case <-done:return errors.New("llama-server stopped");default:return nil}
  }
  delay:=250*time.Millisecond
  if time.Since(started)<250*time.Millisecond{delay=50*time.Millisecond}
  timer:=time.NewTimer(delay)
  select{case <-ctx.Done():timer.Stop();return errors.New("GGUF startup cancelled or timed out");case <-done:timer.Stop();return errors.New("llama-server exited during startup; check runtime and model compatibility");case <-timer.C:}
 }
}
