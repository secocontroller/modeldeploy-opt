package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var reParamSizeInName = regexp.MustCompile(`(?i)(?:^|[^0-9a-z])(\d+(?:\.\d+)?[BMKT])(?:[^0-9a-z]|$)`)

type HFModelMetadata struct {
	RepoID           string   `json:"repo_id"`
	Source           string   `json:"source"`
	Name             string   `json:"name"`
	FamilyHint       string   `json:"family_hint"`
	Description      string   `json:"description"`
	TaskTypes        []string `json:"task_types"`
	ArchitectureType string   `json:"architecture_type"`
	Modalities       []string `json:"modalities"`
	ParameterCount   string   `json:"parameter_count"`
	LayerCount       int      `json:"layer_count"`
	ContextLength    string   `json:"context_length"`
	ModelType        string   `json:"model_type,omitempty"`
	ArchitectureName string   `json:"architecture_name,omitempty"`
	HiddenSize       int      `json:"hidden_size,omitempty"`
}

func normalizeHFRepoID(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", fmt.Errorf("请输入模型 ID（格式如 owner/repo，例如 Qwen/Qwen3-32B）")
	}
	if i := strings.IndexAny(s, "?#"); i >= 0 {
		s = s[:i]
	}
	lower := strings.ToLower(s)
	for _, prefix := range []string{
		"https://huggingface.co/",
		"http://huggingface.co/",
		"https://hf-mirror.com/",
		"http://hf-mirror.com/",
		"https://www.modelscope.cn/models/",
		"http://www.modelscope.cn/models/",
		"https://modelscope.cn/models/",
		"http://modelscope.cn/models/",
	} {
		if strings.HasPrefix(lower, prefix) {
			s = s[len(prefix):]
			break
		}
	}
	s = strings.Trim(s, "/")
	parts := strings.Split(s, "/")
	if len(parts) < 2 || strings.TrimSpace(parts[0]) == "" || strings.TrimSpace(parts[1]) == "" {
		return "", fmt.Errorf("模型 ID 格式无效 (%s)，请填写 owner/repo（例如 Qwen/Qwen3-32B）", raw)
	}
	owner, name := strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
	if owner == ".." || name == ".." || strings.ContainsAny(owner+name, " \t\r\n") {
		return "", fmt.Errorf("模型 ID 包含非法字符 (%s)", raw)
	}
	return owner + "/" + name, nil
}

