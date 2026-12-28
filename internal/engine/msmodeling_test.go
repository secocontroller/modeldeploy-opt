package engine

import (
	"strings"
	"testing"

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
		PrefillTP: 2, PrefillDP: 4, PrefillConcurrency: 16, PInstances: 1, DInstances: 1,
		PrefillParallel: "TP=2 | PP=1 | DP=4", DecodeParallel: "TP=1 | PP=1 | DP=8",
		PrefillDevices: 8, DecodeDevices: 8, PDRatio: 1,
	}
	ApplySimulationToRecipe(recipe, model.RecommendRequest{TargetTTFTMS: 150, TargetTPOTMS: 10}, model.ScenarioBaseline{TopologySummary: "1P1D"}, sim)
	if !recipe.FromSimulation {
		t.Fatal("expected from_simulation")
	}
	got := recipe.Sections[0].Content
	if !strings.Contains(got, "--tensor-parallel-size 2") || !strings.Contains(got, "--data-parallel-size 4") || !strings.Contains(got, "--max-num-seqs 16") {
		t.Fatalf("flags not rewritten: %s", got)
	}
}
