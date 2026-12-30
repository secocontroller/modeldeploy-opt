package engine

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"modbaselib/internal/model"
)

func TestParseAggregationOptimizerOutput(t *testing.T) {
	raw := `
  Overall Best Configuration:
    Best Throughput: 18529.13 tokens/s
    TTFT: 2334.17 ms
    TPOT: 199.90 ms
|  1  |       18529.13       |  2334.17  |   199.90  |     3704    |      2      | TP=1 | PP=1 | DP=2 |    1852    |    1.01   |    27.30    |      1.07     |  24.61   |
`
	got := ParseThroughputOptimizerOutput(raw, "aggregation")
	if got.Status != "OK" {
		t.Fatalf("status=%s", got.Status)
	}
	if got.ThroughputTPS != 18529.13 || got.TTFTMS != 2334.17 || got.TPOTMS != 199.90 {
		t.Fatalf("metrics mismatch: %+v", got)
	}
	if got.TP != 1 || got.DP != 2 || got.Concurrency != 3704 || got.BatchSize != 1852 {
		t.Fatalf("parallel mismatch: %+v", got)
	}
}

func TestParsePDRatioOptimizerOutput(t *testing.T) {
	raw := `
      PD Ratio: 1.60 (P Instance:D Instance)
      Prefill QPS: 1433.16 req/s  (TTFT: 3540.44 ms, Parallel: TP=1 | PP=1 | DP=2, Batch: 2537, Concurrency: 5074)
      Decode QPS:  2287.62 req/s  (TPOT: 179.05 ms, Parallel: TP=2 | PP=1 | DP=1, Batch: 6144, Concurrency: 6144)
      P Instances: 1 (2 devices)
      D Instances: 1 (2 devices)
      Balanced QPS: 1433.16 req/s
`
	got := ParseThroughputOptimizerOutput(raw, "pd_ratio")
	if got.Status != "OK" {
		t.Fatalf("status=%s err=%s", got.Status, got.Error)
	}
	if got.PDRatio != 1.60 || got.TTFTMS != 3540.44 || got.TPOTMS != 179.05 {
		t.Fatalf("pd metrics mismatch: %+v", got)
	}
	if got.PrefillTP != 1 || got.PrefillDP != 2 || got.DecodeTP != 2 || got.DecodeDP != 1 {
		t.Fatalf("pd parallel mismatch: %+v", got)
	}
	if got.PInstances != 1 || got.DInstances != 1 || got.PrefillDevices != 2 || got.DecodeDevices != 2 {
		t.Fatalf("pd allocation mismatch: %+v", got)
	}
}

func TestMapDeviceAndModel(t *testing.T) {
	card := &model.AICardProfile{ChipModel: "Ascend 950PR", HBMCapacityGB: 128, SimHardwareName: "ATLAS_950PR_32C_128G"}
	dev, note := MapDeviceToMSModeling(card, "Ascend 950PR")
	if dev != "ATLAS_950_486T_128G" {
		t.Fatalf("device=%s", dev)
	}
	if !strings.Contains(note, "ATLAS_950PR_32C_128G") {
		t.Fatalf("expected mapping note, got %q", note)
	}
	card112 := &model.AICardProfile{ChipModel: "Ascend 950PR", HBMCapacityGB: 112, SimHardwareName: "ATLAS_950PR_28C_112G"}
	if d, _ := MapDeviceToMSModeling(card112, "Ascend 950PR"); d != "ATLAS_850_486T_112G" {
		t.Fatalf("expected ATLAS_850_486T_112G for 112G 950PR, got %s", d)
	}
	card96 := &model.AICardProfile{ChipModel: "Ascend 950DT", HBMCapacityGB: 96, SimHardwareName: "ATLAS_950DT_96G"}
	if d, _ := MapDeviceToMSModeling(card96, "Ascend 950DT"); d != "ATLAS_950_486T_96G" {
		t.Fatalf("expected ATLAS_950_486T_96G for 96G 950DT, got %s", d)
	}
	card144 := &model.AICardProfile{ChipModel: "Ascend 950DT", HBMCapacityGB: 144, SimHardwareName: "ATLAS_950DT_144G"}
	if d, _ := MapDeviceToMSModeling(card144, "Ascend 950DT"); d != "ATLAS_950_486T_144G" {
		t.Fatalf("expected ATLAS_950_486T_144G for 144G 950DT, got %s", d)
	}

	spec := &model.ModelSpec{Name: "DeepSeek-V4.1-Flash", Code: "deepseek-v4.1-flash", SimulationSupported: true}
	id, mapNote, err := MapModelToMSModeling(spec, model.ScenarioBaseline{ModelName: "DeepSeek-V4.1-Flash"})
	if err != nil {
		t.Fatal(err)
	}
	if id != "deepseek-ai/DeepSeek-V4-Flash" && !strings.Contains(id, "DeepSeek-V4-Flash") {
		t.Fatalf("model id=%s", id)
	}
	if mapNote == "" {
		t.Fatal("expected model mapping note")
	}
}

