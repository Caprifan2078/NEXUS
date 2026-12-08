package localplanner

import (
 "context"
 "testing"
 "time"
)

func TestManagedReadinessImmediate(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),time.Second);defer cancel()
 calls:=0
 if e:=waitManagedReady(ctx,make(chan struct{}),func(context.Context)bool{calls++;return true});e!=nil||calls!=1{t.Fatal(e,calls)}
}
func TestManagedReadinessRetry(t *testing.T){
 ctx,cancel:=context.WithTimeout(context.Background(),time.Second);defer cancel()
 calls:=0
 if e:=waitManagedReady(ctx,make(chan struct{}),func(context.Context)bool{calls++;return calls==3});e!=nil||calls!=3{t.Fatal(e,calls)}
}
func TestManagedReadinessCancellation(t *testing.T){
 for _,mode:=range []string{"before","during","exit before","exit during","timeout"}{t.Run(mode,func(t *testing.T){
  ctx,cancel:=context.WithTimeout(context.Background(),100*time.Millisecond);defer cancel()
  done:=make(chan struct{});calls:=0
  if mode=="before"{cancel()};if mode=="exit before"{close(done)}
  e:=waitManagedReady(ctx,done,func(context.Context)bool{calls++;switch mode{case "during":cancel();return true;case "exit during":close(done);return true};return false})
  if e==nil{t.Fatal("accepted stopped or canceled engine")}
  if (mode=="before"||mode=="exit before")&&calls!=0{t.Fatal("unexpected probe",calls)}
 })}
}
