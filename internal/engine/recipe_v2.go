package engine

import (
	"bytes"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
	"modbaselib/internal/model"
)

var (
	reRuntimeBraceVar = regexp.MustCompile(`\{\{([A-Z0-9_]+)\}\}`)
	redactionKeys     = map[string]bool{
		"TARGET_IMAGE_URI":  true,
		"TARGET_WEIGHT_DIR": true,
	}
)

// sanitizeRecipeV2Vars converts runtime {{VAR}} tokens to ${VAR} per AC-08,
// while preserving customer-specific redaction markers {{TARGET_IMAGE_URI}} / {{TARGET_WEIGHT_DIR}}.
func sanitizeRecipeV2Vars(s string) string {
	return reRuntimeBraceVar.ReplaceAllStringFunc(s, func(m string) string {
		key := m[2 : len(m)-2]
		if redactionKeys[key] {
			return m
		}
		return "${" + key + "}"
	})
}

func normalizeRecipeV2Mode(deployMode string) string {
	m := strings.ToLower(strings.TrimSpace(deployMode))
	switch {
	case strings.Contains(m, "memcache") || strings.Contains(m, "kv池化") || strings.Contains(m, "kv 池化"):
		return "pd_memcache"
	case strings.Contains(m, "epd"):
		return "epd_disaggregated"
	case strings.Contains(m, "pd-disagg") || strings.Contains(m, "pd分离"):
		return "pd_disaggregated"
	default:
		return "colocated"
	}
}

func normalizeEngineType(engineName string) string {
	e := strings.ToLower(strings.TrimSpace(engineName))
	switch {
	case strings.Contains(e, "sglang"):
		return "sglang"
	case strings.Contains(e, "mindie"):
		return "mindie"
	case strings.Contains(e, "vllm"):
		return "vllm"
	case e == "":
		return "vllm"
	default:
		return "custom"
	}
}

func defaultEngineEntrypoint(engineType string) string {
	switch engineType {
	case "sglang":
		return "python3 -m sglang.launch_server"
	case "mindie":
		return "mindieservice_daemon"
	case "vllm":
		return "vllm serve"
	default:
		return ""
	}
}

func roleConfigFiles(roleKey string, sections []model.RecipeSection) []string {
	var out []string
	seen := map[string]bool{}
	for _, sec := range sections {
		fn := filepath.Base(strings.TrimSpace(sec.Filename))
		low := strings.ToLower(fn)
		if strings.HasSuffix(low, ".conf") || strings.HasSuffix(low, ".py") {
			if roleKey == "prefill" || roleKey == "decode" || roleKey == "colocated" {
				if !seen[fn] {
					seen[fn] = true
					out = append(out, fn)
				}
			}
		}
	}
	return out
}

func buildRoleParallelAndFeatures(rc *model.RoleParallelConfig, quant, kvDtype string, enablePrefixCache bool) (*model.RecipeV2Parallelism, *model.RecipeV2Scheduler, *model.RecipeV2Features) {
	par := &model.RecipeV2Parallelism{TP: 1, DP: 1}
	sched := &model.RecipeV2Scheduler{}
	feat := &model.RecipeV2Features{
		Quantization:      quant,
		KVCacheDtype:      kvDtype,
		EnablePrefixCache: enablePrefixCache,
	}
	if rc != nil {
		par.TP = rc.TP
		par.DP = rc.DP
		par.PP = rc.PP
		par.EP = rc.EP
		par.PCP = rc.PCP
		sched.MaxNumSeqs = rc.MaxNumSeqs
		sched.MaxNumBatchedTokens = rc.MaxNumBatchedTokens
		sched.MaxModelLen = rc.MaxModelLen
		sched.GPUMemoryUtilization = rc.GPUMemoryUtilization
		feat.MoEBackend = rc.MoEBackend
		feat.EnableEPLB = rc.EnableEPLB
		feat.EPLBRedundantExperts = rc.EPLBRedundantExperts
		feat.EngramCPUOffload = rc.EngramCPUOffload
		feat.GraphMode = rc.ACLGraphMode
		if rc.EnableSpecDecode {
			feat.SpeculativeDecode = &model.RecipeV2SpecDecode{
				Enabled:   true,
				NumTokens: rc.SpecTokens,
			}
		}
	}
	if sched.MaxNumSeqs == 0 && sched.MaxNumBatchedTokens == 0 && sched.MaxModelLen == 0 && sched.GPUMemoryUtilization == 0 {
		sched = nil
	}
	return par, sched, feat
}

func parseEnvMapFromDeployConfig(raw string) map[string]string {
	out := map[string]string{}
	for _, kv := range parseExtraEnvLines(raw) {
		if idx := strings.Index(kv, "="); idx > 0 {
			k := strings.TrimSpace(kv[:idx])
			v := strings.Trim(strings.TrimSpace(kv[idx+1:]), `"'`)
			out[k] = sanitizeRecipeV2Vars(v)
		}
	}
	if len(out) == 0 {
		return map[string]string{
			"HCCL_OP_EXPANSION_MODE": "CCU_SCHED",
			"HCCL_BUFFSIZE":          "1600",
			"PYTORCH_NPU_ALLOC_CONF": "expandable_segments:True",
			"OMP_PROC_BIND":          "false",
		}
	}
	return out
}

