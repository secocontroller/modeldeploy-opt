package engine

import (
	"regexp"
	"strings"
	"testing"

	"gopkg.in/yaml.v3"
	"modbaselib/internal/model"
)

func TestBuildRecipeV2AndMultiEngineRenderers(t *testing.T) {
	// 1. Cross-node PD + KV pool baseline -> RecipeV2 YAML with zero {{...}} placeholders
	bl := model.ScenarioBaseline{
		ID:                 1,
		Code:               "BL-DSV41F-950DT-3N24C-MEM-TEST",
		ModelName:          "DeepSeek-V4.1-Flash",
		ModelVariant:       "FP8",
		BusinessType:       "text_gen",
		Maturity:           "Verified-Prod",
		ReuseScope:         "general",
		ChipModel:          "Ascend 950DT",
		NodeCount:          3,
		NPUsPerNode:        8,
		TotalNPUs:          24,
		EngineName:         "vLLM",
		EngineVersion:      "v0.35.0",
		DeployMode:         "PD-Memcache",
		KVTransferProtocol: "mooncake",
		Quantization:       "FP8",
		KVCacheDtype:       "fp8",
		InputLenAvg:        32768,
		OutputLenAvg:       1024,
		TargetTTFTMS:       160,
		TargetTPOTMS:       10,
		TTFTP90MS:          138,
		TPOTP90MS:          9.1,
		TotalThroughputTPS: 4608,
		ImageURI:           "quay.io/ascend/vllm-ascend:v0.35.0-a5",
		WeightURI:          "obs://models/dsv41-fp8",
		ParallelConfig: model.ParallelConfig{
			Prefill:           &model.RoleParallelConfig{Nodes: 1, NPUs: 8, TP: 4, DP: 2, PP: 1, EP: 8, MaxNumSeqs: 64, MaxModelLen: 36864, GPUMemoryUtilization: 0.90},
			Decode:            &model.RoleParallelConfig{Nodes: 2, NPUs: 8, TP: 2, DP: 8, PP: 1, EP: 16, MaxNumSeqs: 128, MaxModelLen: 36864, GPUMemoryUtilization: 0.92, EnableSpecDecode: true, SpecTokens: 5},
			KVPoolEnabled:     true,
			KVPoolTier:        "DRAM+SSD",
			KVPoolDRAMGB:      512,
			EnablePrefixCache: true,
		},
	}
	card := &model.AICardProfile{ChipModel: "Ascend 950DT", HBMCapacityGB: 144, SimHardwareName: "ATLAS_950_486T_144G"}
	recipe := GenerateRecipe(model.RecommendRequest{
		ChipModel: "Ascend 950DT", NodeCount: 3, TotalNPUs: 24,
		InputLen: 32768, OutputLen: 1024, TargetTTFTMS: 160, TargetTPOTMS: 10,
	}, model.MatchCandidate{Baseline: bl}, nil, []model.AICardProfile{*card})

	v2 := recipe.RecipeV2
	if v2 == nil || v2.APIVersion != "ascendrecipe.io/v2" {
		t.Fatalf("expected RecipeV2 api_version ascendrecipe.io/v2, got %+v", v2)
	}
	if v2.Topology.Mode != "pd_memcache" || v2.Roles["decode"].Placement.NodesPerReplica != 2 || v2.Roles["decode"].Placement.NodeRankEnv != "NODE_RANK" {
		t.Fatalf("unexpected cross-node PD-Memcache topology/placement: %+v / %+v", v2.Topology, v2.Roles["decode"].Placement)
	}
	yamlText := MarshalRecipeV2YAML(v2)
	if m := regexp.MustCompile(`\{\{[A-Z0-9_]+\}\}`).FindAllString(yamlText, -1); len(m) > 0 {
		t.Fatalf("recipe.yaml must use ${VAR} instead of {{VAR}}, found %v in:\n%s", m, yamlText)
	}
	var parsed model.RecipeV2
	if err := yaml.Unmarshal([]byte(yamlText), &parsed); err != nil {
		t.Fatalf("failed to parse marshaled recipe.yaml v2: %v\n%s", err, yamlText)
	}
	if parsed.Target.Hardware.Profile != "ATLAS_950_486T_144G" || parsed.Roles["prefill"].Parallelism.TP != 4 {
		t.Fatalf("round-trip mismatch: %+v", parsed)
	}
	if strings.Contains(yamlText, "host_hdk:") {
		t.Fatalf("expected artifacts.host_hdk removed from recipe.yaml:\n%s", yamlText)
	}
	for _, forbid := range []string{"recipe_id:", "generated_at:", "source_baseline_code:", "maturity:", "reuse_scope:", "script_override:", "preflight_script:", "rpc_port:", "visible_devices:", "${BUNDLE_ROOT}"} {
		if strings.Contains(yamlText, forbid) {
			t.Fatalf("expected %q removed from pure immutable recipe.yaml:\n%s", forbid, yamlText)
		}
	}
	if strings.Index(yamlText, "\n  prefill:\n") > strings.Index(yamlText, "\n  decode:\n") {
		t.Fatalf("expected roles.prefill ordered before roles.decode:\n%s", yamlText)
	}
	if _, dupProxy := parsed.Artifacts.Images["proxy"]; dupProxy {
		t.Fatalf("expected identical proxy image deduplicated from artifacts.images: %+v", parsed.Artifacts.Images)
	}
	if parsed.Roles["prefill"].Parallelism.PP != 0 || parsed.Roles["prefill"].Parallelism.PCP != 0 {
		t.Fatalf("expected default pp=1/pcp=1 omitted, got %+v", parsed.Roles["prefill"].Parallelism)
	}

	// 2. Renderers: vLLM, SGLang, MindIE
	vllmScript := RenderRoleStartScript("prefill", v2.Roles["prefill"], v2)
	for _, want := range []string{"vllm serve", "--tensor-parallel-size 4", "--data-parallel-size 2", "--enable-prefix-caching", "HCCL_BUFFSIZE"} {
		if !strings.Contains(vllmScript, want) {
			t.Fatalf("expected %q in vLLM script:\n%s", want, vllmScript)
		}
	}

	sgRole := v2.Roles["prefill"]
	sgRole.Engine = model.RecipeV2Engine{Type: "sglang", Version: "v0.4.6-ascend", Entrypoint: "python3 -m sglang.launch_server", Args: []string{"--disaggregation-mode", "prefill"}}
	sgScript := RenderRoleStartScript("prefill", sgRole, v2)
	for _, want := range []string{"sglang.launch_server", "--tp-size 4", "--dp-size 2", "--enable-radix-cache", "--disaggregation-mode"} {
		if !strings.Contains(sgScript, want) {
			t.Fatalf("expected %q in SGLang script:\n%s", want, sgScript)
		}
	}

	miRole := v2.Roles["prefill"]
	miRole.Engine = model.RecipeV2Engine{Type: "mindie"}
	miScript := RenderRoleStartScript("prefill", miRole, v2)
	for _, want := range []string{"MINDIE_WORLD_SIZE=8", "MINDIE_TP_SIZE=4", "mindieservice_daemon"} {
		if !strings.Contains(miScript, want) {
			t.Fatalf("expected %q in MindIE script:\n%s", want, miScript)
		}
	}

	// 3. ApplySimulationToRecipe updates RecipeV2 semantically
	ApplySimulationToRecipe(recipe, model.RecommendRequest{MaxBatchedTokens: 16384}, bl, &model.SimulationOptimizeResult{
		Status: "OK", Mode: "pd_ratio", Engine: "msmodeling", BackendMode: "mock",
		PInstances: 2, DInstances: 1, PrefillTP: 8, PrefillDP: 1, PrefillConcurrency: 48,
		DecodeTP: 4, DecodeDP: 2, DecodeConcurrency: 96, TTFTMS: 120.5, TPOTMS: 8.2, ThroughputTPS: 6200, BalancedQPS: 6.0,
	})
	if !recipe.RecipeV2.Metadata.FromSimulation || recipe.RecipeV2.Roles["prefill"].Replicas != 2 ||
		recipe.RecipeV2.Roles["prefill"].Parallelism.TP != 8 || recipe.RecipeV2.Roles["decode"].Scheduler.MaxNumSeqs != 96 {
		t.Fatalf("expected simulation overlay on RecipeV2 roles, got %+v", recipe.RecipeV2.Roles)
	}
}

