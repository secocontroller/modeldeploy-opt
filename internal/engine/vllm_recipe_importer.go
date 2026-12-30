package engine

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
	"modbaselib/internal/model"
)

type vllmCommunityRecipe struct {
	Meta struct {
		Title string `yaml:"title"`
		Slug  string `yaml:"slug"`
		Model string `yaml:"model"`
	} `yaml:"meta"`
	Model    string            `yaml:"model"`
	BaseArgs []string          `yaml:"base_args"`
	BaseEnv  map[string]string `yaml:"base_env"`
	Variants map[string]struct {
		Precision string            `yaml:"precision"`
		ExtraArgs []string          `yaml:"extra_args"`
		Env       map[string]string `yaml:"env"`
	} `yaml:"variants"`
	Features map[string]struct {
		Args []string          `yaml:"args"`
		Env  map[string]string `yaml:"env"`
	} `yaml:"features"`
}

var reNonAlnumSlug = regexp.MustCompile(`[^a-zA-Z0-9]+`)

// ImportVLLMRecipeYAML converts a vllm-project/recipes YAML template (with selected variant & features)
// into a lossless AscendRecipe v2 struct and a Draft/unpublished ScenarioBaseline preview.
func ImportVLLMRecipeYAML(rawYAML string, variant string, enabledFeatures []string, upstreamPath string, targetCard *model.AICardProfile) (*model.RecipeV2, *model.ScenarioBaseline, error) {
	if strings.TrimSpace(rawYAML) == "" {
		return nil, nil, fmt.Errorf("yaml_content 不能为空")
	}
	var src vllmCommunityRecipe
	if err := yaml.Unmarshal([]byte(rawYAML), &src); err != nil {
		return nil, nil, fmt.Errorf("解析 vLLM Recipe YAML 失败: %w", err)
	}

	modelName := strings.TrimSpace(src.Meta.Title)
	if modelName == "" {
		modelName = strings.TrimSpace(src.Model)
	}
	if modelName == "" {
		modelName = strings.TrimSpace(src.Meta.Model)
	}
	if modelName == "" {
		return nil, nil, fmt.Errorf("YAML 中缺少 meta.title 或 model 字段")
	}
	slug := strings.TrimSpace(src.Meta.Slug)
	if slug == "" {
		slug = strings.ToLower(strings.Trim(reNonAlnumSlug.ReplaceAllString(modelName, "-"), "-"))
	}
	if slug == "" {
		slug = "imported"
	}

	// Merge args & env in community order: base -> variant -> enabled features
	allArgs := append([]string{}, src.BaseArgs...)
	mergedEnv := map[string]string{}
	for k, v := range src.BaseEnv {
		mergedEnv[k] = v
	}

	precision := "FP8"
	if vName := strings.TrimSpace(variant); vName != "" && src.Variants != nil {
		v, ok := src.Variants[vName]
		if !ok {
			return nil, nil, fmt.Errorf("未找到指定的 variant: %s", vName)
		}
		if strings.TrimSpace(v.Precision) != "" {
			precision = strings.ToUpper(strings.TrimSpace(v.Precision))
		}
		allArgs = append(allArgs, v.ExtraArgs...)
		for k, val := range v.Env {
			mergedEnv[k] = val
		}
	}

	var appliedFeatures []string
	for _, fk := range enabledFeatures {
		fk = strings.TrimSpace(fk)
		if fk == "" {
			continue
		}
		if f, ok := src.Features[fk]; ok {
			allArgs = append(allArgs, f.Args...)
			for k, val := range f.Env {
				mergedEnv[k] = val
			}
			appliedFeatures = append(appliedFeatures, fk)
		}
	}

	// Filter non-Ascend GPU environment variables & overlay Ascend defaults
	ascendEnv := map[string]string{
		"HCCL_OP_EXPANSION_MODE": "CCU_SCHED",
		"PYTORCH_NPU_ALLOC_CONF": "expandable_segments:True",
	}
	for k, v := range mergedEnv {
		uk := strings.ToUpper(strings.TrimSpace(k))
		if strings.HasPrefix(uk, "CUDA_") || strings.HasPrefix(uk, "ROCM_") ||
			strings.HasPrefix(uk, "VLLM_ROCM_") || strings.HasPrefix(uk, "NCCL_") {
			continue
		}
		ascendEnv[k] = v
	}

	// Dual-track CLI argument parsing: known flags -> semantic layer; unknown flags -> engine.args verbatim
	par := &model.RecipeV2Parallelism{TP: 1, DP: 1}
	sched := &model.RecipeV2Scheduler{}
	feat := &model.RecipeV2Features{Quantization: precision}
	passthrough := make([]string, 0, len(allArgs))

	for i := 0; i < len(allArgs); i++ {
		tok := strings.TrimSpace(allArgs[i])
		nextVal := func() (string, bool) {
			if i+1 < len(allArgs) {
				i++
				return strings.TrimSpace(allArgs[i]), true
			}
			return "", false
		}
		switch tok {
		case "--tensor-parallel-size", "-tp":
			if v, ok := nextVal(); ok {
				if n, err := strconv.Atoi(v); err == nil && n > 0 {
					par.TP = n
				}
			}
		case "--data-parallel-size", "-dp":
			if v, ok := nextVal(); ok {
				if n, err := strconv.Atoi(v); err == nil && n > 0 {
					par.DP = n
				}
			}
		case "--pipeline-parallel-size", "-pp":
			if v, ok := nextVal(); ok {
				if n, err := strconv.Atoi(v); err == nil && n > 0 {
					par.PP = n
				}
			}
		case "--enable-expert-parallel":
			if par.EP == 0 {
				par.EP = maxInt(par.TP*par.DP, 1)
			}
		case "--max-model-len":
			if v, ok := nextVal(); ok {
				if n, err := strconv.Atoi(v); err == nil && n > 0 {
					sched.MaxModelLen = n
				}
			}
		case "--max-num-seqs":
			if v, ok := nextVal(); ok {
				if n, err := strconv.Atoi(v); err == nil && n > 0 {
					sched.MaxNumSeqs = n
				}
			}
		case "--max-num-batched-tokens":
			if v, ok := nextVal(); ok {
				if n, err := strconv.Atoi(v); err == nil && n > 0 {
					sched.MaxNumBatchedTokens = n
				}
			}
		case "--gpu-memory-utilization":
			if v, ok := nextVal(); ok {
				if f, err := strconv.ParseFloat(v, 64); err == nil && f > 0 && f <= 1.0 {
					sched.GPUMemoryUtilization = f
				}
			}
		case "--kv-cache-dtype":
			if v, ok := nextVal(); ok {
				feat.KVCacheDtype = v
			}
		case "--quantization":
			if v, ok := nextVal(); ok {
				feat.Quantization = strings.ToUpper(v)
				precision = feat.Quantization
			}
		case "--enable-prefix-caching":
			feat.EnablePrefixCache = true
		case "--enable-chunked-prefill":
			feat.ChunkedPrefill = &model.RecipeV2ChunkedPrefill{Enabled: true}
		case "--speculative-config":
			if v, ok := nextVal(); ok {
				var sc struct {
					Method               string `json:"method"`
					NumSpeculativeTokens int    `json:"num_speculative_tokens"`
				}
				if json.Unmarshal([]byte(v), &sc) == nil && (sc.Method != "" || sc.NumSpeculativeTokens > 0) {
					feat.SpeculativeDecode = &model.RecipeV2SpecDecode{
						Enabled:   true,
						Method:    sc.Method,
						NumTokens: sc.NumSpeculativeTokens,
					}
				} else {
					passthrough = append(passthrough, tok, v)
				}
			}
		default:
			if tok != "" {
				passthrough = append(passthrough, tok)
			}
		}
	}

	totalNPUs := maxInt(par.TP*par.DP*maxInt(par.PP, 1), 1)
	if totalNPUs < 1 {
		totalNPUs = 8
	}
	hwProfile := "ATLAS_950_486T_128G"
	chipModel := "Ascend 950PR"
	var cardID *int64
	if targetCard != nil {
		if strings.TrimSpace(targetCard.SimHardwareName) != "" {
			hwProfile = strings.TrimSpace(targetCard.SimHardwareName)
		}
		if strings.TrimSpace(targetCard.ChipModel) != "" {
			chipModel = strings.TrimSpace(targetCard.ChipModel)
		}
		id := targetCard.ID
		cardID = &id
	}

	now := time.Now().UTC().Format(time.RFC3339)
	recipeID := fmt.Sprintf("RCP-IMPORT-%s", strings.ToUpper(slug))
	blCode := fmt.Sprintf("BL-%s-IMPORT-DRAFT", strings.ToUpper(slug))
	weightURI := ""
	if strings.TrimSpace(src.Meta.Model) != "" {
		weightURI = "https://huggingface.co/" + strings.TrimSpace(src.Meta.Model)
	} else if strings.TrimSpace(src.Model) != "" {
		weightURI = "https://huggingface.co/" + strings.TrimSpace(src.Model)
	}

	var schedPtr *model.RecipeV2Scheduler
	if sched.MaxModelLen > 0 || sched.MaxNumSeqs > 0 || sched.MaxNumBatchedTokens > 0 || sched.GPUMemoryUtilization > 0 {
		schedPtr = sched
	}

	nodes := 1
	npusPerNode := totalNPUs
	if npusPerNode > 8 {
		nodes = (totalNPUs + 7) / 8
		npusPerNode = 8
	}

	recipeV2 := &model.RecipeV2{
		APIVersion: "ascendrecipe.io/v2",
		Metadata: model.RecipeV2Metadata{
			RecipeID:           recipeID,
			GeneratedAt:        now,
			SourceBaselineCode: blCode,
			Maturity:           "Draft",
			BusinessType:       "text_gen",
			ReuseScope:         "general",
			FromSimulation:     false,
			Upstream: &model.RecipeV2Upstream{
				Source:          "vllm-recipes",
				Path:            strings.TrimSpace(upstreamPath),
				Variant:         strings.TrimSpace(variant),
				EnabledFeatures: appliedFeatures,
			},
		},
		Target: model.RecipeV2Target{
			Model: model.RecipeV2Model{
				Name:       modelName,
				Variant:    strings.TrimSpace(variant),
				ServedName: slug,
			},
			Hardware: model.RecipeV2Hardware{
				Profile:     hwProfile,
				ChipModel:   chipModel,
				TotalNodes:  nodes,
				NPUsPerNode: npusPerNode,
				TotalNPUs:   totalNPUs,
			},
			Workload: model.RecipeV2Workload{
				InputLen:  4096,
				OutputLen: 1024,
			},
			SLAExpected: model.RecipeV2SLAExpected{},
		},
		Artifacts: model.RecipeV2Artifacts{
			Images:  map[string]string{"vllm_a5": "quay.io/ascend/vllm-ascend:v0.35.0-a5"},
			Weights: map[string]string{"default": weightURI},
		},
		Topology: model.RecipeV2Topology{Mode: "colocated"},
		Env:      ascendEnv,
		Roles: map[string]model.RecipeV2Role{
			"colocated": {
				Kind:     "colocated",
				Replicas: 1,
				Placement: model.RecipeV2Placement{
					NodesPerReplica: nodes,
					NPUsPerNode:     npusPerNode,
					DistributedInit: "none",
				},
				Container: model.RecipeV2Container{
					ImageRef:       "vllm_a5",
					WeightRef:      "default",
					ShmSize:        "${SHM_SIZE}",
					NetMode:        "host",
					Ulimits:        []string{"memlock=-1:-1"},
					VisibleDevices: "${VISIBLE_DEVICES}",
					Mounts:         []string{"/usr/local/Ascend/driver:/usr/local/Ascend/driver", "${WEIGHT_DIR}:/models:ro", "${BUNDLE_ROOT}:/opt/ascend-bundle:ro"},
				},
				Parallelism: par,
				Scheduler:   schedPtr,
				Features:    feat,
				Engine: model.RecipeV2Engine{
					Type:       "vllm",
					Entrypoint: "vllm serve",
					Args:       passthrough,
				},
				Healthcheck: &model.RecipeV2Healthcheck{
					Port:        "${SERVICE_PORT}",
					Path:        "/health",
					TimeoutSec:  600,
					IntervalSec: 5,
				},
			},
		},
		Verification: model.RecipeV2Verification{ReportPath: "verify_report.json"},
	}

	baselinePreview := &model.ScenarioBaseline{
		Code:            blCode,
		Title:           fmt.Sprintf("%s (vLLM Recipe 导入草稿)", modelName),
		BusinessType:    "text_gen",
		ModelName:       modelName,
		ModelVariant:    strings.TrimSpace(variant),
		Version:         "v1.0-import",
		Maturity:        "Draft",
		PublishStatus:   "unpublished",
		ReuseScope:      "general",
		CardID:          cardID,
		ChipModel:       chipModel,
		NodeCount:       nodes,
		NPUsPerNode:     npusPerNode,
		TotalNPUs:       totalNPUs,
		EngineName:      "vLLM",
		DeployMode:      "Colocated",
		TopologySummary: fmt.Sprintf("PD混合 (TP%d/DP%d/PP%d)", par.TP, par.DP, maxInt(par.PP, 1)),
		Quantization:    precision,
		KVCacheDtype:    feat.KVCacheDtype,
		InputLenAvg:     4096,
		OutputLenAvg:    1024,
		WeightURI:       weightURI,
		ImageURI:        "quay.io/ascend/vllm-ascend:v0.35.0-a5",
		ParallelConfig: model.ParallelConfig{
			Colocated: &model.RoleParallelConfig{
				Nodes:               nodes,
				NPUs:                totalNPUs,
				TP:                  par.TP,
				DP:                  par.DP,
				PP:                  maxInt(par.PP, 1),
				EP:                  par.EP,
				MaxNumSeqs:          sched.MaxNumSeqs,
				MaxNumBatchedTokens: sched.MaxNumBatchedTokens,
				MaxModelLen:         sched.MaxModelLen,
			},
			EnablePrefixCache: feat.EnablePrefixCache,
		},
		Summary: fmt.Sprintf("从 vllm-recipes 导入（variant=%s, features=%s）", variant, strings.Join(appliedFeatures, ",")),
	}

	return recipeV2, baselinePreview, nil
}