// BuildRecipeV2 constructs the full ascendrecipe.io/v2 declarative recipe
// from an existing DeploymentRecipe and optional ScenarioBaseline / AICardProfile.
func BuildRecipeV2(recipe *model.DeploymentRecipe, baseline *model.ScenarioBaseline, card *model.AICardProfile) *model.RecipeV2 {
	if recipe == nil {
		return nil
	}
	mode := normalizeRecipeV2Mode(recipe.DeployMode)
	proxyMode := strings.ToLower(strings.TrimSpace(recipe.ProxyMode))
	if proxyMode != "custom" {
		proxyMode = "bundled"
	}
	proxyModeV2 := "bundled"
	if proxyMode == "custom" {
		proxyModeV2 = "customer_provided"
	}

	bt := "text_gen"
	maturity := ""
	engineName := ""
	engineVer := ""
	totalNodes, npusPerNode, totalNPUs := 1, 8, 8
	chipModel := ""
	hwProfile := ""
	servedName := strings.TrimSpace(strings.ToLower(recipe.ModelName))
	if recipe.DeployContext != nil && strings.TrimSpace(recipe.DeployContext.ServedModelName) != "" {
		servedName = strings.TrimSpace(recipe.DeployContext.ServedModelName)
	}
	if servedName == "" {
		servedName = "model"
	}

	wl := model.RecipeV2Workload{}
	sla := model.RecipeV2SLAExpected{
		TTFTMS:        recipe.ExpectedTTFTMS,
		TPOTMS:        recipe.ExpectedTPOTMS,
		ThroughputTPS: recipe.ExpectedThroughput,
	}
	gates := &model.RecipeV2Gates{}

	var pc model.ParallelConfig
	kvProto := "none"
	if baseline != nil {
		if strings.TrimSpace(baseline.BusinessType) != "" {
			bt = baseline.BusinessType
		}
		maturity = baseline.Maturity
		engineName = baseline.EngineName
		engineVer = baseline.EngineVersion
		if baseline.NodeCount > 0 {
			totalNodes = baseline.NodeCount
		}
		if baseline.NPUsPerNode > 0 {
			npusPerNode = baseline.NPUsPerNode
		}
		if baseline.TotalNPUs > 0 {
			totalNPUs = baseline.TotalNPUs
		}
		chipModel = baseline.ChipModel
		pc = baseline.ParallelConfig
		if strings.TrimSpace(baseline.KVTransferProtocol) != "" {
			kvProto = strings.TrimSpace(baseline.KVTransferProtocol)
		}
		if bt == "text_gen" {
			wl.InputLen = baseline.InputLenAvg
			wl.OutputLen = baseline.OutputLenAvg
			wl.PrefixCacheHitRatio = baseline.PrefixCacheHitRatio
			gates.MaxTTFTMS = baseline.TargetTTFTMS
			gates.MaxTPOTMS = baseline.TargetTPOTMS
			if baseline.QPS > 0 {
				gates.MinQPS = baseline.QPS
			}
		} else {
			if baseline.WorkloadProfile != nil {
				wl.Resolution = baseline.WorkloadProfile.Resolution
				wl.Steps = baseline.WorkloadProfile.Steps
				wl.BatchImages = baseline.WorkloadProfile.BatchImages
				wl.VideoDurationS = baseline.WorkloadProfile.VideoDurationS
				wl.InputAudioSec = baseline.WorkloadProfile.InputAudioSec
				wl.OutputAudioSec = baseline.WorkloadProfile.OutputAudioSec
			}
			if baseline.SLAAchieved != nil {
				sla.TTFTMS = 0
				sla.TPOTMS = 0
				sla.ThroughputTPS = 0
				sla.E2ELatencyS = baseline.SLAAchieved.E2ELatencyS
				sla.ImagesPerMin = baseline.SLAAchieved.ImagesPerMin
				sla.VideosPerMin = baseline.SLAAchieved.VideosPerMin
				sla.TTFAMs = baseline.SLAAchieved.TTFAMs
				sla.RTF = baseline.SLAAchieved.RTF
				sla.QPS = baseline.SLAAchieved.QPS
			}
			if baseline.SLATargets != nil {
				gates.MaxRTF = baseline.SLATargets.RTF
				gates.MinQPS = baseline.SLATargets.QPS
			}
		}
	}
	if card != nil {
		if strings.TrimSpace(card.SimHardwareName) != "" {
			hwProfile = strings.TrimSpace(card.SimHardwareName)
		}
		if chipModel == "" {
			chipModel = card.ChipModel
		}
	}
	if hwProfile == "" {
		if chipModel != "" {
			hwProfile = chipModel
		} else {
			hwProfile = recipe.TargetHardware
		}
	}
	if engineName == "" {
		parts := strings.Fields(strings.TrimSpace(recipe.EngineSummary))
		if len(parts) > 0 {
			engineName = parts[0]
		}
		if len(parts) > 1 {
			engineVer = parts[1]
		}
	}
	engineType := normalizeEngineType(engineName)

	// Artifacts (logical image & weight maps)
	images := map[string]string{}
	weights := map[string]string{}
	primaryImgKey := engineType + "_a5"
	if engineType == "custom" {
		primaryImgKey = "default"
	}
	images[primaryImgKey] = sanitizeRecipeV2Vars(recipe.ImageURI)
	weights["default"] = sanitizeRecipeV2Vars(recipe.WeightURI)
	if recipe.PDArtifacts != nil {
		pImg := sanitizeRecipeV2Vars(recipe.PDArtifacts.PrefillImage)
		dImg := sanitizeRecipeV2Vars(recipe.PDArtifacts.DecodeImage)
		if pImg != "" {
			images[primaryImgKey] = pImg
		}
		if dImg != "" && dImg != pImg {
			images["decode"] = dImg
		}
		if proxyMode == "bundled" && strings.TrimSpace(recipe.PDArtifacts.ProxyImage) != "" {
			pxImg := sanitizeRecipeV2Vars(recipe.PDArtifacts.ProxyImage)
			if pxImg != images[primaryImgKey] {
				images["proxy"] = pxImg
			}
		}
		pW := sanitizeRecipeV2Vars(recipe.PDArtifacts.PrefillWeight)
		dW := sanitizeRecipeV2Vars(recipe.PDArtifacts.DecodeWeight)
		if pW != "" && dW != "" && pW != dW {
			weights["prefill_w"] = pW
			weights["decode_w"] = dW
		} else if pW != "" {
			weights["default"] = pW
		} else if dW != "" {
			weights["default"] = dW
		}
	}

	// Host HDK checks now live in scripts/00_preflight.sh (verification.preflight_script), not artifacts.host_hdk.
	var hostHDK *model.RecipeV2HostHDK

	// Topology
	interNodeNet := strings.TrimSpace(recipe.InterNodeNetwork)
	lowNet := strings.ToLower(interNodeNet)
	if totalNodes <= 1 || lowNet == "无" || lowNet == "none" || lowNet == "n/a" || lowNet == "-" {
		interNodeNet = ""
	}
	topo := model.RecipeV2Topology{
		Mode:              mode,
		InterNodeNetwork:  interNodeNet,
		MultiNodeLauncher: strings.TrimSpace(recipe.MultiNodeLauncher),
	}
	if mode != "colocated" {
		pInfo := &model.RecipeV2Proxy{Mode: proxyModeV2}
		if recipe.PDArtifacts != nil && (recipe.PDArtifacts.ProxyInterfaceDocURL != "" || len(recipe.PDArtifacts.ProxyInterfaceDocs) > 0) {
			if len(recipe.PDArtifacts.ProxyInterfaceDocs) > 0 {
				pInfo.InterfaceDoc = "docs/proxy/" + filepath.Base(recipe.PDArtifacts.ProxyInterfaceDocs[0].Filename)
			} else {
				pInfo.InterfaceDoc = recipe.PDArtifacts.ProxyInterfaceDocURL
			}
		}
		topo.Proxy = pInfo
		if kvProto == "none" && mode == "pd_memcache" {
			kvProto = "mooncake"
		}
		kvt := &model.RecipeV2KVTransfer{
			Protocol: kvProto,
			Backend:  strings.TrimSpace(recipe.KVTransferBackend),
			Links:    []model.RecipeV2KVLink{{From: "prefill", To: "decode"}},
		}
		if mode == "pd_memcache" || pc.KVPoolEnabled {
			tier := pc.KVPoolTier
			if tier == "" {
				tier = "DRAM"
			}
			kvt.KVPool = &model.RecipeV2KVPool{
				Enabled:    true,
				Tier:       tier,
				DRAMGB:     pc.KVPoolDRAMGB,
				NVMeDevice: "${DEDICATED_NVME_DEVICE}",
			}
		}
		topo.KVTransfer = kvt
	}

	// Global ENV
	rawDeployCfg := ""
	if recipe.DeployContext != nil {
		rawDeployCfg = recipe.DeployContext.DeployConfig
	}
	globalEnv := parseEnvMapFromDeployConfig(rawDeployCfg)

	// Roles
	roles := map[string]model.RecipeV2Role{}
	defaultMounts := []string{
		"/usr/local/Ascend/driver:/usr/local/Ascend/driver",
		"${WEIGHT_DIR}:/models:ro",
		"${BUNDLE_ROOT}:/opt/ascend-bundle:ro",
	}
	if mode != "colocated" {
		// Prefill role
		pWeightRef := "default"
		if _, ok := weights["prefill_w"]; ok {
			pWeightRef = "prefill_w"
		}
		pNodesPerRep := 1
		pNPUsPerNode := npusPerNode
		if pc.Prefill != nil && pc.Prefill.Nodes > 1 {
			pNodesPerRep = pc.Prefill.Nodes
		}
		if pc.Prefill != nil && pc.Prefill.NPUs > 0 && pc.Prefill.NPUs < pNPUsPerNode {
			pNPUsPerNode = pc.Prefill.NPUs
		}
		pInit := "dp_rpc"
		pMaster := ""
		pRankEnv := ""
		if pNodesPerRep > 1 {
			pMaster = "${PREFILL_HOST_IP}"
			pRankEnv = "NODE_RANK"
		}
		pPar, pSched, pFeat := buildRoleParallelAndFeatures(pc.Prefill, recipe.Quantization, recipe.KVCacheDtype, pc.EnablePrefixCache)
		pOverride := findRoleScript(recipe.Sections, "prefill")
		roles["prefill"] = model.RecipeV2Role{
			Kind:     "prefill",
			Replicas: 1,
			Placement: model.RecipeV2Placement{
				NodesPerReplica: pNodesPerRep,
				NPUsPerNode:     pNPUsPerNode,
				DistributedInit: pInit,
				MasterHost:      pMaster,
				RPCPort:         "${DP_RPC_PORT}",
				NodeRankEnv:     pRankEnv,
			},
			Container: model.RecipeV2Container{
				ImageRef:       primaryImgKey,
				WeightRef:      pWeightRef,
				ShmSize:        "${SHM_SIZE}",
				NetMode:        "host",
				Ulimits:        []string{"memlock=-1:-1"},
				VisibleDevices: "${VISIBLE_DEVICES}",
				Mounts:         defaultMounts,
			},
			Parallelism: pPar,
			Scheduler:   pSched,
			Features:    pFeat,
			Engine: model.RecipeV2Engine{
				Type:           engineType,
				Version:        engineVer,
				Entrypoint:     defaultEngineEntrypoint(engineType),
				ConfigFiles:    roleConfigFiles("prefill", recipe.Sections),
				ScriptOverride: pOverride,
			},
			Healthcheck: &model.RecipeV2Healthcheck{
				Port:        "${SERVICE_PORT}",
				Path:        "/health",
				TimeoutSec:  600,
				IntervalSec: 5,
			},
		}

		// Decode role
		dImgRef := primaryImgKey
		if _, ok := images["decode"]; ok {
			dImgRef = "decode"
		}
		dWeightRef := "default"
		if _, ok := weights["decode_w"]; ok {
			dWeightRef = "decode_w"
		}
		dNodesPerRep := 1
		dNPUsPerNode := npusPerNode
		if pc.Decode != nil && pc.Decode.Nodes > 1 {
			dNodesPerRep = pc.Decode.Nodes
		}
		if pc.Decode != nil && pc.Decode.NPUs > 0 && pc.Decode.NPUs < dNPUsPerNode {
			dNPUsPerNode = pc.Decode.NPUs
		}
		dMaster := ""
		dRankEnv := ""
		if dNodesPerRep > 1 {
			dMaster = "${DECODE_MASTER_IP}"
			dRankEnv = "NODE_RANK"
		}
		dPar, dSched, dFeat := buildRoleParallelAndFeatures(pc.Decode, recipe.Quantization, recipe.KVCacheDtype, false)
		dOverride := findRoleScript(recipe.Sections, "decode")
		roles["decode"] = model.RecipeV2Role{
			Kind:     "decode",
			Replicas: 1,
			Placement: model.RecipeV2Placement{
				NodesPerReplica: dNodesPerRep,
				NPUsPerNode:     dNPUsPerNode,
				DistributedInit: "dp_rpc",
				MasterHost:      dMaster,
				RPCPort:         "${DP_RPC_PORT}",
				NodeRankEnv:     dRankEnv,
			},
			Container: model.RecipeV2Container{
				ImageRef:       dImgRef,
				WeightRef:      dWeightRef,
				ShmSize:        "${SHM_SIZE}",
				NetMode:        "host",
				Ulimits:        []string{"memlock=-1:-1"},
				VisibleDevices: "${VISIBLE_DEVICES}",
				Mounts:         defaultMounts,
			},
			Parallelism: dPar,
			Scheduler:   dSched,
			Features:    dFeat,
			Engine: model.RecipeV2Engine{
				Type:           engineType,
				Version:        engineVer,
				Entrypoint:     defaultEngineEntrypoint(engineType),
				ConfigFiles:    roleConfigFiles("decode", recipe.Sections),
				ScriptOverride: dOverride,
			},
			Healthcheck: &model.RecipeV2Healthcheck{
				Port:        "${SERVICE_PORT}",
				Path:        "/health",
				TimeoutSec:  600,
				IntervalSec: 5,
			},
		}

		// Proxy role (when bundled)
		if proxyMode == "bundled" {
			pxImgRef := primaryImgKey
			if _, ok := images["proxy"]; ok {
				pxImgRef = "proxy"
			}
			roles["proxy"] = model.RecipeV2Role{
				Kind:     "proxy",
				Replicas: 1,
				Placement: model.RecipeV2Placement{
					NodesPerReplica: 1,
					NPUsPerNode:     0,
					DistributedInit: "none",
				},
				Container: model.RecipeV2Container{
					ImageRef: pxImgRef,
					NetMode:  "host",
					Mounts:   []string{"${BUNDLE_ROOT}:/opt/ascend-bundle:ro"},
				},
				Engine: model.RecipeV2Engine{
					Type:           "custom",
					Entrypoint:     "python3 proxy_router.py",
					Args:           []string{"--prefill-hosts", "${PREFILL_HOST_IP}", "--decode-hosts", "${DECODE_HOST_IP}", "--port", "${PROXY_PORT}"},
					ScriptOverride: findRoleScript(recipe.Sections, "proxy"),
				},
				Healthcheck: &model.RecipeV2Healthcheck{
					Port:        "${PROXY_PORT}",
					Path:        "/healthcheck",
					TimeoutSec:  120,
					IntervalSec: 5,
				},
			}
		}
	} else {
		// Colocated role
		cNodes := totalNodes
		if cNodes <= 0 {
			cNodes = 1
		}
		cInit := "none"
		cMaster := ""
		cRankEnv := ""
		cRPCPort := ""
		if cNodes > 1 {
			cInit = "hccl"
			cMaster = "${PREFILL_HOST_IP}"
			cRankEnv = "NODE_RANK"
			cRPCPort = "${DP_RPC_PORT}"
		}
		cPar, cSched, cFeat := buildRoleParallelAndFeatures(pc.Colocated, recipe.Quantization, recipe.KVCacheDtype, pc.EnablePrefixCache)
		roles["colocated"] = model.RecipeV2Role{
			Kind:     "colocated",
			Replicas: 1,
			Placement: model.RecipeV2Placement{
				NodesPerReplica: cNodes,
				NPUsPerNode:     npusPerNode,
				DistributedInit: cInit,
				MasterHost:      cMaster,
				RPCPort:         cRPCPort,
				NodeRankEnv:     cRankEnv,
			},
			Container: model.RecipeV2Container{
				ImageRef:       primaryImgKey,
				WeightRef:      "default",
				ShmSize:        "${SHM_SIZE}",
				NetMode:        "host",
				Ulimits:        []string{"memlock=-1:-1"},
				VisibleDevices: "${VISIBLE_DEVICES}",
				Mounts:         defaultMounts,
			},
			Parallelism: cPar,
			Scheduler:   cSched,
			Features:    cFeat,
			Engine: model.RecipeV2Engine{
				Type:           engineType,
				Version:        engineVer,
				Entrypoint:     defaultEngineEntrypoint(engineType),
				ConfigFiles:    roleConfigFiles("colocated", recipe.Sections),
				ScriptOverride: findRoleScript(recipe.Sections, "colocated"),
			},
			Healthcheck: &model.RecipeV2Healthcheck{
				Port:        "${SERVICE_PORT}",
				Path:        "/health",
				TimeoutSec:  600,
				IntervalSec: 5,
			},
		}
	}

	// Apply structured role_specs & container_configs from baseline.ProfileJSON if present
	if baseline != nil && len(baseline.ProfileJSON) > 0 {
		var profSpecs struct {
			Practice struct {
				PDSameContainer  *bool                          `json:"pd_same_container"`
				ContainerConfigs map[string]containerConfigSpec `json:"container_configs"`
				RoleSpecs        map[string]struct {
					StartMode            string  `json:"start_mode"`
					ShmSize              string  `json:"shm_size"`
					NetMode              string  `json:"net_mode"`
					MountsText           string  `json:"mounts_text"`
					MaxModelLen          int     `json:"max_model_len"`
					MaxNumSeqs           int     `json:"max_num_seqs"`
					GPUMemoryUtilization float64 `json:"gpu_memory_utilization"`
					EnablePrefixCache    bool    `json:"enable_prefix_cache"`
					EnableChunkedPrefill bool    `json:"enable_chunked_prefill"`
					EnableSpecDecode     bool    `json:"enable_spec_decode"`
					SpecTokens           int     `json:"spec_tokens"`
					EnableEPLB           bool    `json:"enable_eplb"`
					EngineArgsText       string  `json:"engine_args_text"`
					RoleEnvText          string  `json:"role_env_text"`
				} `json:"role_specs"`
			} `json:"practice"`
		}
		if json.Unmarshal(baseline.ProfileJSON, &profSpecs) == nil {
			for roleKey, rs := range profSpecs.Practice.RoleSpecs {
				r, ok := roles[roleKey]
				if !ok {
					continue
				}
				if strings.TrimSpace(rs.ShmSize) != "" {
					r.Container.ShmSize = sanitizeRecipeV2Vars(strings.TrimSpace(rs.ShmSize))
				}
				if strings.TrimSpace(rs.NetMode) != "" {
					r.Container.NetMode = strings.TrimSpace(rs.NetMode)
				}
				if strings.TrimSpace(rs.MountsText) != "" {
					var mounts []string
					for _, ln := range strings.Split(rs.MountsText, "\n") {
						if t := strings.TrimSpace(ln); t != "" {
							t = sanitizeRecipeV2Vars(t)
							if strings.HasSuffix(t, ":/models") {
								t += ":ro"
							}
							mounts = append(mounts, t)
						}
					}
					if len(mounts) > 0 {
						hasBundle := false
						for _, m := range mounts {
							if strings.Contains(m, "/opt/ascend-bundle") {
								hasBundle = true
								break
							}
						}
						if !hasBundle {
							mounts = append(mounts, "${BUNDLE_ROOT}:/opt/ascend-bundle:ro")
						}
						r.Container.Mounts = mounts
					}
				}
				if rs.StartMode == "structured" {
					r.Engine.ScriptOverride = ""
					if r.Scheduler == nil && (rs.MaxModelLen > 0 || rs.MaxNumSeqs > 0 || rs.GPUMemoryUtilization > 0) {
						r.Scheduler = &model.RecipeV2Scheduler{}
					}
					if r.Scheduler != nil {
						if rs.MaxModelLen > 0 {
							r.Scheduler.MaxModelLen = rs.MaxModelLen
						}
						if rs.MaxNumSeqs > 0 {
							r.Scheduler.MaxNumSeqs = rs.MaxNumSeqs
						}
						if rs.GPUMemoryUtilization > 0 {
							r.Scheduler.GPUMemoryUtilization = rs.GPUMemoryUtilization
						}
					}
					if r.Features == nil {
						r.Features = &model.RecipeV2Features{}
					}
					r.Features.EnablePrefixCache = rs.EnablePrefixCache
					r.Features.EnableEPLB = rs.EnableEPLB
					if rs.EnableChunkedPrefill {
						r.Features.ChunkedPrefill = &model.RecipeV2ChunkedPrefill{Enabled: true}
					}
					if rs.EnableSpecDecode {
						r.Features.SpeculativeDecode = &model.RecipeV2SpecDecode{Enabled: true, NumTokens: rs.SpecTokens}
					}
					var args []string
					for _, ln := range strings.Split(rs.EngineArgsText, "\n") {
						t := strings.TrimSpace(ln)
						if t == "" {
							continue
						}
						args = append(args, strings.Fields(t)...)
					}
					if len(args) > 0 {
						r.Engine.Args = args
					}
					if strings.TrimSpace(rs.RoleEnvText) != "" {
						r.Env = parseEnvMapFromDeployConfig(rs.RoleEnvText)
					}
				}
				roles[roleKey] = r
			}

			// Apply convention-over-configuration container_configs deltas or custom overrides
			if len(profSpecs.Practice.ContainerConfigs) > 0 {
				pdSame := profSpecs.Practice.PDSameContainer == nil || *profSpecs.Practice.PDSameContainer
				for roleKey, r := range roles {
					cfgKey := roleKey
					if cfgKey == "kv_pool" {
						cfgKey = "memcache"
					}
					cfg, ok := profSpecs.Practice.ContainerConfigs[cfgKey]
					if (!ok || (cfgKey == "decode" && pdSame)) && roleKey == "decode" && pdSame {
						if pCfg, pOk := profSpecs.Practice.ContainerConfigs["prefill"]; pOk {
							cfg = pCfg
							ok = true
						}
					}
					if !ok {
						continue
					}
					if cfg.CustomOverride && strings.TrimSpace(cfg.CustomScript) != "" {
						r.Container.DockerRunOverride = sanitizeRecipeV2Vars(strings.TrimSpace(cfg.CustomScript))
					} else {
						for _, it := range cfg.ExtraItems {
							k := strings.TrimSpace(it.Key)
							v := sanitizeRecipeV2Vars(strings.TrimSpace(it.Value))
							if k == "" {
								continue
							}
							switch k {
							case "-v", "--volume":
								if v != "" {
									r.Container.Mounts = append(r.Container.Mounts, v)
								}
							case "--device":
								if v != "" {
									r.Container.Devices = append(r.Container.Devices, v)
								}
							case "--shm-size":
								if v != "" {
									r.Container.ShmSize = v
								}
							case "--net", "--network":
								if v != "" {
									r.Container.NetMode = v
								}
							case "--ulimit":
								if v != "" {
									r.Container.Ulimits = append(r.Container.Ulimits, v)
								}
							default:
								if v != "" {
									r.Container.ExtraArgs = append(r.Container.ExtraArgs, k+" "+v)
								} else {
									r.Container.ExtraArgs = append(r.Container.ExtraArgs, k)
								}
							}
						}
					}
					roles[roleKey] = r
				}
			}
		}
	}

	// Ensure roles.*.engine.args reflect active CLI flags from role scripts when not already populated
	for roleKey, r := range roles {
		if len(r.Engine.Args) > 0 || r.Engine.Type == "custom" {
			continue
		}
		if args := extractEngineArgsFromSections(roleKey, recipe.Sections); len(args) > 0 {
			r.Engine.Args = args
			roles[roleKey] = r
		}
	}

	// Simulation provenance
	var simV2 *model.RecipeV2Simulation
	if sim := recipe.Simulation; sim != nil {
		simV2 = &model.RecipeV2Simulation{
			Engine:                  sim.Engine,
			Mode:                    sim.Mode,
			BackendMode:             sim.BackendMode,
			RemoteJobID:             sim.RemoteJobID,
			ModelID:                 sim.ModelID,
			Device:                  sim.Device,
			PDRatio:                 sim.PDRatio,
			BalancedQPS:             sim.BalancedQPS,
			RecommendedTotalDevices: sim.RecommendedTotalDevices,
		}
		if sim.BalancedQPS > 0 {
			sla.BalancedQPS = sim.BalancedQPS
		}
	}

	// Verification
	ver := model.RecipeV2Verification{
		PreflightScript: "scripts/00_preflight.sh",
		ReportPath:      "verify_report.json",
	}
	for _, sec := range recipe.Sections {
		rel := bundleSectionRelPath(sec)
		low := strings.ToLower(rel)
		if ver.SmokeScript == "" && strings.Contains(low, "smoke") {
			ver.SmokeScript = rel
		} else if strings.Contains(low, "verify_target_sla") || strings.Contains(low, "sla_benchmark") {
			ver.PerfScripts = append(ver.PerfScripts, rel)
		} else if strings.Contains(low, "accuracy") {
			ver.AccuracyScripts = append(ver.AccuracyScripts, rel)
		}
	}
	for _, att := range recipe.VerifyAttachments {
		safe := filepath.Base(strings.TrimSpace(att.Filename))
		if safe == "" || safe == "." {
			continue
		}
		cat := strings.ToLower(att.Category)
		if strings.Contains(cat, "精度") || strings.Contains(cat, "accuracy") {
			ver.AccuracyScripts = append(ver.AccuracyScripts, "tests/"+safe)
		} else {
			ver.PerfScripts = append(ver.PerfScripts, "tests/"+safe)
		}
	}
	if gates.MaxTTFTMS > 0 || gates.MaxTPOTMS > 0 || gates.MaxRTF > 0 || gates.MinQPS > 0 {
		ver.Gates = gates
	}

	reuseScope := recipe.ReuseScope
	if reuseScope == "" {
		reuseScope = "general"
	}

	return &model.RecipeV2{
		APIVersion: "ascendrecipe.io/v2",
		Metadata: model.RecipeV2Metadata{
			RecipeID:           recipe.RecipeID,
			GeneratedAt:        recipe.GeneratedAt,
			SourceBaselineCode: recipe.SourceBaselineCode,
			Maturity:           maturity,
			BusinessType:       bt,
			ReuseScope:         reuseScope,
			CustomerName:       recipe.CustomerName,
			FromSimulation:     recipe.FromSimulation,
		},
		Target: model.RecipeV2Target{
			Model: model.RecipeV2Model{
				Name:       recipe.ModelName,
				Variant:    recipe.ModelVariant,
				ServedName: servedName,
			},
			Hardware: model.RecipeV2Hardware{
				Profile:     hwProfile,
				ChipModel:   chipModel,
				TotalNodes:  totalNodes,
				NPUsPerNode: npusPerNode,
				TotalNPUs:   totalNPUs,
			},
			Workload:    wl,
			SLAExpected: sla,
		},
		Artifacts: model.RecipeV2Artifacts{
			HostHDK:            hostHDK,
			WeightDistribution: strings.TrimSpace(recipe.WeightDistribution),
			Images:             images,
			Weights:            weights,
		},
		Topology:     topo,
		Env:          globalEnv,
		Roles:        roles,
		Simulation:   simV2,
		Verification: ver,
	}
}