func TestParseInfoMetricsWhenSLOFiltersDropTable(t *testing.T) {
	raw := `
[INFO] [serving_cast.service.agg_throughput_optimizer] Prefill Wave Latency: 353.7226 ms, Prefill Last Wave Latency: 353.7226 ms, Decode Latency: 2.8131 ms, TTFT: 353.7226 ms, TPOT: 3.1585 ms, Output Throughput: 316.61 token/s, Concurrency: 1, parallel: TP=8 | PP=1 | DP=1 | EP=8, Memory Left: 96.71 GB
[INFO] [serving_cast.service.agg_throughput_optimizer] Prefill Wave Latency: 635.6302 ms, Prefill Last Wave Latency: 635.6302 ms, Decode Latency: 5.0311 ms, TTFT: 635.6302 ms, TPOT: 5.6518 ms, Output Throughput: 1415.47 token/s, Concurrency: 8, parallel: TP=1 | PP=1 | DP=8 | EP=8, Memory Left: 87.26 GB
[INFO] [serving_cast.parallel_runner] No results found with ttft 250.0 ms, tpot 15.0 ms
`
	got := ParseThroughputOptimizerOutput(raw, "aggregation")
	applySLASelection(got, raw, model.RecommendRequest{TargetTTFTMS: 250, TargetTPOTMS: 15}, model.ScenarioBaseline{})
	if got.Status != "OK" {
		t.Fatalf("status=%s err=%s", got.Status, got.Error)
	}
	if got.TP != 1 || got.DP != 8 || got.Concurrency != 8 || got.ThroughputTPS != 1415.47 {
		t.Fatalf("expected best overall row when SLA unmet, got %+v", got)
	}
}

func TestBuildThroughputOptimizerArgsAndWebParamsAllScenarios(t *testing.T) {
	spec := &model.ModelSpec{Name: "DeepSeek-V4.1-Flash", SimulationSupported: true}
	card := &model.AICardProfile{ChipModel: "Ascend 950PR", HBMCapacityGB: 128, SimHardwareName: "ATLAS_950PR_32C_128G"}

	// 1. Aggregation with all supplemented params
	aggBase := model.ScenarioBaseline{ModelName: "DeepSeek-V4.1-Flash", DeployMode: "Colocated", NPUsPerNode: 8, TotalNPUs: 8, Quantization: "FP8"}
	aggReq := model.RecommendRequest{
		TotalNPUs: 8, InputLen: 8192, OutputLen: 1024, Concurrency: 64,
		PrefixCacheHitRatio: 0.4, TargetQPS: 12.5, MaxBatchedTokens: 4096,
		TargetTTFTMS: 200, TargetTPOTMS: 12, CompileEnabled: true,
		SpeculativeMethod: "mtp", NumSpeculativeTokens: 2,
	}
	optSpec, err := BuildThroughputOptimizerSpec(aggReq, aggBase, spec, card)
	if err != nil {
		t.Fatal(err)
	}
	webParams := BuildThroughputOptimizerWebParams(optSpec)
	if optSpec.Mode != "aggregation" {
		t.Fatalf("mode=%s", optSpec.Mode)
	}
	if webParams["max-concurrency"] != 64 || webParams["prefix-cache-hit-rate"] != 0.4 || webParams["target-qps"] != 12.5 || webParams["max-batched-tokens"] != 4096 || webParams["compile"] != true {
		t.Fatalf("unexpected webParams: %+v", webParams)
	}
	if webParams["speculative-method"] != "mtp" || webParams["num-speculative-tokens"] != 2 {
		t.Fatalf("unexpected spec decode webParams: %+v", webParams)
	}

	// 2. PD Ratio with auto-shrink
	pdBase := model.ScenarioBaseline{
		ModelName: "DeepSeek-V4.1-Flash", DeployMode: "PD-Disaggregated", NPUsPerNode: 8, TotalNPUs: 16, Quantization: "FP8",
		ParallelConfig: model.ParallelConfig{Prefill: &model.RoleParallelConfig{NPUs: 8}, Decode: &model.RoleParallelConfig{NPUs: 8}},
	}
	_, _, mode, args, notes, err := BuildThroughputOptimizerArgs(model.RecommendRequest{
		TotalNPUs: 8, InputLen: 8192, OutputLen: 1024, Concurrency: 32, TargetTTFTMS: 250, TargetTPOTMS: 15,
	}, pdBase, spec, card)
	if err != nil {
		t.Fatal(err)
	}
	if mode != "pd_ratio" {
		t.Fatalf("mode=%s", mode)
	}
	joined := strings.Join(args, " ")
	if !strings.Contains(joined, "--prefill-devices-per-instance 4") || !strings.Contains(joined, "--decode-devices-per-instance 4") || !strings.Contains(joined, "--max-concurrency 32") {
		t.Fatalf("expected shrunk 4+4 and max-concurrency args, got %s", joined)
	}
	if !strings.Contains(strings.Join(notes, " "), "收缩") {
		t.Fatalf("expected shrink note, got %v", notes)
	}

	// 3. Disagg Prefill & Decode single-phase modes
	pfSpec, err := BuildThroughputOptimizerSpec(model.RecommendRequest{TotalNPUs: 8, InputLen: 4096, OutputLen: 512, SimMode: "disagg_prefill", TargetTTFTMS: 180, TargetTPOTMS: 10}, pdBase, spec, card)
	if err != nil {
		t.Fatal(err)
	}
	pfParams := BuildThroughputOptimizerWebParams(pfSpec)
	if pfSpec.Mode != "disagg_prefill" || pfParams["disagg"] != true || pfParams["ttft-limits"] == nil || pfParams["tpot-limits"] != nil {
		t.Fatalf("unexpected prefill params: %+v", pfParams)
	}
	dcSpec, err := BuildThroughputOptimizerSpec(model.RecommendRequest{TotalNPUs: 8, InputLen: 4096, OutputLen: 512, SimMode: "disagg_decode", TargetTTFTMS: 180, TargetTPOTMS: 12}, pdBase, spec, card)
	if err != nil {
		t.Fatal(err)
	}
	dcParams := BuildThroughputOptimizerWebParams(dcSpec)
	if dcSpec.Mode != "disagg_decode" || dcParams["disagg"] != true || dcParams["tpot-limits"] == nil || dcParams["ttft-limits"] != nil {
		t.Fatalf("unexpected decode params: %+v", dcParams)
	}

	// 4. KV Cache Offload (explicit and PD-Memcache baseline auto-enable)
	memBase := pdBase
	memBase.DeployMode = "PD-Memcache"
	memSpec, err := BuildThroughputOptimizerSpec(model.RecommendRequest{TotalNPUs: 16, InputLen: 16384, OutputLen: 1024}, memBase, spec, card)
	if err != nil {
		t.Fatal(err)
	}
	memParams := BuildThroughputOptimizerWebParams(memSpec)
	if memParams["enable-decode-kv-offload"] != true {
		t.Fatalf("expected enable-decode-kv-offload for PD-Memcache, got %+v", memParams)
	}
}