func TestImportVLLMRecipeYAMLDualTrack(t *testing.T) {
	rawYAML := `
meta:
  title: DeepSeek-V3
  slug: deepseek-v3
  model: deepseek-ai/DeepSeek-V3
base_args:
  - --trust-remote-code
  - --tensor-parallel-size
  - "8"
  - --max-model-len
  - "65536"
  - --enable-prefix-caching
base_env:
  CUDA_VISIBLE_DEVICES: "0,1,2,3,4,5,6,7"
  ROCM_USE_FLASH: "1"
  VLLM_USE_V2_MODEL_RUNNER: "1"
variants:
  fp8:
    precision: fp8
    extra_args:
      - --kv-cache-dtype
      - fp8
      - --gpu-memory-utilization
      - "0.92"
features:
  tool_calling:
    args:
      - --enable-auto-tool-choice
      - --tool-call-parser
      - deepseek_v3
`
	card := &model.AICardProfile{ID: 1, ChipModel: "Ascend 950PR", SimHardwareName: "ATLAS_950_486T_128G"}
	v2, bl, err := ImportVLLMRecipeYAML(rawYAML, "fp8", []string{"tool_calling"}, "models/deepseek-ai/DeepSeek-V3.yaml", card)
	if err != nil {
		t.Fatalf("ImportVLLMRecipeYAML failed: %v", err)
	}
	if v2.APIVersion != "ascendrecipe.io/v2" || v2.Metadata.Upstream == nil || v2.Metadata.Upstream.Source != "vllm-recipes" {
		t.Fatalf("unexpected upstream metadata: %+v", v2.Metadata)
	}
	if bl.Maturity != "Draft" || bl.PublishStatus != "unpublished" {
		t.Fatalf("expected Draft/unpublished baseline, got %s/%s", bl.Maturity, bl.PublishStatus)
	}
	col := v2.Roles["colocated"]
	if col.Parallelism.TP != 8 || col.Scheduler.MaxModelLen != 65536 || col.Scheduler.GPUMemoryUtilization != 0.92 ||
		col.Features.Quantization != "FP8" || col.Features.KVCacheDtype != "fp8" || !col.Features.EnablePrefixCache {
		t.Fatalf("dual-track semantic extraction mismatch: par=%+v sched=%+v feat=%+v", col.Parallelism, col.Scheduler, col.Features)
	}
	// Known flags removed; unknown flags preserved in order
	argsJoined := strings.Join(col.Engine.Args, " ")
	if strings.Contains(argsJoined, "--tensor-parallel-size") || strings.Contains(argsJoined, "--max-model-len") {
		t.Fatalf("expected semantic flags stripped from engine.args, got %v", col.Engine.Args)
	}
	wantOrder := []string{"--trust-remote-code", "--enable-auto-tool-choice", "--tool-call-parser", "deepseek_v3"}
	if strings.Join(col.Engine.Args, "|") != strings.Join(wantOrder, "|") {
		t.Fatalf("expected passthrough args %v, got %v", wantOrder, col.Engine.Args)
	}
	// Non-Ascend GPU env vars stripped
	if _, ok := v2.Env["CUDA_VISIBLE_DEVICES"]; ok {
		t.Fatalf("expected CUDA_VISIBLE_DEVICES filtered out, got %+v", v2.Env)
	}
	if _, ok := v2.Env["ROCM_USE_FLASH"]; ok {
		t.Fatalf("expected ROCM_USE_FLASH filtered out, got %+v", v2.Env)
	}
	if v2.Env["VLLM_USE_V2_MODEL_RUNNER"] != "1" || v2.Env["HCCL_OP_EXPANSION_MODE"] != "CCU_SCHED" {
		t.Fatalf("unexpected merged Ascend env: %+v", v2.Env)
	}
}

