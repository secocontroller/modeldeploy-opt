package engine

import (
	"strings"
	"testing"

	"modbaselib/internal/model"
)

func f64p(v float64) *float64 { return &v }
func intp(v int) *int         { return &v }

func TestMatchBaselinesBusinessTypeIsolationAndScoring(t *testing.T) {
	cards := []model.AICardProfile{{
		ID:                  1,
		CardName:            "Ascend 950PR · Atlas 950 (32C/128G)",
		ChipModel:           "Ascend 950PR",
		ArchGeneration:      "A5",
		HBMCapacityGB:       128,
		HBMBandwidthGBs:     1600,
		FP16BF16TFLOPS:      f64p(432),
		FP8TFLOPS:           f64p(865),
		CubeCoreCount:       intp(32),
		SupportedPrecisions: []string{"BF16", "FP16", "FP8"},
		HasOperatorProfile:  true,
	}}
	models := []model.ModelSpec{
		{ID: 1, Name: "TestModel", TotalParamsB: 16, ActiveParamsB: 16, KVBytesPerToken: 1024},
	}

	baselines := []model.ScenarioBaseline{
		{
			ID: 10, Code: "BL-TXT", ModelID: 1, ModelName: "TestModel", BusinessType: "text_gen",
			CardID: func() *int64 { id := int64(1); return &id }(), ChipModel: "Ascend 950PR",
			NodeCount: 1, NPUsPerNode: 8, TotalNPUs: 8, Quantization: "BF16", Maturity: "Verified-Prod",
			InputLenAvg: 4096, OutputLenAvg: 1024, TTFTP90MS: 120, TPOTP90MS: 8,
		},
		{
			ID: 20, Code: "BL-IMG", ModelID: 1, ModelName: "TestModel", BusinessType: "image_gen",
			CardID: func() *int64 { id := int64(1); return &id }(), ChipModel: "Ascend 950PR",
			NodeCount: 1, NPUsPerNode: 8, TotalNPUs: 8, Quantization: "BF16", Maturity: "Verified-Prod",
			WorkloadProfile: &model.WorkloadProfile{Resolution: "1024x1024", Steps: 28, BatchImages: 1},
			SLAAchieved:     &model.BusinessSLAMetrics{E2ELatencyS: 3.2, ImagesPerMin: 18.5},
		},
		{
			ID: 30, Code: "BL-AUD-OK", ModelID: 1, ModelName: "TestModel", BusinessType: "audio_interactive",
			CardID: func() *int64 { id := int64(1); return &id }(), ChipModel: "Ascend 950PR",
			NodeCount: 1, NPUsPerNode: 8, TotalNPUs: 8, Quantization: "BF16", Maturity: "Verified-Prod",
			WorkloadProfile: &model.WorkloadProfile{InputAudioSec: 10, OutputAudioSec: 15},
			SLAAchieved:     &model.BusinessSLAMetrics{TTFAMs: 240, RTF: 0.25, QPS: 16},
		},
		{
			ID: 31, Code: "BL-AUD-REDLINE", ModelID: 1, ModelName: "TestModel", BusinessType: "audio_interactive",
			CardID: func() *int64 { id := int64(1); return &id }(), ChipModel: "Ascend 950PR",
			NodeCount: 1, NPUsPerNode: 8, TotalNPUs: 8, Quantization: "BF16", Maturity: "Verified-Prod",
			WorkloadProfile: &model.WorkloadProfile{InputAudioSec: 10, OutputAudioSec: 15},
			SLAAchieved:     &model.BusinessSLAMetrics{TTFAMs: 240, RTF: 1.15, QPS: 8},
		},
		{
			ID: 40, Code: "BL-VID", ModelID: 1, ModelName: "TestModel", BusinessType: "video_gen",
			CardID: func() *int64 { id := int64(1); return &id }(), ChipModel: "Ascend 950PR",
			NodeCount: 1, NPUsPerNode: 8, TotalNPUs: 8, Quantization: "BF16", Maturity: "Verified-Prod",
			WorkloadProfile: &model.WorkloadProfile{Resolution: "720P", VideoDurationS: 5, Steps: 50},
			SLAAchieved:     &model.BusinessSLAMetrics{E2ELatencyS: 28, VideosPerMin: 2.1},
		},
	}

	// 1. text_gen matches only BL-TXT
	cands, _, _, _ := MatchBaselines(model.RecommendRequest{
		ModelQuery: "TestModel", CardID: 1, NodeCount: 1, TotalNPUs: 8,
		InputLen: 4096, OutputLen: 1024, TargetTTFTMS: 150, TargetTPOTMS: 10,
	}, models, baselines, cards)
	if len(cands) != 1 || cands[0].Baseline.Code != "BL-TXT" {
		t.Fatalf("expected only BL-TXT for text_gen, got %+v", cands)
	}

	// 2. image_gen matches only BL-IMG as T0 when SLA satisfied
	cands, _, _, _ = MatchBaselines(model.RecommendRequest{
		ModelQuery: "TestModel", BusinessType: "image_gen", CardID: 1, NodeCount: 1, TotalNPUs: 8,
		WorkloadProfile: &model.WorkloadProfile{Resolution: "1024x1024", Steps: 28, BatchImages: 1},
		SLATargets:      &model.BusinessSLAMetrics{E2ELatencyS: 5.0, ImagesPerMin: 12.0},
	}, models, baselines, cards)
	if len(cands) != 1 || cands[0].Baseline.Code != "BL-IMG" || cands[0].MatchTier != "T0" {
		t.Fatalf("expected BL-IMG T0 for image_gen, got %+v", cands)
	}

	// 3. audio_interactive ranks OK as T0 and enforces RTF >= 1.0 red-line on BL-AUD-REDLINE
	cands, _, _, _ = MatchBaselines(model.RecommendRequest{
		ModelQuery: "TestModel", BusinessType: "audio_interactive", CardID: 1, NodeCount: 1, TotalNPUs: 8,
		WorkloadProfile: &model.WorkloadProfile{InputAudioSec: 10, OutputAudioSec: 15},
		SLATargets:      &model.BusinessSLAMetrics{TTFAMs: 300, RTF: 0.5, QPS: 10},
	}, models, baselines, cards)
	if len(cands) != 2 {
		t.Fatalf("expected 2 audio candidates, got %d", len(cands))
	}
	if cands[0].Baseline.Code != "BL-AUD-OK" || cands[0].MatchTier != "T0" {
		t.Fatalf("expected BL-AUD-OK T0 first, got %+v", cands[0])
	}
	if cands[1].Baseline.Code != "BL-AUD-REDLINE" || cands[1].MatchTier != "T2" || cands[1].SLAFeasibility != "AT_RISK" {
		t.Fatalf("expected BL-AUD-REDLINE T2 AT_RISK, got %+v", cands[1])
	}
	foundRedline := false
	for _, g := range cands[1].Gaps {
		if strings.Contains(g.Impact, "RTF ≥ 1.0") {
			foundRedline = true
			break
		}
	}
	if !foundRedline {
		t.Fatalf("expected RTF >= 1.0 red-line gap on BL-AUD-REDLINE, got %+v", cands[1].Gaps)
	}

	// 4. video_gen matches only BL-VID as T0
	cands, _, _, _ = MatchBaselines(model.RecommendRequest{
		ModelQuery: "TestModel", BusinessType: "video_gen", CardID: 1, NodeCount: 1, TotalNPUs: 8,
		WorkloadProfile: &model.WorkloadProfile{Resolution: "720P", VideoDurationS: 5, Steps: 50},
		SLATargets:      &model.BusinessSLAMetrics{E2ELatencyS: 35, VideosPerMin: 1.5},
	}, models, baselines, cards)
	if len(cands) != 1 || cands[0].Baseline.Code != "BL-VID" || cands[0].MatchTier != "T0" {
		t.Fatalf("expected BL-VID T0 for video_gen, got %+v", cands)
	}
}