func TestFitPDInstanceDevicesShrinksToTargetQuota(t *testing.T) {
	pDev, dDev, note, err := fitPDInstanceDevices(8, 8, 8)
	if err != nil {
		t.Fatal(err)
	}
	if pDev != 4 || dDev != 4 {
		t.Fatalf("expected 4+4, got %d+%d", pDev, dDev)
	}
	if !strings.Contains(note, "收缩") {
		t.Fatalf("expected shrink note, got %q", note)
	}
	pDev, dDev, note, err = fitPDInstanceDevices(8, 8, 16)
	if err != nil {
		t.Fatal(err)
	}
	if pDev != 8 || dDev != 8 || note != "" {
		t.Fatalf("expected unchanged 8+8, got %d+%d note=%q", pDev, dDev, note)
	}
	if _, _, _, err = fitPDInstanceDevices(8, 8, 1); err == nil {
		t.Fatal("expected error when target quota cannot host P and D")
	}
}

func TestApplySimulationRewritesServeFlags(t *testing.T) {
	recipe := &model.DeploymentRecipe{
		Sections: []model.RecipeSection{{
			Key:      "startup_prefill",
			Filename: "02_start_prefill.sh",
			Content:  "vllm serve \"/data/models\" \\\n  --tensor-parallel-size 1 --data-parallel-size 8 --max-num-seqs 32\n",
		}},
	}
	sim := &model.SimulationOptimizeResult{
		Status: "OK", Mode: "pd_ratio", TTFTMS: 120, TPOTMS: 9, ThroughputTPS: 1000,
		PrefillTP: 2, PrefillPP: 2, PrefillDP: 4, PrefillConcurrency: 16, PInstances: 1, DInstances: 1,
		PrefillParallel: "TP=2 | PP=2 | DP=4", DecodeParallel: "TP=1 | PP=1 | DP=8",
		PrefillDevices: 8, DecodeDevices: 8, PDRatio: 1, KVOffloadEnabled: true,
		TargetQPS: 10, RecommendedTotalDevices: 32,
	}
	ApplySimulationToRecipe(recipe, model.RecommendRequest{
		TargetTTFTMS: 150, TargetTPOTMS: 10, PrefixCacheHitRatio: 0.5, MaxBatchedTokens: 8192,
	}, model.ScenarioBaseline{TopologySummary: "1P1D"}, sim)
	if !recipe.FromSimulation {
		t.Fatal("expected from_simulation")
	}
	got := recipe.Sections[0].Content
	for _, want := range []string{
		"--tensor-parallel-size 2",
		"--pipeline-parallel-size 2",
		"--data-parallel-size 4",
		"--max-num-seqs 16",
		"--max-num-batched-tokens 8192",
		"--enable-prefix-caching",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("missing flag %q in:\n%s", want, got)
		}
	}
}