// splitShellTokens splits a single joined command line into shell tokens while preserving quotes.
func splitShellTokens(cmd string) []string {
	var tokens []string
	var cur strings.Builder
	inSingle := false
	inDouble := false
	escaped := false
	hasToken := false
	flush := func() {
		if hasToken || cur.Len() > 0 {
			tokens = append(tokens, cur.String())
			cur.Reset()
			hasToken = false
		}
	}
	for i := 0; i < len(cmd); i++ {
		c := cmd[i]
		if escaped {
			cur.WriteByte(c)
			escaped = false
			hasToken = true
			continue
		}
		if c == '\\' && !inSingle {
			escaped = true
			continue
		}
		if c == '\'' && !inDouble {
			inSingle = !inSingle
			hasToken = true
			continue
		}
		if c == '"' && !inSingle {
			inDouble = !inDouble
			hasToken = true
			continue
		}
		if !inSingle && !inDouble && (c == ' ' || c == '\t' || c == '\r' || c == '\n') {
			flush()
			continue
		}
		cur.WriteByte(c)
		hasToken = true
	}
	flush()
	return tokens
}

// extractEngineArgsFromSections parses active CLI flags from a role's startup script,
// stripping the launch command itself and boilerplate convention flags.
func extractEngineArgsFromSections(role string, sections []model.RecipeSection) []string {
	var content string
	for _, sec := range sections {
		if recipeSectionRole(&sec) == role && strings.HasSuffix(strings.ToLower(sec.Filename), ".sh") {
			content = sec.Content
			break
		}
	}
	if strings.TrimSpace(content) == "" {
		return nil
	}
	// Join backslash-continued lines
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	var joined []string
	var buf strings.Builder
	for _, ln := range lines {
		trim := strings.TrimSpace(ln)
		if trim == "" || strings.HasPrefix(trim, "#") {
			continue
		}
		if strings.HasSuffix(trim, "\\") {
			buf.WriteString(strings.TrimSpace(strings.TrimSuffix(trim, "\\")))
			buf.WriteByte(' ')
			continue
		}
		buf.WriteString(trim)
		joined = append(joined, strings.TrimSpace(buf.String()))
		buf.Reset()
	}
	if buf.Len() > 0 {
		joined = append(joined, strings.TrimSpace(buf.String()))
	}

	var cmdLine string
	for _, ln := range joined {
		low := strings.ToLower(ln)
		if strings.Contains(low, "vllm serve") || strings.Contains(low, "sglang.launch_server") || strings.Contains(low, "mindieservice_daemon") {
			cmdLine = ln
			break
		}
	}
	if cmdLine == "" {
		return nil
	}
	toks := splitShellTokens(cmdLine)
	if len(toks) == 0 {
		return nil
	}
	// Find index where flags begin (skip launch command and optional positional model path)
	start := 0
	for i := 0; i < len(toks); i++ {
		if toks[i] == "vllm" && i+1 < len(toks) && toks[i+1] == "serve" {
			start = i + 2
			if start < len(toks) && !strings.HasPrefix(toks[start], "-") {
				start++ // skip positional model path
			}
			break
		}
		if strings.Contains(toks[i], "sglang.launch_server") {
			start = i + 1
			break
		}
		if strings.Contains(toks[i], "mindieservice_daemon") {
			start = i + 1
			break
		}
	}
	if start >= len(toks) {
		return nil
	}
	skipWithVal := map[string]bool{
		"--model-path":        true,
		"--served-model-name": true,
		"--host":              true,
		"--port":              true,
	}
	var out []string
	for i := start; i < len(toks); i++ {
		t := toks[i]
		if t == "|" || t == "2>&1" || t == ">" || t == ">>" || t == "&" || strings.HasPrefix(t, ">") {
			break
		}
		if skipWithVal[t] {
			if i+1 < len(toks) && !strings.HasPrefix(toks[i+1], "-") {
				i++
			}
			continue
		}
		if eqIdx := strings.IndexByte(t, '='); eqIdx > 0 && skipWithVal[t[:eqIdx]] {
			continue
		}
		out = append(out, sanitizeRecipeV2Vars(t))
	}
	return out
}

