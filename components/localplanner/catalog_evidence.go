package localplanner

import "fmt"

// A historical CPU-only reference, not a requirement, current telemetry or
// a guarantee. Match the exact pinned weights and runtime before displaying it.
const catalogEvidenceRuntime = "b12894"
const catalogEvidenceRun = "47950715321"

type catalogEvidence struct {
 digest string
 peakBytes uint64
 tokensPerSecond float64
 passed int
}

var catalogEvidenceByID = map[string]catalogEvidence{
 "qwen25-05b": {"74a4da8c9fdbcd15bd1f6d01d621410d31c6fc00986f5eb687824e7b93d7a9db",625496064,31.285,7},
 "qwen25-15b": {"6a1a2eb6d15622bf3c96857206351ba97e1af16c30d7a74ee38970e434e9407e",1950253056,22.819,14},
 "qwen3-4b": {"7485fe6f11af29433bc51cab58009521f205840f5b4ae3a32fa7f92e8534fdf5",5689712640,8.959,14},
}

func catalogEvidenceNote(id,digest,runtimeVersion string,available uint64,known bool) string {
 evidence,ok:=catalogEvidenceByID[id]
 if !ok||digest!=evidence.digest||runtimeVersion!=catalogEvidenceRuntime{return ""}
 note:=fmt.Sprintf("\nКонтрольный тест Windows CPU (llama.cpp %s, контекст 8192, 08.12.2026): пик RAM движка %.2f ГиБ; %.1f ток/с; %d/16 коротких заданий RU/EN. Это исторический замер, не системные требования. CI #%s.",catalogEvidenceRuntime,float64(evidence.peakBytes)/(1<<30),evidence.tokensPerSecond,evidence.passed,catalogEvidenceRun)
 if known&&available<evidence.peakBytes{note+="\nВНИМАНИЕ: доступная RAM ниже измеренного пика в контрольном CPU-тесте."}
 return note
}
