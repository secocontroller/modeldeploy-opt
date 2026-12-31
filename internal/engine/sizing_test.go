package engine

import (
	"context"
	"fmt"
	"testing"

	"modbaselib/internal/model"
)

func TestPlanAndRunHardwareSizingParallelHetero(t *testing.T) {
	cards := []model.AICardProfile{
		{
			ID: 1, CardName: "Ascend 950PR · Atlas 950 (32C/128G)", ChipModel: "Ascend 950PR",
			ArchGeneration: "A5", HBMCapacityGB: 128, HBMBandwidthGBs: 1600,
			FP16BF16TFLOPS: f64p(432), FP8TFLOPS: f64p(865), MXFP4TFLOPS: f64p(1730),
			CubeCoreCount: intp(32), VectorCoreCount: intp(64),
			SupportedPrecisions: []string{"BF16", "FP8", "MXFP4"}, HasOperatorProfile: true, SimHardwareName: "ATLAS_950_486T_128G",
		},
		{
			ID: 2, CardName: "Ascend 950DT · Atlas 950 (32C/144G)", ChipModel: "Ascend 950DT",
			ArchGeneration: "A5", HBMCapacityGB: 144, HBMBandwidthGBs: 4000,
			FP16BF16TFLOPS: f64p(432), FP8TFLOPS: f64p(865), MXFP4TFLOPS: f64p(1730),
			CubeCoreCount: intp(32), VectorCoreCount: intp(64),
			SupportedPrecisions: []string{"BF16", "FP8", "MXFP4"}, HasOperatorProfile: true, SimHardwareName: "ATLAS_950_486T_144G",
		},
	}
	spec := &model.ModelSpec{
		ID: 1, Name: "DeepSeek-V4.1-Flash", TotalParamsB: 552, ActiveParamsB: 16, KVBytesPerToken: 16384, SimulationSupported: true,
	}
	baselines := []model.ScenarioBaseline{
		{ID: 101, ModelID: 1, CardID: func() *int64 { v := int64(1); return &v }(), Maturity: "Verified-Prod"},
	}

	req := model.HardwareSizingRequest{
		ModelQuery:           "DeepSeek-V4.1-Flash",
		InputLen:             8192,
		OutputLen:            1024,
		TargetTTFTMS:         300,
		TargetTPOTMS:         20,
		TargetQPS:            4,
		DeviceCounts:         []int{2, 8},
		QuantizeLinear:       "MXFP4",
		QuantizeAttention:    "FP8",
		SpeculativeMethod:    "mtp",
		NumSpeculativeTokens: 4,
		MaxConcurrency:       4,
		FastSimMode:          true,
	}

	tasks, err := PlanSizingTasks(req, spec, cards)
	if err != nil {
		t.Fatalf("PlanSizingTasks: %v", err)
	}
	if len(tasks) == 0 {
		t.Fatal("expected planned tasks")
	}

	// Verify disagg_prefill tasks never carry speculative-method
	prunedCount := 0
	for _, tk := range tasks {
		if tk.Status == "pruned" {
			prunedCount++
		}
		if tk.Stage == "disagg_prefill" && tk.InputParams != nil {
			if _, hasSpec := tk.InputParams["speculative-method"]; hasSpec {
				t.Fatalf("disagg_prefill task must not include speculative-method: %+v", tk.InputParams)
			}
		}
	}
	if prunedCount == 0 {
		t.Fatalf("expected 2-card tasks to be L1 pruned for 552B MXFP4 model")
	}

	RunHardwareSizingParallel(context.Background(), req, spec, cards, tasks, nil)
	recs, _ := EvaluateSizingRecommendations(req, spec, cards, baselines, tasks)
	if len(recs) == 0 || len(recs) > 3 {
		t.Fatalf("expected 1..3 recommendations, got %d (tasks=%+v)", len(recs), tasks)
	}
	if recs[0].Score <= 0 || recs[0].SummaryReason == "" || recs[0].Tag != "综合最优" {
		t.Fatalf("unexpected top recommendation: %+v", recs[0])
	}
	foundHetero := false
	for _, r := range recs {
		if r.Mode == "pd_hetero" {
			foundHetero = true
			if r.PrefillCardID == r.DecodeCardID {
				t.Fatalf("hetero rec must have different P and D cards: %+v", r)
			}
		}
	}
	if !foundHetero {
		t.Logf("note: hetero option not in Top-3 for this run: %+v", recs)
	}
}

func TestSizingDisaggParamsNoTargetQPSAndNoResultsClassification(t *testing.T) {
	cards := []model.AICardProfile{
		{
			ID: 1, CardName: "Ascend 950PR · Atlas 950 (32C/128G)", ChipModel: "Ascend 950PR",
			ArchGeneration: "A5", HBMCapacityGB: 128, HBMBandwidthGBs: 1600,
			FP16BF16TFLOPS: f64p(432), FP8TFLOPS: f64p(865), MXFP4TFLOPS: f64p(1730),
			SupportedPrecisions: []string{"BF16", "FP8", "MXFP4"}, HasOperatorProfile: true, SimHardwareName: "ATLAS_950_486T_128G",
		},
	}
	spec := &model.ModelSpec{
		ID: 1, Name: "DeepSeek-V4.1-Flash", TotalParamsB: 552, ActiveParamsB: 16, KVBytesPerToken: 16384, SimulationSupported: true,
	}
	req := model.HardwareSizingRequest{
		ModelQuery:     "DeepSeek-V4.1-Flash",
		InputLen:       16384,
		OutputLen:      1024,
		TargetTTFTMS:   150,
		TargetTPOTMS:   10,
		TargetQPS:      4,
		MaxConcurrency: 4,
		FastSimMode:    true,
	}

	tasks, err := PlanSizingTasks(req, spec, cards)
	if err != nil {
		t.Fatalf("PlanSizingTasks: %v", err)
	}
	pCounts := map[int]bool{}
	dCounts := map[int]bool{}
	for _, tk := range tasks {
		if tk.InputParams != nil {
			if _, hasQPS := tk.InputParams["target-qps"]; hasQPS {
				t.Fatalf("sizing single-instance task %s (%s) must not carry target-qps: %+v", tk.TaskID, tk.Stage, tk.InputParams)
			}
		}
		if tk.Stage == "disagg_prefill" {
			pCounts[tk.NumDevices] = true
		}
		if tk.Stage == "disagg_decode" {
			dCounts[tk.NumDevices] = true
		}
	}
	if !pCounts[8] || !pCounts[16] {
		t.Fatalf("expected disagg_prefill auto ladder to include 8 and 16 cards, got %v", pCounts)
	}
	if !dCounts[8] || !dCounts[16] {
		t.Fatalf("expected disagg_decode auto ladder to include 8 and 16 cards, got %v", dCounts)
	}
	if !isMSModelingNoResultsErr(fmt.Errorf("throughput-optimizer 仿真失败: Runner produced no results")) {
		t.Fatalf("expected Runner produced no results to be classified as no_feasible")
	}
	if isMSModelingNoResultsErr(fmt.Errorf("dial tcp 127.0.0.1:8000: connect: connection refused")) {
		t.Fatalf("expected network error NOT to be classified as no_feasible")
	}
}
