package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNormalizeHFRepoID(t *testing.T) {
	cases := []struct {
		in   string
		want string
		ok   bool
	}{
		{"Qwen/Qwen3-32B", "Qwen/Qwen3-32B", true},
		{"  https://huggingface.co/deepseek-ai/DeepSeek-V3/tree/main ", "deepseek-ai/DeepSeek-V3", true},
		{"https://hf-mirror.com/Qwen/Qwen2.5-7B-Instruct?foo=bar", "Qwen/Qwen2.5-7B-Instruct", true},
		{"https://www.modelscope.cn/models/deepseek-ai/DeepSeek-V4.1-Flash/", "deepseek-ai/DeepSeek-V4.1-Flash", true},
		{"", "", false},
		{"only-one-segment", "", false},
		{"../evil", "", false},
		{"bad owner/repo", "", false},
	}
	for _, tc := range cases {
		got, err := normalizeHFRepoID(tc.in)
		if tc.ok {
			if err != nil || got != tc.want {
				t.Fatalf("normalizeHFRepoID(%q) = (%q, %v), want (%q, nil)", tc.in, got, err, tc.want)
			}
		} else if err == nil {
			t.Fatalf("normalizeHFRepoID(%q) expected error, got %q", tc.in, got)
		}
	}
}

func TestParseHFModelMetadata(t *testing.T) {
	// 1. Dense LLM
	apiDense := []byte(`{"pipeline_tag":"text-generation","tags":["transformers","safetensors"],"safetensors":{"total":7615616512}}`)
	cfgDense := []byte(`{"architectures":["Qwen2ForCausalLM"],"model_type":"qwen2","num_hidden_layers":28,"hidden_size":3584,"max_position_embeddings":32768}`)
	m1 := parseHFModelMetadata("Qwen/Qwen2.5-7B-Instruct", "HuggingFace", apiDense, cfgDense)
	if m1.ArchitectureType != "Dense" || m1.ParameterCount != "7.6B" || m1.LayerCount != 28 || m1.ContextLength != "32K" || m1.FamilyHint != "Qwen" {
		t.Fatalf("unexpected dense metadata: %+v", m1)
	}
	if len(m1.TaskTypes) != 1 || m1.TaskTypes[0] != "文本生成" || len(m1.Modalities) != 1 || m1.Modalities[0] != "Text" {
		t.Fatalf("unexpected dense task/modality: %+v", m1)
	}

	// 2. MoE LLM
	apiMoE := []byte(`{"pipeline_tag":"text-generation","tags":["moe"],"safetensors":{"total":671000000000}}`)
	cfgMoE := []byte(`{"architectures":["DeepseekV3ForCausalLM"],"model_type":"deepseek_v3","num_hidden_layers":61,"hidden_size":7168,"n_routed_experts":256,"num_experts_per_tok":8,"max_position_embeddings":163840}`)
	m2 := parseHFModelMetadata("deepseek-ai/DeepSeek-V3", "HuggingFace", apiMoE, cfgMoE)
	if m2.ArchitectureType != "MoE" || m2.ParameterCount != "671B" || m2.LayerCount != 61 || m2.ContextLength != "160K" || m2.FamilyHint != "DeepSeek" {
		t.Fatalf("unexpected MoE metadata: %+v", m2)
	}
	if !strings.Contains(m2.Description, "256 专家") {
		t.Fatalf("expected MoE description to mention experts: %s", m2.Description)
	}

	// 3. Multimodal VLM with nested text_config + vision_config
	apiVLM := []byte(`{"pipeline_tag":"image-text-to-text","tags":["multimodal","vision"]}`)
	cfgVLM := []byte(`{"architectures":["Qwen2_5_VLForConditionalGeneration"],"model_type":"qwen2_5_vl","vision_config":{"depth":32},"text_config":{"num_hidden_layers":28,"hidden_size":3584,"max_position_embeddings":128000}}`)
	m3 := parseHFModelMetadata("Qwen/Qwen2.5-VL-7B-Instruct", "HuggingFace", apiVLM, cfgVLM)
	if m3.LayerCount != 28 || m3.ContextLength != "128K" || m3.ParameterCount != "7B" {
		t.Fatalf("unexpected VLM metadata: %+v", m3)
	}
	joinedMod := strings.Join(m3.Modalities, ",")
	if !strings.Contains(joinedMod, "Text") || !strings.Contains(joinedMod, "Image") {
		t.Fatalf("expected VLM modalities Text+Image, got %v", m3.Modalities)
	}
}

func TestHandleFetchHFMetadataValidation(t *testing.T) {
	h := NewHandler(nil)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/models/hf-metadata?repo_id=invalid", nil)
	rec := httptest.NewRecorder()
	h.handleFetchHFMetadata(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid repo_id, got %d (%s)", rec.Code, rec.Body.String())
	}
}
