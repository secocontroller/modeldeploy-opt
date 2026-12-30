package engine

import (
	"fmt"
	"regexp"
	"strings"

	"modbaselib/internal/model"
)

var (
	reTPFlag          = regexp.MustCompile(`--tensor-parallel-size\s+\d+`)
	reTPShortFlag     = regexp.MustCompile(`--tp-size\s+\d+`)
	rePPFlag          = regexp.MustCompile(`--pipeline-parallel-size\s+\d+`)
	rePPShortFlag     = regexp.MustCompile(`--pp-size\s+\d+`)
	reDPFlag          = regexp.MustCompile(`--data-parallel-size\s+\d+`)
	reDPShortFlag     = regexp.MustCompile(`--dp-size\s+\d+`)
	reDPLocalFlag     = regexp.MustCompile(`--dp-size-local\s+\d+`)
	reMaxSeqsFlag     = regexp.MustCompile(`--max-num-seqs\s+\d+`)
	reMaxBatchedFlag  = regexp.MustCompile(`--max-num-batched-tokens\s+\d+`)
	reVllmServeAnchor = regexp.MustCompile(`(?m)^(.*vllm serve .*)$`)
)

// ApplySimulationToRecipe overlays throughput-optimizer results onto a baseline-derived recipe.
func ApplySimulationToRecipe(recipe *model.DeploymentRecipe, req model.RecommendRequest, baseline model.ScenarioBaseline, sim *model.SimulationOptimizeResult) {
	if recipe == nil || sim == nil {
		return
	}
	recipe.FromSimulation = true
	recipe.Simulation = sim
	recipe.SimNote = sim.SummaryNote
	recipe.SimDiffs = sim.ConfigDiffs
	if sim.TTFTMS > 0 {
		recipe.ExpectedTTFTMS = sim.TTFTMS
	}
	if sim.TPOTMS > 0 {
		recipe.ExpectedTPOTMS = sim.TPOTMS
	}
	if sim.ThroughputTPS > 0 {
		recipe.ExpectedThroughput = sim.ThroughputTPS
	}

	targetTTFT := req.TargetTTFTMS
	if targetTTFT <= 0 {
		targetTTFT = baseline.TargetTTFTMS
	}
	targetTPOT := req.TargetTPOTMS
	if targetTPOT <= 0 {
		targetTPOT = baseline.TargetTPOTMS
	}
	if (sim.Mode != "disagg_decode" && targetTTFT > 0 && sim.TTFTMS > targetTTFT) ||
		(sim.Mode != "disagg_prefill" && targetTPOT > 0 && sim.TPOTMS > targetTPOT) {
		recipe.SLAFeasibility = "AT_RISK"
	} else if sim.Status == "OK" {
		recipe.SLAFeasibility = "LIKELY_PASS"
	}

	switch sim.Mode {
	case "pd_ratio":
		recipe.TopologySummary = fmt.Sprintf("%dP%dD (P: %s, %d卡/实例 + D: %s, %d卡/实例) · P并发=%d · D并发=%d",
			maxInt(sim.PInstances, 1), maxInt(sim.DInstances, 1),
			sim.PrefillParallel, maxInt(sim.PrefillDevices, 1),
			sim.DecodeParallel, maxInt(sim.DecodeDevices, 1),
			sim.PrefillConcurrency, sim.DecodeConcurrency)
	case "disagg_prefill":
		recipe.TopologySummary = fmt.Sprintf("Prefill 单阶段 (%s) · concurrency=%d · batch_size=%d",
			sim.Parallel, sim.Concurrency, sim.BatchSize)
	case "disagg_decode":
		recipe.TopologySummary = fmt.Sprintf("Decode 单阶段 (%s) · concurrency=%d · batch_size=%d",
			sim.Parallel, sim.Concurrency, sim.BatchSize)
	default:
		if sim.Parallel != "" {
			recipe.TopologySummary = fmt.Sprintf("PD混合 (%s) · concurrency=%d · batch_size=%d",
				sim.Parallel, sim.Concurrency, sim.BatchSize)
		}
	}

	recipe.AdaptedParams = append(recipe.AdaptedParams, model.RecipeParamDiff{
		Param:       "MSMODELING_THROUGHPUT_OPTIMIZER",
		BaselineVal: baseline.TopologySummary,
		AdaptedVal:  recipe.TopologySummary,
		Reason:      "以场景基线部署形态为起点，调用 msModeling throughput-optimizer 搜索并行、batch、并发或 PD 配比",
	})
	if sim.KVOffloadEnabled {
		recipe.AdaptedParams = append(recipe.AdaptedParams, model.RecipeParamDiff{
			Param:       "KV_CACHE_OFFLOAD",
			BaselineVal: baseline.DeployMode,
			AdaptedVal:  "Enabled",
			Reason:      "已根据寻优选项纳入 KV Cache Offload 参数",
		})
	}
	if sim.TargetQPS > 0 && sim.RecommendedTotalDevices > 0 {
		recipe.AdaptedParams = append(recipe.AdaptedParams, model.RecipeParamDiff{
			Param:       "CAPACITY_PLANNING_CARDS",
			BaselineVal: fmt.Sprintf("%d cards", maxInt(req.TotalNPUs, baseline.TotalNPUs)),
			AdaptedVal:  fmt.Sprintf("%d cards (target %.2f req/s)", sim.RecommendedTotalDevices, sim.TargetQPS),
			Reason:      "基于单实例仿真 QPS 自动外推满足目标 QPS 所需的最小集群卡数",
		})
	}

	recipe.RiskWarnings = append(recipe.RiskWarnings,
		"仿真寻优给出的 TTFT/TPOT 是 throughput-optimizer 的解析平均值，不是现场压测的 P50/P90，发布前必须按目标 SLA 做实机验收。")
	if sim.ModelMappingNote != "" {
		recipe.RiskWarnings = append(recipe.RiskWarnings, sim.ModelMappingNote)
	}
	if sim.DeviceMappingNote != "" {
		recipe.RiskWarnings = append(recipe.RiskWarnings, sim.DeviceMappingNote)
	}

	prefixCacheEnabled := req.PrefixCacheHitRatio > 0 || (!req.PrefixCacheHitRatioSet && baseline.PrefixCacheHitRatio > 0)
	if recipe.RecipeV2 != nil {
		v2 := recipe.RecipeV2
		v2.Metadata.FromSimulation = true
		if sim.TTFTMS > 0 {
			v2.Target.SLAExpected.TTFTMS = sim.TTFTMS
		}
		if sim.TPOTMS > 0 {
			v2.Target.SLAExpected.TPOTMS = sim.TPOTMS
		}
		if sim.ThroughputTPS > 0 {
			v2.Target.SLAExpected.ThroughputTPS = sim.ThroughputTPS
		}
		if sim.BalancedQPS > 0 {
			v2.Target.SLAExpected.BalancedQPS = sim.BalancedQPS
		}
		v2.Simulation = &model.RecipeV2Simulation{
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
		if r, ok := v2.Roles["prefill"]; ok && sim.Mode != "disagg_decode" {
			if sim.PInstances > 0 {
				r.Replicas = sim.PInstances
			}
			if r.Parallelism == nil {
				r.Parallelism = &model.RecipeV2Parallelism{}
			}
			if sim.PrefillTP > 0 {
				r.Parallelism.TP = sim.PrefillTP
			}
			if sim.PrefillPP > 0 {
				r.Parallelism.PP = sim.PrefillPP
			}
			if sim.PrefillDP > 0 {
				r.Parallelism.DP = sim.PrefillDP
			}
			if sim.PrefillConcurrency > 0 {
				if r.Scheduler == nil {
					r.Scheduler = &model.RecipeV2Scheduler{}
				}
				r.Scheduler.MaxNumSeqs = sim.PrefillConcurrency
			}
			if req.MaxBatchedTokens > 0 {
				if r.Scheduler == nil {
					r.Scheduler = &model.RecipeV2Scheduler{}
				}
				r.Scheduler.MaxNumBatchedTokens = req.MaxBatchedTokens
			}
			if prefixCacheEnabled && r.Features != nil {
				r.Features.EnablePrefixCache = true
			}
			v2.Roles["prefill"] = r
		}
		if r, ok := v2.Roles["decode"]; ok && sim.Mode != "disagg_prefill" {
			if sim.DInstances > 0 {
				r.Replicas = sim.DInstances
			}
			if r.Parallelism == nil {
				r.Parallelism = &model.RecipeV2Parallelism{}
			}
			if sim.DecodeTP > 0 {
				r.Parallelism.TP = sim.DecodeTP
			}
			if sim.DecodePP > 0 {
				r.Parallelism.PP = sim.DecodePP
			}
			if sim.DecodeDP > 0 {
				r.Parallelism.DP = sim.DecodeDP
			}
			if sim.DecodeConcurrency > 0 {
				if r.Scheduler == nil {
					r.Scheduler = &model.RecipeV2Scheduler{}
				}
				r.Scheduler.MaxNumSeqs = sim.DecodeConcurrency
			}
			if req.MaxBatchedTokens > 0 {
				if r.Scheduler == nil {
					r.Scheduler = &model.RecipeV2Scheduler{}
				}
				r.Scheduler.MaxNumBatchedTokens = req.MaxBatchedTokens
			}
			v2.Roles["decode"] = r
		}
		if r, ok := v2.Roles["colocated"]; ok && sim.Mode != "pd_ratio" {
			if r.Parallelism == nil {
				r.Parallelism = &model.RecipeV2Parallelism{}
			}
			if sim.TP > 0 {
				r.Parallelism.TP = sim.TP
			}
			if sim.PP > 0 {
				r.Parallelism.PP = sim.PP
			}
			if sim.DP > 0 {
				r.Parallelism.DP = sim.DP
			}
			if sim.Concurrency > 0 {
				if r.Scheduler == nil {
					r.Scheduler = &model.RecipeV2Scheduler{}
				}
				r.Scheduler.MaxNumSeqs = sim.Concurrency
			}
			if req.MaxBatchedTokens > 0 {
				if r.Scheduler == nil {
					r.Scheduler = &model.RecipeV2Scheduler{}
				}
				r.Scheduler.MaxNumBatchedTokens = req.MaxBatchedTokens
			}
			if prefixCacheEnabled && r.Features != nil {
				r.Features.EnablePrefixCache = true
			}
			v2.Roles["colocated"] = r
		}
	}
	for i := range recipe.Sections {
		sec := &recipe.Sections[i]
		role := recipeSectionRole(sec)
		switch role {
		case "prefill":
			if sim.Mode == "disagg_decode" {
				continue
			}
			sec.Content = applyRoleParallelFlags(sec.Content, sim.PrefillTP, sim.PrefillPP, sim.PrefillDP, sim.PrefillConcurrency, req.MaxBatchedTokens, prefixCacheEnabled)
		case "decode":
			if sim.Mode == "disagg_prefill" {
				continue
			}
			sec.Content = applyRoleParallelFlags(sec.Content, sim.DecodeTP, sim.DecodePP, sim.DecodeDP, sim.DecodeConcurrency, req.MaxBatchedTokens, false)
		case "colocated":
			sec.Content = applyRoleParallelFlags(sec.Content, sim.TP, sim.PP, sim.DP, sim.Concurrency, req.MaxBatchedTokens, prefixCacheEnabled)
		}
	}
	if recipe.RecipeV2 != nil {
		recipe.RecipeYAML = MarshalRecipeV2YAML(recipe.RecipeV2)
	}
}

func recipeSectionRole(sec *model.RecipeSection) string {
	blob := strings.ToLower(sec.Key + " " + sec.Filename + " " + sec.Title)
	switch {
	case strings.Contains(blob, "prefill") || strings.Contains(blob, "start_prefill"):
		return "prefill"
	case strings.Contains(blob, "decode") || strings.Contains(blob, "start_decode"):
		return "decode"
	case strings.Contains(blob, "colocated") || strings.Contains(blob, "start_service") || strings.Contains(blob, "startup_colocated"):
		return "colocated"
	default:
		return ""
	}
}

func applyRoleParallelFlags(content string, tp, pp, dp, maxSeqs, maxBatched int, enablePrefixCache bool) string {
	if strings.TrimSpace(content) == "" {
		return content
	}
	out := content
	isLauncher := !reVllmServeAnchor.MatchString(out) && (reTPShortFlag.MatchString(out) || reDPShortFlag.MatchString(out))
	if tp > 0 {
		if reTPFlag.MatchString(out) {
			out = reTPFlag.ReplaceAllString(out, fmt.Sprintf("--tensor-parallel-size %d", tp))
		} else if reTPShortFlag.MatchString(out) {
			out = reTPShortFlag.ReplaceAllString(out, fmt.Sprintf("--tp-size %d", tp))
		} else if !isLauncher {
			out = injectServeFlag(out, fmt.Sprintf("--tensor-parallel-size %d", tp))
		}
	}
	if pp > 1 {
		if rePPFlag.MatchString(out) {
			out = rePPFlag.ReplaceAllString(out, fmt.Sprintf("--pipeline-parallel-size %d", pp))
		} else if rePPShortFlag.MatchString(out) {
			out = rePPShortFlag.ReplaceAllString(out, fmt.Sprintf("--pp-size %d", pp))
		} else if !isLauncher {
			out = injectServeFlag(out, fmt.Sprintf("--pipeline-parallel-size %d", pp))
		}
	} else if pp == 1 {
		if rePPFlag.MatchString(out) {
			out = rePPFlag.ReplaceAllString(out, "--pipeline-parallel-size 1")
		}
		if rePPShortFlag.MatchString(out) {
			out = rePPShortFlag.ReplaceAllString(out, "--pp-size 1")
		}
	}
	if dp > 0 {
		if reDPFlag.MatchString(out) {
			out = reDPFlag.ReplaceAllString(out, fmt.Sprintf("--data-parallel-size %d", dp))
		} else if reDPShortFlag.MatchString(out) {
			out = reDPShortFlag.ReplaceAllString(out, fmt.Sprintf("--dp-size %d", dp))
		} else if !isLauncher {
			out = injectServeFlag(out, fmt.Sprintf("--data-parallel-size %d", dp))
		}
		if reDPLocalFlag.MatchString(out) {
			out = reDPLocalFlag.ReplaceAllString(out, fmt.Sprintf("--dp-size-local %d", dp))
		}
	}
	if maxSeqs > 0 {
		if reMaxSeqsFlag.MatchString(out) {
			out = reMaxSeqsFlag.ReplaceAllString(out, fmt.Sprintf("--max-num-seqs %d", maxSeqs))
		} else if !isLauncher {
			out = injectServeFlag(out, fmt.Sprintf("--max-num-seqs %d", maxSeqs))
		}
	}
	if maxBatched > 0 {
		if reMaxBatchedFlag.MatchString(out) {
			out = reMaxBatchedFlag.ReplaceAllString(out, fmt.Sprintf("--max-num-batched-tokens %d", maxBatched))
		} else if !isLauncher {
			out = injectServeFlag(out, fmt.Sprintf("--max-num-batched-tokens %d", maxBatched))
		}
	}
	if enablePrefixCache && !strings.Contains(out, "--enable-prefix-caching") && !isLauncher {
		out = injectServeFlag(out, "--enable-prefix-caching")
	}
	if isLauncher {
		var parts []string
		if tp > 0 {
			parts = append(parts, fmt.Sprintf("tp=%d", tp))
		}
		if pp > 0 {
			parts = append(parts, fmt.Sprintf("pp=%d", pp))
		}
		if dp > 0 {
			parts = append(parts, fmt.Sprintf("dp=%d", dp))
		}
		if maxSeqs > 0 {
			parts = append(parts, fmt.Sprintf("max_num_seqs=%d", maxSeqs))
		}
		if maxBatched > 0 {
			parts = append(parts, fmt.Sprintf("max_num_batched_tokens=%d", maxBatched))
		}
		if enablePrefixCache {
			parts = append(parts, "prefix_caching=on")
		}
		if len(parts) > 0 && !strings.Contains(out, "[AscendRecipe msModeling]") {
			comment := fmt.Sprintf("# [AscendRecipe msModeling] %s\n", strings.Join(parts, " "))
			if strings.HasPrefix(out, "#!") {
				if nl := strings.IndexByte(out, '\n'); nl >= 0 {
					out = out[:nl+1] + comment + out[nl+1:]
				} else {
					out = out + "\n" + comment
				}
			} else {
				out = comment + out
			}
		}
	}
	return out
}

func injectServeFlag(content, flag string) string {
	if strings.Contains(content, flag) {
		return content
	}
	if reVllmServeAnchor.MatchString(content) {
		return reVllmServeAnchor.ReplaceAllString(content, "$1 \\\n  "+flag)
	}
	return content
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
