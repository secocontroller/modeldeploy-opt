package engine

import (
	"testing"

	"modbaselib/internal/model"
)

func TestEnginePreferenceMismatchPenalty(t *testing.T) {
	id950PR := int64(1)
	id950DT := int64(2)
	cards := []model.AICardProfile{
		{
			ID:                  id950PR,
			CardName:            "Ascend 950PR · Atlas 950 (32C/128G)",
			ChipModel:           "Ascend 950PR",
			ArchGeneration:      "A5",
			HBMCapacityGB:       128,
			HBMBandwidthGBs:     1600,
			FP8TFLOPS:           f64p(865),
			SupportedPrecisions: []string{"BF16", "FP8", "MXFP4"},
			HasOperatorProfile:  true,
		},
		{
			ID:                  id950DT,
			CardName:            "Ascend 950DT · Atlas 950 (32C/96G)",
			ChipModel:           "Ascend 950DT",
			ArchGeneration:      "A5",
			HBMCapacityGB:       96,
			HBMBandwidthGBs:     1400,
			FP8TFLOPS:           f64p(680),
			SupportedPrecisions: []string{"BF16", "FP8", "MXFP4"},
			HasOperatorProfile:  true,
		},
	}
	models := []model.ModelSpec{
		{
			ID:             1,
			Code:           "deepseek-v4.1-flash",
			Name:           "DeepSeek-V4.1-Flash",
			TotalParamsB:   400,
			ActiveParamsB:  24,
			MaxContextLen:  131072,
			KVBytesPerToken: 890,
		},
	}
	mkBaseline := func(id int64, code, engine string, cardID int64, chip string) model.ScenarioBaseline {
		cid := cardID
		return model.ScenarioBaseline{
			ID:                 id,
			Code:               code,
			Title:              code,
			ModelID:            1,
			ModelName:          "DeepSeek-V4.1-Flash",
			ModelCode:          "deepseek-v4.1-flash",
			CardID:             &cid,
			ChipModel:          chip,
			NodeCount:          1,
			NPUsPerNode:        8,
			TotalNPUs:          8,
			EngineName:         engine,
			EngineVersion:      "v0.35.0",
			DeployMode:         "Colocated",
			Quantization:       "FP8",
			InputLenAvg:        8192,
			OutputLenAvg:       1024,
			TTFTP90MS:          120,
			TPOTP90MS:          8,
			TotalThroughputTPS: 3000,
			Maturity:           "Verified-Prod",
			PublishStatus:      "published",
			BusinessType:       "text_gen",
		}
	}

	blVLLMExact := mkBaseline(1, "BL-VLLM-950PR", "vLLM", id950PR, "Ascend 950PR")
	blSGLangExact := mkBaseline(2, "BL-SGLANG-950PR", "SGLang", id950PR, "Ascend 950PR")
	blSGLangOtherHW := mkBaseline(3, "BL-SGLANG-950DT", "SGLang", id950DT, "Ascend 950DT")

	// 1. No engine preference -> zero penalty, both exact baselines get 100.0 / T0
	cands, _, _, _ := MatchBaselines(model.RecommendRequest{
		ModelQuery:   "DeepSeek-V4.1-Flash",
		CardID:       id950PR,
		ChipModel:    "Ascend 950PR",
		NodeCount:    1,
		TotalNPUs:    8,
		InputLen:     8192,
		OutputLen:    1024,
		TargetTTFTMS: 150,
		TargetTPOTMS: 10,
	}, models, []model.ScenarioBaseline{blVLLMExact, blSGLangExact}, cards)
	if len(cands) != 2 || cands[0].TotalScore != 100.0 || cands[1].TotalScore != 100.0 || cands[0].MatchTier != "T0" || cands[1].MatchTier != "T0" {
		t.Fatalf("expected both baselines 100.0/T0 without engine preference, got %+v", cands)
	}

	// 2. Engine preference SGLang against exact vLLM baseline -> -20.0 (100.0 -> 80.0), T2/Reference, critical engine gap
	cands, _, _, _ = MatchBaselines(model.RecommendRequest{
		ModelQuery:   "DeepSeek-V4.1-Flash",
		CardID:       id950PR,
		ChipModel:    "Ascend 950PR",
		NodeCount:    1,
		TotalNPUs:    8,
		InputLen:     8192,
		OutputLen:    1024,
		TargetTTFTMS: 150,
		TargetTPOTMS: 10,
		EngineName:   "SGLang",
	}, models, []model.ScenarioBaseline{blVLLMExact}, cards)
	if len(cands) != 1 {
		t.Fatalf("expected 1 candidate, got %d", len(cands))
	}
	got := cands[0]
	if got.TotalScore != 80.0 || got.MatchTier != "T2" || got.MatchGrade != "Reference" {
		t.Fatalf("expected engine-mismatched baseline score=80.0 tier=T2 grade=Reference, got score=%.1f tier=%s grade=%s", got.TotalScore, got.MatchTier, got.MatchGrade)
	}
	if got.SLAFeasibility != "LIKELY_PASS" {
		t.Fatalf("expected SLAFeasibility=LIKELY_PASS when only engine mismatches, got %s", got.SLAFeasibility)
	}
	foundCriticalEngine := false
	for _, g := range got.Gaps {
		if g.Dimension == "engine" && g.Severity == "critical" {
			foundCriticalEngine = true
			break
		}
	}
	if !foundCriticalEngine {
		t.Fatalf("expected critical engine gap, got %+v", got.Gaps)
	}

	// 3. Same-engine baseline on mismatched hardware SKU MUST outscore AND outrank mismatched-engine baseline on exact hardware
	cands, _, _, _ = MatchBaselines(model.RecommendRequest{
		ModelQuery:   "DeepSeek-V4.1-Flash",
		CardID:       id950PR,
		ChipModel:    "Ascend 950PR",
		NodeCount:    1,
		TotalNPUs:    8,
		InputLen:     8192,
		OutputLen:    1024,
		TargetTTFTMS: 150,
		TargetTPOTMS: 10,
		EngineName:   "SGLang",
	}, models, []model.ScenarioBaseline{blVLLMExact, blSGLangOtherHW}, cards)
	if len(cands) != 2 {
		t.Fatalf("expected 2 candidates, got %d", len(cands))
	}
	if cands[0].Baseline.Code != "BL-SGLANG-950DT" {
		t.Fatalf("expected same-engine mismatched-HW baseline ranked first, got %s (score=%.1f) ahead of %s (score=%.1f)",
			cands[0].Baseline.Code, cands[0].TotalScore, cands[1].Baseline.Code, cands[1].TotalScore)
	}
	if cands[0].TotalScore <= cands[1].TotalScore {
		t.Fatalf("expected BL-SGLANG-950DT score (%.1f) > BL-VLLM-950PR score (%.1f)", cands[0].TotalScore, cands[1].TotalScore)
	}
}