func TestRecipeV2ContainerConfigsAndEngineArgs(t *testing.T) {
	profile := []byte(`{
		"practice": {
			"pd_same_container": true,
			"container_configs": {
				"prefill": {
					"custom_override": false,
					"extra_items": [
						{"key": "-v", "value": "/mnt/nvme0:/data/kv_cache"},
						{"key": "--device", "value": "/dev/infiniband"},
						{"key": "--shm-size", "value": "256g"},
						{"key": "--privileged", "value": ""}
					]
				}
			}
		}
	}`)
	bl := model.ScenarioBaseline{
		Code:               "BL-V2-ALIGN",
		ModelName:          "DeepSeek-V4.1-Flash",
		ChipModel:          "Ascend 950PR",
		DeployMode:         "PD-Disaggregated",
		EngineName:         "vLLM",
		EngineVersion:      "v0.35.0rc1-a5",
		ImageURI:           "quay.io/ascend/vllm-ascend:v0.35.0rc1-a5",
		KVTransferProtocol: "MooncakeConnectorV2",
		NodeCount:          2,
		NPUsPerNode:        8,
		TotalNPUs:          16,
		ProfileJSON:        profile,
	}
	dels := []model.Deliverable{
		{
			Category: "prefill",
			Title:    "Prefill start",
			Filename: "02_start_prefill.sh",
			Content: `#!/usr/bin/env bash
vllm serve "${WEIGHT_DIR}" \
  --served-model-name deepseek-v4.1-flash \
  --host 0.0.0.0 \
  --port "${SERVICE_PORT}" \
  --tensor-parallel-size 1 \
  --data-parallel-size 8 \
  --data-parallel-address 10.10.1.11 \
  --data-parallel-rpc-port 13355 \
  --trust-remote-code \
  --kv-transfer-config '{"kv_connector":"MooncakeConnectorV2"}'`,
		},
		{
			Category: "decode",
			Title:    "Decode start",
			Filename: "03_start_decode.sh",
			Content: `#!/usr/bin/env bash
vllm serve "${WEIGHT_DIR}" \
  --model-path /models \
  --served-model-name deepseek-v4.1-flash \
  --host 0.0.0.0 \
  --port "${SERVICE_PORT}" \
  --enable-expert-parallel \
  --speculative-config '{"method":"dspark","num_speculative_tokens":5}' \
  --reasoning-parser deepseek_r1`,
		},
	}
	bl.ParallelConfig = model.ParallelConfig{
		Prefill: &model.RoleParallelConfig{TP: 1, DP: 8, EP: 8, PP: 1, PCP: 1},
		Decode:  &model.RoleParallelConfig{TP: 1, DP: 8, EP: 8, PP: 1, PCP: 1, EnableSpecDecode: true, SpecTokens: 5},
	}
	recipe := GenerateRecipe(model.RecommendRequest{
		ChipModel: "Ascend 950PR", NodeCount: 2, TotalNPUs: 16,
	}, model.MatchCandidate{Baseline: bl}, dels, []model.AICardProfile{
		{ChipModel: "Ascend 950DT", SimHardwareName: "ATLAS_950_486T_144G"},
		{ChipModel: "Ascend 950PR", SimHardwareName: "ATLAS_950_486T_128G"},
	})

	// Determinism: two calls produce byte-identical recipe.yaml
	recipe2 := GenerateRecipe(model.RecommendRequest{
		ChipModel: "Ascend 950PR", NodeCount: 2, TotalNPUs: 16,
	}, model.MatchCandidate{Baseline: bl}, dels, []model.AICardProfile{
		{ChipModel: "Ascend 950DT", SimHardwareName: "ATLAS_950_486T_144G"},
		{ChipModel: "Ascend 950PR", SimHardwareName: "ATLAS_950_486T_128G"},
	})
	if recipe.RecipeYAML != recipe2.RecipeYAML {
		t.Fatalf("recipe.yaml must be byte-identical across repeated generations")
	}

	v2 := recipe.RecipeV2
	if v2.Topology.KVTransfer.Protocol != "MooncakeConnectorV2" {
		t.Fatalf("expected kv_transfer.protocol casing preserved, got %q", v2.Topology.KVTransfer.Protocol)
	}
	for _, rKey := range []string{"prefill", "decode"} {
		c := v2.Roles[rKey].Container
		if c.ShmSize != "256g" {
			t.Fatalf("%s expected shm_size=256g override, got %q", rKey, c.ShmSize)
		}
		if !strings.Contains(strings.Join(c.Mounts, ","), "/mnt/nvme0:/data/kv_cache") {
			t.Fatalf("%s missing extra mount in %v", rKey, c.Mounts)
		}
		if !strings.Contains(strings.Join(c.Devices, ","), "/dev/infiniband") {
			t.Fatalf("%s missing device in %v", rKey, c.Devices)
		}
		if !strings.Contains(strings.Join(c.ExtraArgs, ","), "--privileged") {
			t.Fatalf("%s missing --privileged in %v", rKey, c.ExtraArgs)
		}
	}
	pArgs := strings.Join(v2.Roles["prefill"].Engine.Args, " ")
	for _, forbid := range []string{"--served-model-name", "--host", "--port", "${WEIGHT_DIR}", "--tensor-parallel-size", "--data-parallel-size", "--data-parallel-address", "10.10.1.11", "--data-parallel-rpc-port", "13355"} {
		if strings.Contains(pArgs, forbid) {
			t.Fatalf("prefill engine.args should strip %q, got %v", forbid, v2.Roles["prefill"].Engine.Args)
		}
	}
	for _, want := range []string{"--trust-remote-code", "--kv-transfer-config"} {
		if !strings.Contains(pArgs, want) {
			t.Fatalf("prefill engine.args missing %q, got %v", want, v2.Roles["prefill"].Engine.Args)
		}
	}
	dArgs := strings.Join(v2.Roles["decode"].Engine.Args, " ")
	if strings.Contains(dArgs, "--model-path") || strings.Contains(dArgs, "--enable-expert-parallel") || strings.Contains(dArgs, "--speculative-config") || !strings.Contains(dArgs, "--reasoning-parser") {
		t.Fatalf("unexpected decode engine.args: %v", v2.Roles["decode"].Engine.Args)
	}
	if v2.Roles["decode"].Features.SpeculativeDecode == nil || v2.Roles["decode"].Features.SpeculativeDecode.Method != "dspark" {
		t.Fatalf("expected speculative_decode.method=dspark extracted, got %+v", v2.Roles["decode"].Features.SpeculativeDecode)
	}
	if v2.Roles["prefill"].Parallelism.PP != 0 || v2.Roles["prefill"].Parallelism.PCP != 0 || v2.Roles["prefill"].Parallelism.TP != 1 || v2.Roles["prefill"].Parallelism.DP != 8 {
		t.Fatalf("expected tp/dp preserved and pp/pcp omitted, got %+v", v2.Roles["prefill"].Parallelism)
	}

	// Hardware profile matches baseline chip_model (950DT -> 144G), not mismatched request card (950PR -> 128G)
	blDT := bl
	blDT.ChipModel = "Ascend 950DT"
	recDT := GenerateRecipe(model.RecommendRequest{
		ChipModel: "Ascend 950PR", NodeCount: 2, TotalNPUs: 16,
	}, model.MatchCandidate{Baseline: blDT}, nil, []model.AICardProfile{
		{ChipModel: "Ascend 950PR", SimHardwareName: "ATLAS_950_486T_128G"},
		{ChipModel: "Ascend 950DT", SimHardwareName: "ATLAS_950_486T_144G"},
	})
	if recDT.RecipeV2.Target.Hardware.Profile != "ATLAS_950_486T_144G" {
		t.Fatalf("expected 950DT hardware profile ATLAS_950_486T_144G, got %q", recDT.RecipeV2.Target.Hardware.Profile)
	}

	// Single-node colocated omits inter_node_network ("无" / none) and rpc_port
	colBL := model.ScenarioBaseline{
		Code:       "BL-COL-1N",
		ModelName:  "DeepSeek-V4.1-Flash",
		ChipModel:  "Ascend 950PR",
		DeployMode: "Colocated",
		EngineName: "vLLM",
		NodeCount:  1,
		NPUsPerNode: 8,
		TotalNPUs:  8,
	}
	colRecipe := GenerateRecipe(model.RecommendRequest{
		ChipModel: "Ascend 950PR", NodeCount: 1, TotalNPUs: 8,
		DeployHardwareConfig: &model.DeployHardwareConfig{InterNodeNetwork: "无"},
	}, model.MatchCandidate{Baseline: colBL}, nil, nil)
	if colRecipe.RecipeV2.Topology.InterNodeNetwork != "" {
		t.Fatalf("expected single-node inter_node_network omitted, got %q", colRecipe.RecipeV2.Topology.InterNodeNetwork)
	}
	if colRecipe.RecipeV2.Roles["colocated"].Placement.RPCPort != "" {
		t.Fatalf("expected single-node colocated rpc_port omitted, got %q", colRecipe.RecipeV2.Roles["colocated"].Placement.RPCPort)
	}
}