func reorderRoleMappingNode(node *yaml.Node) {
	if node == nil || node.Kind != yaml.MappingNode {
		return
	}
	order := map[string]int{
		"prefill":   0,
		"decode":    1,
		"proxy":     2,
		"kv_pool":   3,
		"colocated": 4,
	}
	type pair struct {
		key *yaml.Node
		val *yaml.Node
		pri int
		idx int
	}
	pairs := make([]pair, 0, len(node.Content)/2)
	for i := 0; i+1 < len(node.Content); i += 2 {
		k := node.Content[i]
		v := node.Content[i+1]
		pri, ok := order[k.Value]
		if !ok {
			pri = 100
		}
		pairs = append(pairs, pair{key: k, val: v, pri: pri, idx: i})
	}
	for i := 0; i < len(pairs); i++ {
		for j := i + 1; j < len(pairs); j++ {
			if pairs[j].pri < pairs[i].pri || (pairs[j].pri == pairs[i].pri && pairs[j].key.Value < pairs[i].key.Value) {
				pairs[i], pairs[j] = pairs[j], pairs[i]
			}
		}
	}
	node.Content = node.Content[:0]
	for _, p := range pairs {
		node.Content = append(node.Content, p.key, p.val)
	}
}

// MarshalRecipeV2YAML serializes a RecipeV2 struct into deterministic YAML v2 output
// with 2-space indentation and semantic role ordering (prefill -> decode -> proxy -> kv_pool -> colocated).
func MarshalRecipeV2YAML(r *model.RecipeV2) string {
	if r == nil {
		return ""
	}
	var doc yaml.Node
	if err := doc.Encode(r); err != nil {
		return fmt.Sprintf("# yaml marshal error: %v\n", err)
	}
	if doc.Kind == yaml.MappingNode {
		for i := 0; i+1 < len(doc.Content); i += 2 {
			if doc.Content[i].Value == "roles" {
				reorderRoleMappingNode(doc.Content[i+1])
				break
			}
		}
	}
	var buf bytes.Buffer
	enc := yaml.NewEncoder(&buf)
	enc.SetIndent(2)
	if err := enc.Encode(&doc); err != nil {
		return fmt.Sprintf("# yaml encode error: %v\n", err)
	}
	_ = enc.Close()
	header := "# AscendRecipe Declarative Deployment Recipe (ascendrecipe.io/v2)\n" +
		"# Host-independent single source of truth; customize runtime IPs/NIC/ports/paths in config/cluster.env only.\n"
	return header + buf.String()
}