func (h *Handler) handleFetchHFMetadata(w http.ResponseWriter, r *http.Request) {
	repoID, err := normalizeHFRepoID(r.URL.Query().Get("repo_id"))
	if err != nil {
		writeErr(w, http.StatusBadRequest, err.Error())
		return
	}
	meta, err := fetchHFModelMetadata(r.Context(), repoID)
	if err != nil {
		writeErr(w, http.StatusBadGateway, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, meta)
}

func httpGetJSONBytes(ctx context.Context, rawURL, authToken string) ([]byte, int, error) {
	reqCtx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", "AscendRecipe/2.0")
	req.Header.Set("Accept", "application/json")
	if authToken != "" {
		req.Header.Set("Authorization", "Bearer "+authToken)
	}
	client := &http.Client{Timeout: 8 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return body, resp.StatusCode, nil
}

func encodeRepoIDPath(repoID string) string {
	parts := strings.Split(repoID, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return strings.Join(parts, "/")
}

func fetchHFModelMetadata(ctx context.Context, repoID string) (*HFModelMetadata, error) {
	encoded := encodeRepoIDPath(repoID)
	hfToken := strings.TrimSpace(os.Getenv("HF_TOKEN"))

	type remoteSource struct {
		name      string
		apiURL    string
		configURL string
		token     string
	}
	sources := []remoteSource{
		{
			name:      "HuggingFace",
			apiURL:    "https://huggingface.co/api/models/" + encoded,
			configURL: "https://huggingface.co/" + encoded + "/raw/main/config.json",
			token:     hfToken,
		},
		{
			name:      "HF-Mirror",
			apiURL:    "https://hf-mirror.com/api/models/" + encoded,
			configURL: "https://hf-mirror.com/" + encoded + "/raw/main/config.json",
		},
		{
			name:      "ModelScope",
			configURL: "https://www.modelscope.cn/models/" + encoded + "/resolve/master/config.json",
		},
	}

	var errs []string
	for _, src := range sources {
		var apiJSON, cfgJSON []byte
		if src.apiURL != "" {
			if b, _, err := httpGetJSONBytes(ctx, src.apiURL, src.token); err == nil && json.Valid(b) {
				apiJSON = b
			} else if err != nil {
				errs = append(errs, fmt.Sprintf("%s API(%v)", src.name, err))
			}
		}
		if src.configURL != "" {
			if b, _, err := httpGetJSONBytes(ctx, src.configURL, src.token); err == nil && json.Valid(b) {
				cfgJSON = b
			} else if err != nil {
				errs = append(errs, fmt.Sprintf("%s config.json(%v)", src.name, err))
			}
		}
		if len(apiJSON) > 0 || len(cfgJSON) > 0 {
			meta := parseHFModelMetadata(repoID, src.name, apiJSON, cfgJSON)
			return &meta, nil
		}
	}
	return nil, fmt.Errorf("无法从 HuggingFace / HF-Mirror / ModelScope 获取 %s 的模型结构信息：%s", repoID, strings.Join(errs, "；"))
}

func asIntValue(v any) int {
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	case int64:
		return int(t)
	case string:
		n, _ := strconv.Atoi(strings.TrimSpace(t))
		return n
	default:
		return 0
	}
}

func asInt64Value(v any) int64 {
	switch t := v.(type) {
	case float64:
		return int64(t)
	case int:
		return int64(t)
	case int64:
		return t
	case string:
		n, _ := strconv.ParseInt(strings.TrimSpace(t), 10, 64)
		return n
	default:
		return 0
	}
}

func asStringValue(v any) string {
	s, _ := v.(string)
	return strings.TrimSpace(s)
}

func asStringSlice(v any) []string {
	arr, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(arr))
	for _, it := range arr {
		if s := asStringValue(it); s != "" {
			out = append(out, s)
		}
	}
	return out
}

func lookupInt(primary, fallback map[string]any, keys ...string) int {
	for _, k := range keys {
		if n := asIntValue(primary[k]); n > 0 {
			return n
		}
	}
	if fallback != nil {
		for _, k := range keys {
			if n := asIntValue(fallback[k]); n > 0 {
				return n
			}
		}
	}
	return 0
}

func lookupString(primary, fallback map[string]any, keys ...string) string {
	for _, k := range keys {
		if s := asStringValue(primary[k]); s != "" {
			return s
		}
	}
	if fallback != nil {
		for _, k := range keys {
			if s := asStringValue(fallback[k]); s != "" {
				return s
			}
		}
	}
	return ""
}

func detectFamilyHint(owner, name, modelType string) string {
	hay := strings.ToLower(owner + " " + name + " " + modelType)
	families := []struct {
		match string
		label string
	}{
		{"deepseek", "DeepSeek"},
		{"qwen", "Qwen"},
		{"glm", "GLM"},
		{"zhipu", "GLM"},
		{"zai-org", "GLM"},
		{"hunyuan", "Hunyuan"},
		{"hy4", "Hunyuan"},
		{"llama", "Llama"},
		{"mistral", "Mistral"},
		{"internlm", "InternLM"},
		{"internvl", "InternLM"},
		{"baichuan", "Baichuan"},
		{"minimax", "MiniMax"},
		{"gemma", "Gemma"},
		{"yi-", "Yi"},
	}
	for _, f := range families {
		if strings.Contains(hay, f.match) {
			return f.label
		}
	}
	return owner
}

func formatParamCount(total int64, repoName string) string {
	if total >= 1_000_000_000_000 {
		v := float64(total) / 1e12
		if v == float64(int64(v)) {
			return fmt.Sprintf("%.0fT", v)
		}
		return fmt.Sprintf("%.1fT", v)
	}
	if total >= 1_000_000_000 {
		v := float64(total) / 1e9
		if v >= 100 || float64(int64(v*10+0.5))/10 == float64(int64(v+0.5)) {
			return fmt.Sprintf("%.0fB", v)
		}
		return fmt.Sprintf("%.1fB", v)
	}
	if total >= 1_000_000 {
		return fmt.Sprintf("%.0fM", float64(total)/1e6)
	}
	if m := reParamSizeInName.FindStringSubmatch(repoName); len(m) == 2 {
		return strings.ToUpper(m[1])
	}
	return ""
}

func formatContextLength(n int) string {
	if n <= 0 {
		return ""
	}
	if n >= 1048576 && n%1048576 == 0 {
		return fmt.Sprintf("%dM", n/1048576)
	}
	if n >= 1000000 && n%1000000 == 0 {
		return fmt.Sprintf("%dM", n/1000000)
	}
	if n >= 8192 && n%8192 == 0 {
		return fmt.Sprintf("%dK", n/1024)
	}
	if n >= 1000 && n%1000 == 0 {
		return fmt.Sprintf("%dK", n/1000)
	}
	if n >= 1024 && n%1024 == 0 {
		return fmt.Sprintf("%dK", n/1024)
	}
	return strconv.Itoa(n)
}

func containsAny(hay string, needles ...string) bool {
	for _, nd := range needles {
		if strings.Contains(hay, nd) {
			return true
		}
	}
	return false
}

func parseHFModelMetadata(repoID, source string, apiJSON, configJSON []byte) HFModelMetadata {
	parts := strings.SplitN(repoID, "/", 2)
	owner, name := parts[0], parts[1]

	var apiMap, cfgMap, textCfg map[string]any
	if len(apiJSON) > 0 {
		_ = json.Unmarshal(apiJSON, &apiMap)
	}
	if len(configJSON) > 0 {
		_ = json.Unmarshal(configJSON, &cfgMap)
	}
	if cfgMap != nil {
		if tc, ok := cfgMap["text_config"].(map[string]any); ok {
			textCfg = tc
		}
	}

	pipelineTag := strings.ToLower(asStringValue(apiMap["pipeline_tag"]))
	tags := asStringSlice(apiMap["tags"])
	tagsLower := strings.ToLower(strings.Join(tags, " "))

	modelType := lookupString(cfgMap, textCfg, "model_type")
	archs := asStringSlice(cfgMap["architectures"])
	if len(archs) == 0 && textCfg != nil {
		archs = asStringSlice(textCfg["architectures"])
	}
	archName := ""
	if len(archs) > 0 {
		archName = archs[0]
	}

	layerCount := lookupInt(cfgMap, textCfg, "num_hidden_layers", "n_layer", "num_layers")
	hiddenSize := lookupInt(cfgMap, textCfg, "hidden_size", "n_embd", "d_model")
	maxCtx := lookupInt(cfgMap, textCfg, "max_position_embeddings", "seq_length", "n_positions", "model_max_length")

	// Extract safetensors.total if present
	var totalParams int64
	if st, ok := apiMap["safetensors"].(map[string]any); ok {
		totalParams = asInt64Value(st["total"])
	}
	paramCount := formatParamCount(totalParams, name)

	// Architecture type detection
	archHay := strings.ToLower(modelType + " " + strings.Join(archs, " ") + " " + tagsLower)
	numExperts := lookupInt(cfgMap, textCfg, "n_routed_experts", "num_local_experts", "num_experts")
	numExpertsPerTok := lookupInt(cfgMap, textCfg, "num_experts_per_tok", "num_selected_experts")

	archType := "Dense"
	layerTypes := asStringSlice(cfgMap["layer_types"])
	if len(layerTypes) == 0 && textCfg != nil {
		layerTypes = asStringSlice(textCfg["layer_types"])
	}
	distinctLayerTypes := map[string]bool{}
	for _, lt := range layerTypes {
		distinctLayerTypes[lt] = true
	}

	switch {
	case containsAny(tagsLower, "diffusers") || pipelineTag == "text-to-image" || pipelineTag == "text-to-video" || pipelineTag == "image-to-image" || containsAny(strings.ToLower(modelType), "dit", "flux", "unet", "sdxl"):
		archType = "Diffusion / DiT"
	case len(distinctLayerTypes) > 1 || containsAny(archHay, "hybrid", "jamba", "mamba", "linear_attention", "kda"):
		archType = "混合架构 (Hybrid)"
	case numExperts > 1 || numExpertsPerTok > 0 || containsAny(strings.ToLower(modelType+" "+strings.Join(archs, " ")), "moe", "mixtral", "deepseek_v2", "deepseek_v3", "deepseek_v4"):
		archType = "MoE"
	case pipelineTag == "feature-extraction" || pipelineTag == "fill-mask" || containsAny(strings.ToLower(modelType), "bert", "roberta", "bge", "xlm-roberta"):
		archType = "Encoder"
	}

	// Task types detection
	var taskTypes []string
	switch pipelineTag {
	case "text-to-image", "image-to-image":
		taskTypes = []string{"图像生成"}
	case "text-to-video", "image-to-video":
		taskTypes = []string{"视频生成"}
	case "automatic-speech-recognition", "text-to-speech", "audio-text-to-text", "audio-classification":
		taskTypes = []string{"语音交互"}
	case "feature-extraction", "sentence-similarity", "fill-mask":
		taskTypes = []string{"其它"}
	default:
		taskTypes = []string{"文本生成"}
	}

	// Modalities detection
	_, hasVisionCfg := cfgMap["vision_config"]
	_, hasAudioCfg := cfgMap["audio_config"]
	modHay := strings.ToLower(pipelineTag + " " + tagsLower + " " + modelType + " " + archName + " " + name)

	modSet := map[string]bool{}
	var modalities []string
	addMod := func(m string) {
		if !modSet[m] {
			modSet[m] = true
			modalities = append(modalities, m)
		}
	}
	if pipelineTag == "text-to-image" || pipelineTag == "image-to-image" {
		addMod("Text")
		addMod("Image")
	} else if pipelineTag == "text-to-video" || pipelineTag == "image-to-video" {
		addMod("Text")
		addMod("Video")
	} else {
		addMod("Text")
	}
	if hasVisionCfg || containsAny(modHay, "vision", "image-text", "multimodal", "-vl", "_vl", "vlm") {
		addMod("Image")
	}
	if hasAudioCfg || containsAny(modHay, "audio", "speech", "whisper", "omni") {
		addMod("Audio")
	}
	if containsAny(modHay, "video") {
		addMod("Video")
	}

	ctxLen := formatContextLength(maxCtx)
	var descParts []string
	if archName != "" {
		descParts = append(descParts, "基于 "+archName+" 架构")
	} else if modelType != "" {
		descParts = append(descParts, "model_type="+modelType)
	}
	var specParts []string
	if layerCount > 0 {
		specParts = append(specParts, fmt.Sprintf("%d 层", layerCount))
	}
	if hiddenSize > 0 {
		specParts = append(specParts, fmt.Sprintf("hidden_size=%d", hiddenSize))
	}
	if ctxLen != "" {
		specParts = append(specParts, "上下文 "+ctxLen)
	}
	if numExperts > 1 {
		if numExpertsPerTok > 0 {
			specParts = append(specParts, fmt.Sprintf("MoE %d 专家（激活 %d）", numExperts, numExpertsPerTok))
		} else {
			specParts = append(specParts, fmt.Sprintf("MoE %d 专家", numExperts))
		}
	}
	description := ""
	if len(descParts) > 0 || len(specParts) > 0 {
		lead := strings.Join(descParts, "，")
		if len(specParts) > 0 {
			if lead != "" {
				lead += "（" + strings.Join(specParts, "，") + "）"
			} else {
				lead = strings.Join(specParts, "，")
			}
		}
		description = lead + "，已从 " + source + " 自动解析。"
	}

	return HFModelMetadata{
		RepoID:           repoID,
		Source:           source,
		Name:             name,
		FamilyHint:       detectFamilyHint(owner, name, modelType),
		Description:      description,
		TaskTypes:        taskTypes,
		ArchitectureType: archType,
		Modalities:       modalities,
		ParameterCount:   paramCount,
		LayerCount:       layerCount,
		ContextLength:    ctxLen,
		ModelType:        modelType,
		ArchitectureName: archName,
		HiddenSize:       hiddenSize,
	}
}
