package domain
import (
 "testing"; "time"
)
func TestRegressionWindowDurationsHandleUnobservedStages(t *testing.T){ now:=time.Date(2026,8,24,9,0,0,0,time.UTC);plan,_:=NewPlan("pl-window","sp-window","micro-cleaning",RiskMedium,now);set:=BuildPhaseWindows(plan,nil);defer func(){if recovered:=recover();recovered!=nil{t.Fatalf("unobserved phase window panicked: %v",recovered)}}();durations:=WindowDurations(set.Windows,now);if len(durations)!=3{t.Fatalf("durations=%#v",durations)};for _,duration:=range durations{if duration!=0{t.Fatalf("unobserved duration=%s",duration)}} }
