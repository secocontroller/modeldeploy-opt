package engine

import (
	"fmt"
	"regexp"
	"strings"

	"modbaselib/internal/model"
)

var (
	reTPFlag          = regexp.MustCompile(`--tensor-parallel-size\s+\d+`)
	reDPFlag          = regexp.MustCompile(`--data-parallel-size\s+\d+`)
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
	if (targetTTFT > 0 && sim.TTFTMS > targetTTFT) || (targetTPOT > 0 && sim.TPOTMS > targetTPOT) {
		recipe.SLAFeasibility = "AT_RISK"
	} else if sim.Status == "OK" {
		recipe.SLAFeasibility = "LIKELY_PASS"
	}

	if sim.Mode == "pd_ratio" {
		recipe.TopologySummary = fmt.Sprintf("%dP%dD (P: %s, %d卡/实例 + D: %s, %d卡/实例) · P并发=%d · D并发=%d",
			maxInt(sim.PInstances, 1), maxInt(sim.DInstances, 1),
			sim.PrefillParallel, maxInt(sim.PrefillDevices, 1),
			sim.DecodeParallel, maxInt(sim.DecodeDevices, 1),
			sim.PrefillConcurrency, sim.DecodeConcurrency)
	} else if sim.Parallel != "" {
		recipe.TopologySummary = fmt.Sprintf("PD混合 (%s) · concurrency=%d · batch_size=%d", sim.Parallel, sim.Concurrency, sim.BatchSize)
	}

	recipe.AdaptedParams = append(recipe.AdaptedParams, model.RecipeParamDiff{
		Param:       "MSMODELING_THROUGHPUT_OPTIMIZER",
		BaselineVal: baseline.TopologySummary,
		AdaptedVal:  recipe.TopologySummary,
		Reason:      "以场景基线部署形态为起点，调用 msModeling throughput-optimizer 继续搜索并行、batch、并发或 PD 配比",
	})
	recipe.RiskWarnings = append(recipe.RiskWarnings,
		"仿真寻优给出的 TTFT/TPOT 是 throughput-optimizer 的解析平均值，不是现场压测的 P50/P90，发布前必须按目标 SLA 做实机验收。")
	if sim.ModelMappingNote != "" {
		recipe.RiskWarnings = append(recipe.RiskWarnings, sim.ModelMappingNote)
	}
	if sim.DeviceMappingNote != "" {
		recipe.RiskWarnings = append(recipe.RiskWarnings, sim.DeviceMappingNote)
	}

	for i := range recipe.Sections {
		sec := &recipe.Sections[i]
		role := recipeSectionRole(sec)
		switch role {
		case "prefill":
			sec.Content = applyRoleParallelFlags(sec.Content, sim.PrefillTP, sim.PrefillDP, sim.PrefillConcurrency, 0)
		case "decode":
			sec.Content = applyRoleParallelFlags(sec.Content, sim.DecodeTP, sim.DecodeDP, sim.DecodeConcurrency, 0)
		case "colocated":
			sec.Content = applyRoleParallelFlags(sec.Content, sim.TP, sim.DP, sim.Concurrency, 0)
		}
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

func applyRoleParallelFlags(content string, tp, dp, maxSeqs, maxBatched int) string {
	if strings.TrimSpace(content) == "" {
		return content
	}
	out := content
	if tp > 0 {
		if reTPFlag.MatchString(out) {
			out = reTPFlag.ReplaceAllString(out, fmt.Sprintf("--tensor-parallel-size %d", tp))
		} else {
			out = injectServeFlag(out, fmt.Sprintf("--tensor-parallel-size %d", tp))
		}
	}
	if dp > 0 {
		if reDPFlag.MatchString(out) {
			out = reDPFlag.ReplaceAllString(out, fmt.Sprintf("--data-parallel-size %d", dp))
		} else {
			out = injectServeFlag(out, fmt.Sprintf("--data-parallel-size %d", dp))
		}
	}
	if maxSeqs > 0 {
		if reMaxSeqsFlag.MatchString(out) {
			out = reMaxSeqsFlag.ReplaceAllString(out, fmt.Sprintf("--max-num-seqs %d", maxSeqs))
		} else {
			out = injectServeFlag(out, fmt.Sprintf("--max-num-seqs %d", maxSeqs))
		}
	}
	if maxBatched > 0 {
		if reMaxBatchedFlag.MatchString(out) {
			out = reMaxBatchedFlag.ReplaceAllString(out, fmt.Sprintf("--max-num-batched-tokens %d", maxBatched))
		} else {
			out = injectServeFlag(out, fmt.Sprintf("--max-num-batched-tokens %d", maxBatched))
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
