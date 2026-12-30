package api

import (
	"encoding/json"
	"testing"

	"modbaselib/internal/model"
)

func TestValidateArchiveURI(t *testing.T) {
	accepted := []string{
		"",
		"{{TARGET_WEIGHT_DIR}}",
		"https://www.modelscope.cn/models/deepseek-ai/DeepSeek-V4.1-Flash",
		"http://mirror.internal/models/dsv41",
		"obs://ascend-model-hub/deepseek/dsv41/",
		"s3://bucket/models/dsv41",
		"hf://deepseek-ai/DeepSeek-R1",
		"ms://deepseek-ai/DeepSeek-V4.1-Flash",
	}
	for _, u := range accepted {
		if err := validateArchiveURI("weight_uri", u); err != nil {
			t.Fatalf("expected %q to be accepted, got err=%v", u, err)
		}
	}

	rejected := []string{
		"/mnt/weight/DeepSeek-V4.1-Flash-1017-2card-sim",
		"/data/models/dsv41",
		"./models/dsv41",
		"../models/dsv41",
		"~/models/dsv41",
		"D:/models/dsv41",
		"relative/path/model",
	}
	for _, u := range rejected {
		if err := validateArchiveURI("weight_uri", u); err == nil {
			t.Fatalf("expected %q to be rejected, got nil", u)
		}
	}
}

func TestValidateModelAndBaselineArchiveURIs(t *testing.T) {
	badModel := &model.ModelSpec{
		Name: "Demo",
		Variants: []model.ModelVariant{
			{Name: "v1", Checkpoint: "/mnt/weight/local", ArchiveURL: "https://www.modelscope.cn/models/deepseek-ai/DeepSeek-V4.1-Flash"},
		},
	}
	if err := validateModelArchiveURIs(badModel); err == nil {
		t.Fatalf("expected local checkpoint path to be rejected")
	}

	badModelURL := &model.ModelSpec{
		Name: "Demo",
		Variants: []model.ModelVariant{
			{Name: "v1", Checkpoint: "dsv41-sim", ArchiveURL: "/mnt/weight/local"},
		},
	}
	if err := validateModelArchiveURIs(badModelURL); err == nil {
		t.Fatalf("expected local archive_url to be rejected")
	}

	badBaseline := &model.ScenarioBaseline{
		WeightURI: "https://www.modelscope.cn/models/deepseek-ai/DeepSeek-V4.1-Flash",
		ProfileJSON: json.RawMessage(`{
			"practice": {
				"prefill_weight_uri": "/mnt/weight/prefill-local"
			}
		}`),
	}
	if err := validateBaselineArchiveURIs(badBaseline); err == nil {
		t.Fatalf("expected local profile_json.practice.prefill_weight_uri to be rejected")
	}

	goodBaseline := &model.ScenarioBaseline{
		WeightURI: "https://www.modelscope.cn/models/deepseek-ai/DeepSeek-V4.1-Flash",
		ProfileJSON: json.RawMessage(`{
			"practice": {
				"prefill_weight_uri": "https://www.modelscope.cn/models/Tencent-Hunyuan/Hy4.1-flash?variant=w4a4-engram-bf16",
				"decode_weight_uri": "https://www.modelscope.cn/models/Tencent-Hunyuan/Hy4.1-flash?variant=w4a8-engram-int8"
			}
		}`),
	}
	if err := validateBaselineArchiveURIs(goodBaseline); err != nil {
		t.Fatalf("expected good baseline URIs to pass, got %v", err)
	}
}