func TestRunThroughputOptimizerHTTPScenarios(t *testing.T) {
	var cancelCalled atomic.Int32
	var lastParams map[string]any
	var scenario string
	var pollCount atomic.Int32

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/api/modules":
			_ = json.NewEncoder(w).Encode(map[string]any{"modules": []map[string]any{{"id": "throughput_optimizer"}}})
		case r.Method == http.MethodGet && r.URL.Path == "/api/modules/throughput_optimizer/form-schema":
			_ = json.NewEncoder(w).Encode(map[string]any{"moduleId": "throughput_optimizer", "version": "2.1.0", "fields": []any{}})
		case r.Method == http.MethodPost && r.URL.Path == "/api/jobs":
			var body struct {
				ModuleID          string         `json:"module_id"`
				FormSchemaVersion string         `json:"form_schema_version"`
				Params            map[string]any `json:"params"`
				ExplicitlyTouched []string       `json:"explicitly_touched"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.FormSchemaVersion != "2.1.0" {
				w.WriteHeader(http.StatusUnprocessableEntity)
				_ = json.NewEncoder(w).Encode(map[string]any{"detail": "Validation failed", "fieldErrors": map[string]string{"form_schema_version": "Field required"}})
				return
			}
			if len(body.ExplicitlyTouched) == 0 {
				t.Errorf("expected explicitly_touched to be populated")
			}
			if body.ModuleID != "throughput_optimizer" {
				t.Errorf("unexpected module_id=%s", body.ModuleID)
			}
			lastParams = body.Params
			pollCount.Store(0)
			w.WriteHeader(http.StatusCreated)
			_ = json.NewEncoder(w).Encode(map[string]any{"job_id": "job-" + scenario, "status": "pending"})
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/result"):
			switch scenario {
			case "agg":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"job_id": "job-agg",
					"records": []map[string]any{{
						"config":  map[string]any{"parallel": "TP=2 | PP=1 | DP=4", "concurrency": 64, "num_devices": 8, "batch_size": 32},
						"summary": map[string]any{"mode": "aggregation", "throughput_token_s": 4200.5, "qps": 4.1, "ttft_ms": 140.2, "tpot_ms": 9.3, "kv_cache_size_gb": 54.6, "device_memory_available_gb": 128},
					}},
				})
			case "pd":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"job_id": "job-pd",
					"records": []map[string]any{{
						"config":  map[string]any{"parallel_p": "TP=1 | PP=1 | DP=8", "parallel_d": "TP=2 | PP=1 | DP=4", "p_devices_per_instance": 8, "d_devices_per_instance": 8, "p_batch_size": 64, "d_batch_size": 128, "p_concurrency": 64, "d_concurrency": 128},
						"summary": map[string]any{"mode": "pd_ratio", "balanced_qps": 5.0, "pd_ratio": 1.0, "p_qps": 5.0, "d_qps": 8.0, "ttft_ms": 120.0, "tpot_ms": 8.5},
					}},
				})
			case "log_fallback":
				_ = json.NewEncoder(w).Encode(map[string]any{"job_id": "job-log_fallback", "records": []any{}})
			case "prefill":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"job_id": "job-prefill",
					"records": []map[string]any{{
						"config":  map[string]any{"parallel": "TP=1 | PP=1 | DP=8", "concurrency": 48, "num_devices": 8, "batch_size": 24},
						"summary": map[string]any{"mode": "disagg_prefill", "throughput_token_s": 25000.0, "qps": 6.1, "ttft_ms": 115.0},
					}},
				})
			case "decode":
				_ = json.NewEncoder(w).Encode(map[string]any{
					"job_id": "job-decode",
					"records": []map[string]any{{
						"config":  map[string]any{"parallel": "TP=2 | PP=1 | DP=4", "concurrency": 96, "num_devices": 8, "batch_size": 48},
						"summary": map[string]any{"mode": "disagg_decode", "throughput_token_s": 6800.0, "qps": 6.6, "tpot_ms": 9.8},
					}},
				})
			}
		case r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/log"):
			w.Header().Set("Content-Type", "text/plain")
			_, _ = w.Write([]byte("[INFO] Prefill Wave Latency: 300 ms, TTFT: 300.0 ms, TPOT: 11.2 ms, Output Throughput: 1850.5 token/s, Concurrency: 32, parallel: TP=2 | PP=1 | DP=4 | EP=8\n[INFO] No results found with ttft 100.0 ms, tpot 8.0 ms\n"))
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/cancel"):
			cancelCalled.Add(1)
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "cancelled"})
		case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/api/jobs/"):
			n := pollCount.Add(1)
			switch scenario {
			case "fail":
				_ = json.NewEncoder(w).Encode(map[string]any{"job_id": "job-fail", "status": "failed", "error": "boom", "error_detail": "OOM on simulated device"})
			case "cancel":
				_ = json.NewEncoder(w).Encode(map[string]any{"job_id": "job-cancel", "status": "running", "progress": 0.3, "progress_text": "searching", "poll_interval_ms": 500})
			default:
				if n == 1 {
					_ = json.NewEncoder(w).Encode(map[string]any{"job_id": "job-" + scenario, "status": "running", "progress": 0.45, "progress_text": "evaluating TP/DP", "poll_interval_ms": 500})
				} else {
					_ = json.NewEncoder(w).Encode(map[string]any{"job_id": "job-" + scenario, "status": "succeeded", "progress": 1.0, "progress_text": "done", "result_ready": true, "command": "msmodeling inference throughput-optimizer ..."})
				}
			}
		}
	}))
	defer srv.Close()

	spec := &model.ModelSpec{Name: "DeepSeek-V4.1-Flash", SimulationSupported: true}
	card := &model.AICardProfile{ChipModel: "Ascend 950PR", HBMCapacityGB: 128, SimHardwareName: "ATLAS_950PR_32C_128G"}
	aggBase := model.ScenarioBaseline{ModelName: "DeepSeek-V4.1-Flash", DeployMode: "Colocated", NPUsPerNode: 8, TotalNPUs: 8}
	pdBase := model.ScenarioBaseline{
		ModelName: "DeepSeek-V4.1-Flash", DeployMode: "PD-Disaggregated", NPUsPerNode: 8, TotalNPUs: 16,
		ParallelConfig: model.ParallelConfig{Prefill: &model.RoleParallelConfig{NPUs: 8}, Decode: &model.RoleParallelConfig{NPUs: 8}},
	}

	// Health detection
	t.Setenv("MODBASELIB_MSMODELING_URL", srv.URL)
	st := CheckMSModelingStatus(context.Background())
	if !st.Available || st.Mode != "http" || st.Endpoint != srv.URL {
		t.Fatalf("unexpected status: %+v", st)
	}

	// 1. Aggregation + progress callback + memory breakdown
	scenario = "agg"
	var sawProgress bool
	res, err := RunThroughputOptimizerHTTP(context.Background(), srv.URL, model.RecommendRequest{
		TotalNPUs: 8, InputLen: 4096, OutputLen: 1024, Concurrency: 64, PrefixCacheHitRatio: 0.3, TargetTTFTMS: 200, TargetTPOTMS: 12,
	}, aggBase, spec, card, func(p float64, text, rid string) {
		if p >= 0.45 && rid == "job-agg" {
			sawProgress = true
		}
	})
	if err != nil {
		t.Fatalf("agg failed: %v", err)
	}
	if !sawProgress || res.BackendMode != "http" || res.ThroughputTPS != 4200.5 || res.KVCacheMemoryGB != 54.6 {
		t.Fatalf("unexpected agg result: %+v sawProgress=%v", res, sawProgress)
	}
	if lastParams["max-concurrency"] != float64(64) || lastParams["prefix-cache-hit-rate"] != 0.3 {
		t.Fatalf("missing params in HTTP request: %+v", lastParams)
	}

	// 2. PD Ratio + Capacity Planning
	scenario = "pd"
	res, err = RunThroughputOptimizerHTTP(context.Background(), srv.URL, model.RecommendRequest{
		TotalNPUs: 16, InputLen: 16384, OutputLen: 1024, TargetQPS: 14.0, TargetTTFTMS: 150, TargetTPOTMS: 10,
	}, pdBase, spec, card, nil)
	if err != nil {
		t.Fatalf("pd failed: %v", err)
	}
	if res.Mode != "pd_ratio" || res.BalancedQPS != 5.0 || res.RecommendedTotalDevices != 48 {
		t.Fatalf("unexpected pd result (want 48 recommended cards for 14 QPS @ 5 QPS/16cards): %+v", res)
	}

	// 3. Disagg Prefill & Decode
	scenario = "prefill"
	res, err = RunThroughputOptimizerHTTP(context.Background(), srv.URL, model.RecommendRequest{
		TotalNPUs: 8, InputLen: 4096, OutputLen: 512, SimMode: "disagg_prefill", TargetTTFTMS: 150,
	}, pdBase, spec, card, nil)
	if err != nil || res.Mode != "disagg_prefill" || res.PrefillQPS != 6.1 {
		t.Fatalf("prefill failed: res=%+v err=%v", res, err)
	}
	scenario = "decode"
	res, err = RunThroughputOptimizerHTTP(context.Background(), srv.URL, model.RecommendRequest{
		TotalNPUs: 8, InputLen: 4096, OutputLen: 512, SimMode: "disagg_decode", TargetTPOTMS: 12,
	}, pdBase, spec, card, nil)
	if err != nil || res.Mode != "disagg_decode" || res.DecodeTP != 2 || res.DecodeDP != 4 {
		t.Fatalf("decode failed: res=%+v err=%v", res, err)
	}

	// 4. Log fallback when SLA filter drops all records
	scenario = "log_fallback"
	res, err = RunThroughputOptimizerHTTP(context.Background(), srv.URL, model.RecommendRequest{
		TotalNPUs: 8, InputLen: 4096, OutputLen: 1024, TargetTTFTMS: 100, TargetTPOTMS: 8,
	}, aggBase, spec, card, nil)
	if err != nil || res.Status != "OK" || res.ThroughputTPS != 1850.5 {
		t.Fatalf("log fallback failed: res=%+v err=%v", res, err)
	}

	// 5. Failed job surfaces error_detail
	scenario = "fail"
	_, err = RunThroughputOptimizerHTTP(context.Background(), srv.URL, model.RecommendRequest{
		TotalNPUs: 8, InputLen: 4096, OutputLen: 1024,
	}, aggBase, spec, card, nil)
	if err == nil || !strings.Contains(err.Error(), "OOM on simulated device") {
		t.Fatalf("expected error_detail, got %v", err)
	}

	// 6. Cancel propagates POST /api/jobs/{id}/cancel
	scenario = "cancel"
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	_, err = RunThroughputOptimizerHTTP(ctx, srv.URL, model.RecommendRequest{
		TotalNPUs: 8, InputLen: 4096, OutputLen: 1024,
	}, aggBase, spec, card, nil)
	if err == nil || cancelCalled.Load() < 1 {
		t.Fatalf("expected cancel call, err=%v cancelCalled=%d", err, cancelCalled.Load())
	}
}

func TestRunThroughputOptimizerMock(t *testing.T) {
	spec := &model.ModelSpec{Name: "DeepSeek-V4.1-Flash", Code: "deepseek-v4.1-flash", SimulationSupported: true}
	fp16 := 486.0
	card := &model.AICardProfile{ChipModel: "Ascend 950PR", HBMCapacityGB: 128, FP16BF16TFLOPS: &fp16, SimHardwareName: "ATLAS_950PR_32C_128G"}

	// 1. PD Ratio mode (2N16C PD baseline)
	pdBase := model.ScenarioBaseline{
		Code:               "BL-DSV41F-950PR-2N16C-PD-001",
		ModelName:          "DeepSeek-V4.1-Flash",
		DeployMode:         "PD-Disaggregated",
		NodeCount:          2,
		NPUsPerNode:        8,
		TotalNPUs:          16,
		InputLenAvg:        16384,
		OutputLenAvg:       1024,
		Concurrency:        64,
		TTFTP90MS:          128.5,
		TPOTP90MS:          8.6,
		TotalThroughputTPS: 6800,
		Quantization:       "FP8",
		ParallelConfig: model.ParallelConfig{
			Prefill: &model.RoleParallelConfig{NPUs: 8, TP: 1, PP: 1, DP: 8},
			Decode:  &model.RoleParallelConfig{NPUs: 8, TP: 1, PP: 1, DP: 8},
		},
	}
	pdReq := model.RecommendRequest{
		TotalNPUs:    16,
		InputLen:     16384,
		OutputLen:    1024,
		Concurrency:  64,
		TargetTTFTMS: 150,
		TargetTPOTMS: 10,
		FastSimMode:  true,
	}
	var pdSteps int
	pdRes, err := RunThroughputOptimizerMock(context.Background(), pdReq, pdBase, spec, card, func(progress float64, text string, remoteJobID string) {
		pdSteps++
	})
	if err != nil {
		t.Fatalf("mock pd_ratio failed: %v", err)
	}
	if pdRes.BackendMode != "mock" || pdRes.Status != "OK" || pdRes.Mode != "pd_ratio" {
		t.Fatalf("unexpected pd_ratio mock meta: %+v", pdRes)
	}
	if pdRes.InputParams == nil || pdRes.InputParams["model-id"] == nil || pdRes.InputParams["device"] == nil || pdRes.InputParams["num-devices"] != 16 {
		t.Fatalf("missing expected input_params: %+v", pdRes.InputParams)
	}
	if pdRes.ModelMappingNote != "" && pdRes.DeviceMappingNote == pdRes.ModelMappingNote {
		t.Fatalf("expected DeviceMappingNote not to duplicate ModelMappingNote, got %q", pdRes.DeviceMappingNote)
	}
	if pdRes.TTFTMS <= 0 || pdRes.TPOTMS <= 0 || pdRes.ThroughputTPS <= 0 || pdRes.BalancedQPS <= 0 {
		t.Fatalf("invalid pd_ratio mock metrics: %+v", pdRes)
	}
	if pdSteps < 4 {
		t.Fatalf("expected progress callbacks, got %d", pdSteps)
	}
	if !strings.Contains(pdRes.SummaryNote, "快速模拟模式") {
		t.Fatalf("expected mock note prefix, got %q", pdRes.SummaryNote)
	}
	pdRecipe := &model.DeploymentRecipe{}
	ApplySimulationToRecipe(pdRecipe, pdReq, pdBase, pdRes)
	if !pdRecipe.FromSimulation || pdRecipe.Simulation == nil || pdRecipe.Simulation.BackendMode != "mock" {
		t.Fatalf("ApplySimulationToRecipe failed for pd mock: %+v", pdRecipe)
	}

	// 2. Aggregation mode (1N8C colocated baseline)
	aggBase := model.ScenarioBaseline{
		Code:               "BL-DSV41F-950PR-1N8C-COL-003",
		ModelName:          "DeepSeek-V4.1-Flash",
		DeployMode:         "Colocated",
		NodeCount:          1,
		NPUsPerNode:        8,
		TotalNPUs:          8,
		InputLenAvg:        8192,
		OutputLenAvg:       1024,
		Concurrency:        32,
		TTFTP90MS:          175,
		TPOTP90MS:          10.8,
		TotalThroughputTPS: 3200,
		Quantization:       "FP8",
		ParallelConfig: model.ParallelConfig{
			Colocated: &model.RoleParallelConfig{NPUs: 8, TP: 1, PP: 1, DP: 8},
		},
	}
	aggReq := model.RecommendRequest{
		TotalNPUs:    8,
		InputLen:     8192,
		OutputLen:    1024,
		Concurrency:  32,
		TargetTTFTMS: 200,
		TargetTPOTMS: 12,
		FastSimMode:  true,
	}
	aggRes, err := RunThroughputOptimizerMock(context.Background(), aggReq, aggBase, spec, card, nil)
	if err != nil {
		t.Fatalf("mock aggregation failed: %v", err)
	}
	if aggRes.BackendMode != "mock" || aggRes.Status != "OK" || aggRes.Mode != "aggregation" {
		t.Fatalf("unexpected aggregation mock meta: %+v", aggRes)
	}
	if aggRes.TTFTMS <= 0 || aggRes.TPOTMS <= 0 || aggRes.ThroughputTPS <= 0 || aggRes.Parallel == "" {
		t.Fatalf("invalid aggregation mock metrics: %+v", aggRes)
	}
	if aggRes.InputParams["num-devices"] != 8 {
		t.Fatalf("expected num-devices=8, got %+v", aggRes.InputParams["num-devices"])
	}
	aggRecipe := &model.DeploymentRecipe{}
	ApplySimulationToRecipe(aggRecipe, aggReq, aggBase, aggRes)
	if !aggRecipe.FromSimulation || aggRecipe.ExpectedThroughput <= 0 {
		t.Fatalf("ApplySimulationToRecipe failed for agg mock: %+v", aggRecipe)
	}

	// 3. Context cancellation handling
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	if _, err := RunThroughputOptimizerMock(ctx, aggReq, aggBase, spec, card, nil); err == nil {
		t.Fatal("expected context deadline exceeded error")
	}

	// 4. Env var MODBASELIB_MSMODELING_MODE=mock
	t.Setenv("MODBASELIB_MSMODELING_MODE", "mock")
	if !MSModelingMockMode() {
		t.Fatal("expected MSModelingMockMode() to be true")
	}
	st := CheckMSModelingStatus(context.Background())
	if !st.Available || st.Mode != "mock" {
		t.Fatalf("expected mock status, got %+v", st)
	}
}

func TestPrefixCacheExplicitZeroVsInherit(t *testing.T) {
	spec := &model.ModelSpec{Name: "DeepSeek-V4.1-Flash", SimulationSupported: true}
	card := &model.AICardProfile{ChipModel: "Ascend 950PR", SimHardwareName: "ATLAS_950_486T_128G"}
	bl := model.ScenarioBaseline{
		ModelName: "DeepSeek-V4.1-Flash", ChipModel: "Ascend 950PR", DeployMode: "Colocated",
		NPUsPerNode: 8, TotalNPUs: 8, Quantization: "MXFP4", PrefixCacheHitRatio: 0.35,
		InputLenAvg: 8192, OutputLenAvg: 1024,
	}

	// Unset inherits baseline 0.35
	inh, err := BuildThroughputOptimizerSpec(model.RecommendRequest{
		ChipModel: "Ascend 950PR", TotalNPUs: 8, InputLen: 8192, OutputLen: 1024,
		PrefixCacheHitRatio: 0, PrefixCacheHitRatioSet: false,
	}, bl, spec, card)
	if err != nil {
		t.Fatal(err)
	}
	if inh.PrefixCacheRate != 0.35 {
		t.Fatalf("expected inherited 0.35, got %v", inh.PrefixCacheRate)
	}

	// Explicit 0 stays 0 (cold requests)
	cold, err := BuildThroughputOptimizerSpec(model.RecommendRequest{
		ChipModel: "Ascend 950PR", TotalNPUs: 8, InputLen: 8192, OutputLen: 1024,
		PrefixCacheHitRatio: 0, PrefixCacheHitRatioSet: true,
	}, bl, spec, card)
	if err != nil {
		t.Fatal(err)
	}
	if cold.PrefixCacheRate != 0 {
		t.Fatalf("expected explicit 0 to stay 0, got %v", cold.PrefixCacheRate)
	}
	wp := BuildThroughputOptimizerWebParams(cold)
	if _, leaked := wp["prefix-cache-hit-rate"]; leaked {
		t.Fatalf("expected prefix-cache-hit-rate omitted for explicit 0, got %+v", wp)
	}
}

func TestBuildSimDiffsOnlyRealDifferences(t *testing.T) {
	bl := model.ScenarioBaseline{
		ModelName: "DeepSeek-V4.1-Flash", ChipModel: "Ascend 950PR", DeployMode: "Colocated",
		TotalNPUs: 8, InputLenAvg: 8192, OutputLenAvg: 1024, Concurrency: 32,
		TopologySummary: "PD混合 (TP1/DP8/EP8)",
	}
	sim := &model.SimulationOptimizeResult{
		Mode: "aggregation", Device: "ATLAS_950_486T_128G", ModelID: "deepseek-ai/DeepSeek-V4-Flash",
		TP: 4, PP: 2, DP: 2, Concurrency: 48, BatchSize: 24,
	}
	sameDiffs := buildSimDiffs(model.RecommendRequest{
		ChipModel: "Ascend 950PR", TotalNPUs: 16, InputLen: 16384, OutputLen: 1024, Concurrency: 32,
	}, bl, sim, nil)
	for _, d := range sameDiffs {
		if d.Item == "仿真设备画像" || d.Item == "仿真模型" || d.Item == "目标芯片型号" {
			t.Fatalf("unexpected non-diff row %q when chip/model match: %+v", d.Item, d)
		}
	}

	crossDiffs := buildSimDiffs(model.RecommendRequest{
		ChipModel: "Ascend 950DT", TotalNPUs: 16, InputLen: 16384, OutputLen: 1024, Concurrency: 32,
	}, bl, sim, nil)
	foundChip := false
	for _, d := range crossDiffs {
		if d.Item == "目标芯片型号" && d.BaselineVal == "Ascend 950PR" && d.SimVal == "Ascend 950DT" {
			foundChip = true
		}
	}
	if !foundChip {
		t.Fatalf("expected 目标芯片型号 diff on cross-chip request, got %+v", crossDiffs)
	}
}

func TestParseParallelAndApplySimulationFlags(t *testing.T) {
	for _, tc := range []struct {
		in         string
		tp, pp, dp int
	}{
		{"TP=4 | PP=2 | DP=2", 4, 2, 2},
		{"tp4 pp2 dp2", 4, 2, 2},
		{"TP=1|PP=1|DP=8", 1, 1, 8},
		{"tp2 dp4", 2, 0, 4},
	} {
		tp, pp, dp := parseParallel(tc.in)
		if tp != tc.tp || pp != tc.pp || dp != tc.dp {
			t.Fatalf("parseParallel(%q) = (%d,%d,%d), want (%d,%d,%d)", tc.in, tp, pp, dp, tc.tp, tc.pp, tc.dp)
		}
	}

	tp, pp, dp := parseParallel("tp4 pp2 dp2")
	bl := model.ScenarioBaseline{
		Code: "BL-TEST-SIM-PAR", ModelName: "DeepSeek-V4.1-Flash", ChipModel: "Ascend 950PR",
		DeployMode: "Colocated", EngineName: "vLLM", TotalNPUs: 16,
		TopologySummary: "PD混合 (TP1/DP8/EP8)",
	}
	recipe := &model.DeploymentRecipe{
		DeployMode: "Colocated",
		Sections: []model.RecipeSection{
			{
				Key:      "del_19_startup_colocated",
				Filename: "02_start_service.sh",
				Content: `#!/usr/bin/env bash
vllm serve "${WEIGHT_DIR}" \
  --tensor-parallel-size 1 \
  --data-parallel-size 8 \
  --max-num-seqs 64`,
			},
		},
	}
	ApplySimulationToRecipe(recipe, model.RecommendRequest{ChipModel: "Ascend 950PR", TotalNPUs: 16}, bl, &model.SimulationOptimizeResult{
		Mode: "aggregation", Status: "OK", Parallel: "tp4 pp2 dp2",
		TP: tp, PP: pp, DP: dp, Concurrency: 48, BatchSize: 24,
	})
	got := recipe.Sections[0].Content
	for _, want := range []string{"--tensor-parallel-size 4", "--pipeline-parallel-size 2", "--data-parallel-size 2", "--max-num-seqs 48"} {
		if !strings.Contains(got, want) {
			t.Fatalf("expected %q in updated 02_start_service.sh:\n%s", want, got)
		}
	}
}
