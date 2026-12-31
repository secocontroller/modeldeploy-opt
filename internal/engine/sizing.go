package engine

import (
	"context"
	"fmt"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"modbaselib/internal/model"
)

const sizingSLOEpsilonMS = 0.0051

var defaultSizingCounts = []int{4, 8, 16, 32}

func boolValOrDefault(p *bool, def bool) bool {
	if p == nil {
		return def
	}
	return *p
}

func normalizeSizingRequest(req *model.HardwareSizingRequest) {
	if req.MaxConcurrency <= 0 {
		req.MaxConcurrency = 4
	}
	if req.MaxConcurrency > 6 {
		req.MaxConcurrency = 6
	}
	if req.PrefixCacheHitRatio < 0 {
		req.PrefixCacheHitRatio = 0
	}
	if req.PrefixCacheHitRatio > 0.99 {
		req.PrefixCacheHitRatio = 0.99
	}
	if strings.TrimSpace(req.SortPreference) == "" {
		req.SortPreference = "min_cards"
	}
}

// estimateSizingMinVRAM estimates minimum total HBM (GB) needed for a model + workload.
func estimateSizingMinVRAM(spec *model.ModelSpec, req model.HardwareSizingRequest) float64 {
	quant := strings.TrimSpace(req.QuantizeLinear)
	if quant == "" || strings.EqualFold(quant, "DISABLED") {
		quant = "MXFP4"
	}
	if spec == nil {
		return 0
	}
	for _, v := range spec.Variants {
		if v.MinVRAMGB > 0 && strings.Contains(strings.ToUpper(v.QuantFormat), strings.ToUpper(quant)) {
			return v.MinVRAMGB
		}
	}
	if spec.TotalParamsB > 0 {
		weightGB := spec.TotalParamsB * quantBytesPerParam(quant)
		kvBytes := float64(spec.KVBytesPerToken)
		if kvBytes <= 0 {
			kvBytes = 64 * 1024
		}
		conc := 16.0
		kvScale := 1.0
		att := strings.ToUpper(strings.TrimSpace(req.QuantizeAttention))
		if strings.Contains(att, "FP8") || strings.Contains(att, "INT8") {
			kvScale = 0.55
		}
		kvGB := kvBytes * float64(req.InputLen+req.OutputLen) * conc * kvScale / 1e9
		return (weightGB + kvGB) * 1.15
	}
	return 0
}

func buildSyntheticSizingInput(req model.HardwareSizingRequest, spec *model.ModelSpec, card model.AICardProfile, stage string, numDevices int) (model.RecommendRequest, model.ScenarioBaseline) {
	nodes := 1
	perNode := numDevices
	if numDevices >= 8 && numDevices%8 == 0 {
		nodes = numDevices / 8
		perNode = 8
	}
	quant := strings.TrimSpace(req.QuantizeLinear)
	if strings.EqualFold(quant, "DISABLED") {
		quant = ""
	}
	if quant == "" {
		if cardSupportsPrecision(&card, "MXFP4") {
			quant = "MXFP4"
		} else if cardSupportsPrecision(&card, "FP8") {
			quant = "FP8"
		} else {
			quant = "BF16"
		}
	}
	kvDtype := strings.TrimSpace(req.QuantizeAttention)
	if strings.EqualFold(kvDtype, "DISABLED") || kvDtype == "" {
		kvDtype = "bf16"
	} else {
		kvDtype = strings.ToLower(kvDtype)
	}

	modelName := strings.TrimSpace(req.ModelQuery)
	var modelID int64
	if spec != nil {
		modelName = spec.Name
		modelID = spec.ID
	}
	cardID := card.ID
	deployMode := "Colocated"
	if stage != "aggregation" {
		deployMode = "PD-Disaggregated"
	}
	base := model.ScenarioBaseline{
		Code:                fmt.Sprintf("SIZING-%s-%dC", strings.ToUpper(stage), numDevices),
		ModelID:             modelID,
		ModelName:           modelName,
		CardID:              &cardID,
		ChipModel:           card.ChipModel,
		CardName:            card.CardName,
		NodeCount:           nodes,
		NPUsPerNode:         perNode,
		TotalNPUs:           numDevices,
		InputLenAvg:         req.InputLen,
		OutputLenAvg:        req.OutputLen,
		PrefixCacheHitRatio: req.PrefixCacheHitRatio,
		DeployMode:          deployMode,
		Quantization:        quant,
		KVCacheDtype:        kvDtype,
		TargetTTFTMS:        req.TargetTTFTMS,
		TargetTPOTMS:        req.TargetTPOTMS,
		TTFTP90MS:           req.TargetTTFTMS,
		TPOTP90MS:           req.TargetTPOTMS,
		TotalThroughputTPS:  float64(numDevices) * 320.0,
	}

	// Match msmodeling-extend Planner.cs rule: never attach speculative decoding to disagg_prefill.
	specMethod := ""
	specTokens := 0
	if stage != "disagg_prefill" {
		specMethod = strings.ToLower(strings.TrimSpace(req.SpeculativeMethod))
		specTokens = req.NumSpeculativeTokens
		if specMethod != "" && specTokens <= 0 {
			specTokens = 4
		}
	}

	r := model.RecommendRequest{
		ModelQuery:             modelName,
		ModelID:                modelID,
		CardID:                 card.ID,
		ChipModel:              card.ChipModel,
		NodeCount:              nodes,
		TotalNPUs:              numDevices,
		InputLen:               req.InputLen,
		OutputLen:              req.OutputLen,
		PrefixCacheHitRatio:    req.PrefixCacheHitRatio,
		PrefixCacheHitRatioSet: true,
		TargetTTFTMS:           req.TargetTTFTMS,
		TargetTPOTMS:           req.TargetTPOTMS,
		// Cluster-wide TargetQPS is satisfied via replica scaling in EvaluateSizingRecommendations,
		// not forced onto a single instance probe (which triggers "Runner produced no results").
		TargetQPS:              0,
		Quantization:           quant,
		SimMode:                stage,
		CompileEnabled:         true,
		SpeculativeMethod:      specMethod,
		NumSpeculativeTokens:   specTokens,
		FastSimMode:            req.FastSimMode,
	}
	return r, base
}

// ResolveSizingCards selects candidate cards filtered by CandidateCardIDs (or all sim-ready cards).
func ResolveSizingCards(req model.HardwareSizingRequest, cards []model.AICardProfile) []model.AICardProfile {
	allowSet := map[int64]bool{}
	for _, id := range req.CandidateCardIDs {
		if id > 0 {
			allowSet[id] = true
		}
	}
	var out []model.AICardProfile
	for _, c := range cards {
		if len(allowSet) > 0 {
			if allowSet[c.ID] {
				out = append(out, c)
			}
			continue
		}
		if c.HasOperatorProfile {
			out = append(out, c)
		}
	}
	return out
}

// PlanSizingTasks performs L1 VRAM pruning and constructs the (stage, card, count) simulation matrix.
func PlanSizingTasks(req model.HardwareSizingRequest, spec *model.ModelSpec, candidateCards []model.AICardProfile) ([]model.SizingTaskItem, error) {
	normalizeSizingRequest(&req)
	if spec == nil {
		return nil, fmt.Errorf("未找到目标模型「%s」，请先在模型档案库中录入", req.ModelQuery)
	}
	if len(candidateCards) == 0 {
		return nil, fmt.Errorf("请至少选择一款支持仿真的候选昇腾设备")
	}
	if req.InputLen <= 0 || req.OutputLen <= 0 {
		return nil, fmt.Errorf("输入长度与输出长度必须大于 0")
	}
	if req.TargetTTFTMS <= 0 || req.TargetTPOTMS <= 0 {
		return nil, fmt.Errorf("TTFT 与 TPOT 目标阈值必须大于 0")
	}

	allowPD := boolValOrDefault(req.AllowPDDisagg, true)
	stages := []string{"aggregation"}
	if allowPD {
		stages = append(stages, "disagg_prefill", "disagg_decode")
	}

	minVRAM := estimateSizingMinVRAM(spec, req)
	var tasks []model.SizingTaskItem
	seq := 0

	for _, card := range candidateCards {
		simDev, _ := MapDeviceToMSModeling(&card, card.ChipModel)
		if !card.HasOperatorProfile {
			seq++
			tasks = append(tasks, model.SizingTaskItem{
				TaskID:     fmt.Sprintf("sz-%03d", seq),
				Stage:      "aggregation",
				CardID:     card.ID,
				CardName:   card.CardName,
				ChipModel:  card.ChipModel,
				SimDevice:  simDev,
				NumDevices: 8,
				Status:     "pruned",
				SkipReason: "设备尚未完成算子画像建模（has_operator_profile=false）",
			})
			continue
		}

		// Determine device scale ladder
		var counts []int
		if len(req.DeviceCounts) > 0 {
			seen := map[int]bool{}
			for _, cnt := range req.DeviceCounts {
				if cnt > 0 && !seen[cnt] {
					seen[cnt] = true
					counts = append(counts, cnt)
				}
			}
			sort.Ints(counts)
		} else {
			// Pick compact L1-grounded scale points (avoid combinatorial explosion)
			start := 8
			for _, d := range defaultSizingCounts {
				if d >= 8 && (minVRAM <= 0 || card.HBMCapacityGB*float64(d) >= minVRAM) {
					start = d
					break
				}
			}
			if minVRAM > 0 && card.HBMCapacityGB*float64(start) < minVRAM {
				start = 32
			}
			counts = []int{start}
			if start == 8 {
				counts = append(counts, 16)
			} else if start == 16 {
				counts = append(counts, 32)
			}
		}

		for _, stage := range stages {
			for _, cnt := range counts {
				seq++
				item := model.SizingTaskItem{
					TaskID:     fmt.Sprintf("sz-%03d", seq),
					Stage:      stage,
					CardID:     card.ID,
					CardName:   card.CardName,
					ChipModel:  card.ChipModel,
					SimDevice:  simDev,
					NumDevices: cnt,
				}
				totalHBM := card.HBMCapacityGB * float64(cnt)
				if minVRAM > 0 && totalHBM < minVRAM {
					item.Status = "pruned"
					item.Progress = 1.0
					item.ProgressText = "已剪枝"
					item.SkipReason = fmt.Sprintf("L1 显存剪枝：总 HBM %.0f GB < 预估最低需求 %.0f GB", totalHBM, minVRAM)
					tasks = append(tasks, item)
					continue
				}
				tReq, tBase := buildSyntheticSizingInput(req, spec, card, stage, cnt)
				if optSpec, err := BuildThroughputOptimizerSpec(tReq, tBase, spec, &card); err == nil {
					item.InputParams = BuildThroughputOptimizerWebParams(optSpec)
				}
				item.Status = "pending"
				item.Progress = 0.0
				item.ProgressText = "排队等待中"
				tasks = append(tasks, item)
			}
		}
	}
	return tasks, nil
}

// RunHardwareSizingParallel executes all non-pruned tasks using a bounded Go worker pool.
func RunHardwareSizingParallel(
	ctx context.Context,
	req model.HardwareSizingRequest,
	spec *model.ModelSpec,
	candidateCards []model.AICardProfile,
	tasks []model.SizingTaskItem,
	onUpdate func(idx int, item model.SizingTaskItem),
) {
	normalizeSizingRequest(&req)
	cardByID := make(map[int64]model.AICardProfile, len(candidateCards))
	for _, c := range candidateCards {
		cardByID[c.ID] = c
	}

	var runnable []int
	for i := range tasks {
		if tasks[i].Status == "pending" {
			runnable = append(runnable, i)
		}
	}
	if len(runnable) == 0 {
		return
	}

	workers := req.MaxConcurrency
	if workers > len(runnable) {
		workers = len(runnable)
	}
	if workers < 1 {
		workers = 1
	}

	ch := make(chan int, len(runnable))
	for _, idx := range runnable {
		ch <- idx
	}
	close(ch)

	var wg sync.WaitGroup
	for w := 0; w < workers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for idx := range ch {
				if ctx.Err() != nil {
					it := tasks[idx]
					it.Status = "cancelled"
					it.Error = "cancelled"
					tasks[idx] = it
					if onUpdate != nil {
						onUpdate(idx, it)
					}
					continue
				}
				it := tasks[idx]
				card := cardByID[it.CardID]
				it.Status = "running"
				it.Progress = 0.05
				it.ProgressText = "正在启动仿真..."
				tasks[idx] = it
				if onUpdate != nil {
					onUpdate(idx, it)
				}

				tReq, tBase := buildSyntheticSizingInput(req, spec, card, it.Stage, it.NumDevices)
				start := time.Now()
				sim, err := RunThroughputOptimizerWithProgress(ctx, tReq, tBase, spec, &card, func(progress float64, text string, remoteJobID string) {
					p := progress
					if p < 0.05 {
						p = 0.05
					}
					if p > 0.98 {
						p = 0.98
					}
					if p > it.Progress {
						it.Progress = p
					}
					if strings.TrimSpace(text) != "" {
						it.ProgressText = strings.TrimSpace(text)
					}
					if strings.TrimSpace(remoteJobID) != "" {
						it.RemoteJobID = strings.TrimSpace(remoteJobID)
					}
					it.ElapsedSec = math.Round(time.Since(start).Seconds()*100) / 100
					tasks[idx] = it
					if onUpdate != nil {
						onUpdate(idx, it)
					}
				})
				it.ElapsedSec = math.Round(time.Since(start).Seconds()*100) / 100
				if ctx.Err() != nil {
					it.Status = "cancelled"
					it.ProgressText = "已取消"
					it.Error = "cancelled"
				} else if err != nil && isMSModelingNoResultsErr(err) {
					it.Status = "no_feasible"
					it.Progress = 1.0
					it.ProgressText = "无可行解"
					it.Error = fmt.Sprintf("当前 %d 卡在目标 SLA/显存约束下无可行并行策略（msModeling 未产出候选解）", it.NumDevices)
					it.Simulation = sim
				} else if err != nil {
					it.Status = "failed"
					it.Progress = 1.0
					it.ProgressText = "执行失败"
					it.Error = err.Error()
					it.Simulation = sim
				} else if sim == nil || sim.Status != "OK" {
					it.Status = "no_feasible"
					it.Progress = 1.0
					it.ProgressText = "无可行解"
					if sim != nil && sim.Error != "" {
						it.Error = sim.Error
					} else {
						it.Error = "无满足 SLA 约束的可行配置"
					}
					it.Simulation = sim
				} else {
					it.Simulation = sim
					if sim.InputParams != nil {
						it.InputParams = sim.InputParams
					}
					it.Progress = 1.0
					if isSizingTaskSLOEligible(it.Stage, sim, req) {
						it.Status = "succeeded"
						it.ProgressText = "寻优完成"
					} else {
						it.Status = "no_feasible"
						it.ProgressText = "不满足 SLA"
						it.Error = fmt.Sprintf("不满足 SLA（TTFT=%.1fms/限%.1fms, TPOT=%.2fms/限%.2fms）", sim.TTFTMS, req.TargetTTFTMS, sim.TPOTMS, req.TargetTPOTMS)
					}
				}
				tasks[idx] = it
				if onUpdate != nil {
					onUpdate(idx, it)
				}
			}
		}()
	}
	wg.Wait()
}

func isMSModelingNoResultsErr(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "runner produced no results") || strings.Contains(msg, "no feasible")
}

func isSizingTaskSLOEligible(stage string, sim *model.SimulationOptimizeResult, req model.HardwareSizingRequest) bool {
	if sim == nil {
		return false
	}
	if stage != "disagg_decode" && req.TargetTTFTMS > 0 && sim.TTFTMS > 0 && sim.TTFTMS > req.TargetTTFTMS+sizingSLOEpsilonMS {
		return false
	}
	if stage != "disagg_prefill" && req.TargetTPOTMS > 0 && sim.TPOTMS > 0 && sim.TPOTMS > req.TargetTPOTMS+sizingSLOEpsilonMS {
		return false
	}
	return true
}

func stageQPS(task model.SizingTaskItem, req model.HardwareSizingRequest) float64 {
	if task.Simulation == nil {
		return 0
	}
	sim := task.Simulation
	if task.Stage == "disagg_prefill" && sim.PrefillQPS > 0 {
		return sim.PrefillQPS
	}
	if task.Stage == "disagg_decode" && sim.DecodeQPS > 0 {
		return sim.DecodeQPS
	}
	if sim.BalancedQPS > 0 {
		return sim.BalancedQPS
	}
	if sim.QPS > 0 {
		return sim.QPS
	}
	if sim.ThroughputTPS > 0 {
		if task.Stage == "disagg_prefill" && req.InputLen > 0 {
			return sim.ThroughputTPS / float64(req.InputLen)
		}
		if req.OutputLen > 0 {
			return sim.ThroughputTPS / float64(req.OutputLen)
		}
	}
	return 0
}

func countVerifiedBaselines(baselines []model.ScenarioBaseline, modelID int64, cardIDs ...int64) int {
	want := map[int64]bool{}
	for _, id := range cardIDs {
		if id > 0 {
			want[id] = true
		}
	}
	cnt := 0
	for _, b := range baselines {
		if b.ModelID != modelID || b.Maturity != "Verified-Prod" {
			continue
		}
		if b.CardID != nil && want[*b.CardID] {
			cnt++
		}
	}
	return cnt
}

func totalNodesForCount(numDevices int) int {
	if numDevices <= 0 {
		return 1
	}
	return int(math.Ceil(float64(numDevices) / 8.0))
}

func round1f(v float64) float64 {
	return math.Round(v*10) / 10
}

func round2f(v float64) float64 {
	return math.Round(v*100) / 100
}

// EvaluateSizingRecommendations is the main ranking function returning Top-3 recommendations and rejected items.
func EvaluateSizingRecommendations(
	req model.HardwareSizingRequest,
	spec *model.ModelSpec,
	candidateCards []model.AICardProfile,
	baselines []model.ScenarioBaseline,
	tasks []model.SizingTaskItem,
) ([]model.SizingRecommendation, []model.SizingRejectedItem) {
	normalizeSizingRequest(&req)
	allowPD := boolValOrDefault(req.AllowPDDisagg, true)
	allowHetero := boolValOrDefault(req.AllowHeterogeneousPD, true)

	cardByID := make(map[int64]model.AICardProfile, len(candidateCards))
	for _, c := range candidateCards {
		cardByID[c.ID] = c
	}

	var aggTasks, pTasks, dTasks []model.SizingTaskItem
	var rejected []model.SizingRejectedItem
	for _, t := range tasks {
		switch t.Status {
		case "succeeded":
			switch t.Stage {
			case "aggregation":
				aggTasks = append(aggTasks, t)
			case "disagg_prefill":
				pTasks = append(pTasks, t)
			case "disagg_decode":
				dTasks = append(dTasks, t)
			}
		case "pruned":
			rejected = append(rejected, model.SizingRejectedItem{
				Label:       t.CardName,
				Mode:        t.Stage,
				CardSummary: fmt.Sprintf("%s × %d卡", t.SimDevice, t.NumDevices),
				Reason:      t.SkipReason,
			})
		case "no_feasible", "failed":
			reason := t.Error
			if reason == "" {
				reason = "未产出可行配置"
			}
			rejected = append(rejected, model.SizingRejectedItem{
				Label:       t.CardName,
				Mode:        t.Stage,
				CardSummary: fmt.Sprintf("%s × %d卡", t.SimDevice, t.NumDevices),
				Reason:      reason,
			})
		}
	}

	var modelID int64
	if spec != nil {
		modelID = spec.ID
	}

	var pool []model.SizingRecommendation

	// 1. Homogeneous Aggregation candidates
	for _, t := range aggTasks {
		sim := t.Simulation
		qps := stageQPS(t, req)
		replicas := 1
		if req.TargetQPS > 0 && qps > 0 && qps < req.TargetQPS {
			replicas = int(math.Ceil(req.TargetQPS / qps))
		}
		totalDevs := t.NumDevices * replicas
		perNode := 8
		if totalDevs < 8 {
			perNode = totalDevs
		}
		nodes := totalNodesForCount(totalDevs)
		totQPS := qps * float64(replicas)
		totTPS := sim.ThroughputTPS * float64(replicas)
		normTPS := 0.0
		if totalDevs > 0 && totTPS > 0 {
			normTPS = totTPS * 4.0 / float64(totalDevs)
		}
		vCount := countVerifiedBaselines(baselines, modelID, t.CardID)
		pool = append(pool, model.SizingRecommendation{
			Mode:                  "aggregation",
			ModeLabel:             "PD 混部",
			TotalDevices:          totalDevs,
			TotalNodes:            nodes,
			ExpectedTTFTMS:        round2f(sim.TTFTMS),
			ExpectedTPOTMS:        round2f(sim.TPOTMS),
			ExpectedQPS:           round2f(totQPS),
			ThroughputTPS:         round1f(totTPS),
			NormalizedTPS:         round1f(normTPS),
			VerifiedBaselineCount: vCount,
			CardID:                t.CardID,
			CardName:              t.CardName,
			ChipModel:             t.ChipModel,
			SimDevice:             t.SimDevice,
			Parallel:              sim.Parallel,
			BatchSize:             sim.BatchSize,
			Concurrency:           sim.Concurrency,
			Nodes:                 nodes,
			CardsPerNode:          perNode,
			Replicas:              replicas,
			AggTaskID:             t.TaskID,
		})
	}

	// 2. Homogeneous & Heterogeneous PD Disaggregated pairs
	if allowPD && len(pTasks) > 0 && len(dTasks) > 0 {
		for _, pt := range pTasks {
			pCard := cardByID[pt.CardID]
			pSeries := chipSeries(pCard.ArchGeneration + " " + pCard.ChipModel)
			pQPS := stageQPS(pt, req)
			if pQPS <= 0 {
				continue
			}
			for _, dt := range dTasks {
				if !allowHetero && pt.CardID != dt.CardID {
					continue
				}
				dCard := cardByID[dt.CardID]
				dSeries := chipSeries(dCard.ArchGeneration + " " + dCard.ChipModel)
				if pSeries != "" && dSeries != "" && pSeries != "OTHER" && dSeries != "OTHER" && pSeries != dSeries {
					continue
				}
				dQPS := stageQPS(dt, req)
				if dQPS <= 0 {
					continue
				}

				np, nd := 1, 1
				if req.TargetQPS > 0 {
					np = int(math.Ceil(req.TargetQPS / pQPS))
					nd = int(math.Ceil(req.TargetQPS / dQPS))
				} else {
					// Pick minimal balanced integer ratio (1..4) minimizing QPS mismatch
					bestGap := 1e9
					for ip := 1; ip <= 2; ip++ {
						for id := 1; id <= 2; id++ {
							pv, dv := float64(ip)*pQPS, float64(id)*dQPS
							gap := math.Abs(pv-dv) / math.Max(pv, dv)
							if gap < bestGap-1e-6 || (math.Abs(gap-bestGap) <= 1e-6 && ip+id < np+nd) {
								bestGap = gap
								np, nd = ip, id
							}
						}
					}
				}
				totDevs := np*pt.NumDevices + nd*dt.NumDevices
				totNodes := np*totalNodesForCount(pt.NumDevices) + nd*totalNodesForCount(dt.NumDevices)
				pvTot := float64(np) * pQPS
				dvTot := float64(nd) * dQPS
				balQPS := math.Min(pvTot, dvTot)
				gapPct := 0.0
				if math.Max(pvTot, dvTot) > 0 {
					gapPct = math.Abs(pvTot-dvTot) / math.Max(pvTot, dvTot) * 100.0
				}
				// Output throughput comes from Decode stage scaled by Decode instances.
				totTPS := dt.Simulation.ThroughputTPS * float64(nd)
				normTPS := 0.0
				if totDevs > 0 && totTPS > 0 {
					normTPS = totTPS * 4.0 / float64(totDevs)
				}
				isHetero := pt.CardID != dt.CardID
				mode := "pd_homo"
				modeLabel := "同构 PD 分离"
				if isHetero {
					mode = "pd_hetero"
					modeLabel = "异构 PD 分离"
				}
				vCount := countVerifiedBaselines(baselines, modelID, pt.CardID, dt.CardID)
				rec := model.SizingRecommendation{
					Mode:                  mode,
					ModeLabel:             modeLabel,
					TotalDevices:          totDevs,
					TotalNodes:            totNodes,
					ExpectedTTFTMS:        round2f(pt.Simulation.TTFTMS),
					ExpectedTPOTMS:        round2f(dt.Simulation.TPOTMS),
					ExpectedQPS:           round2f(balQPS),
					ThroughputTPS:         round1f(totTPS),
					NormalizedTPS:         round1f(normTPS),
					VerifiedBaselineCount: vCount,
					PrefillCardID:         pt.CardID,
					PrefillCardName:       pt.CardName,
					PrefillChipModel:      pt.ChipModel,
					PrefillSimDevice:      pt.SimDevice,
					PrefillInstances:      np,
					PrefillDevicesPerInst: pt.NumDevices,
					PrefillParallel:       pt.Simulation.Parallel,
					PrefillQPS:            round2f(pQPS),
					DecodeCardID:          dt.CardID,
					DecodeCardName:        dt.CardName,
					DecodeChipModel:       dt.ChipModel,
					DecodeSimDevice:       dt.SimDevice,
					DecodeInstances:       nd,
					DecodeDevicesPerInst:  dt.NumDevices,
					DecodeParallel:        dt.Simulation.Parallel,
					DecodeQPS:             round2f(dQPS),
					PDQPSGapPct:           round1f(gapPct),
					PrefillTaskID:         pt.TaskID,
					DecodeTaskID:          dt.TaskID,
				}
				if !isHetero {
					rec.CardID = pt.CardID
					rec.CardName = pt.CardName
					rec.ChipModel = pt.ChipModel
					rec.SimDevice = pt.SimDevice
					rec.Nodes = totNodes
					rec.CardsPerNode = 8
					if totDevs < 8 {
						rec.CardsPerNode = totDevs
					}
				}
				pool = append(pool, rec)
			}
		}
	}

	if len(pool) == 0 {
		return []model.SizingRecommendation{}, rejected
	}

	// Score normalization baselines
	minDevs, minNodes, maxNormTPS := pool[0].TotalDevices, pool[0].TotalNodes, pool[0].NormalizedTPS
	for _, r := range pool[1:] {
		if r.TotalDevices < minDevs {
			minDevs = r.TotalDevices
		}
		if r.TotalNodes < minNodes {
			minNodes = r.TotalNodes
		}
		if r.NormalizedTPS > maxNormTPS {
			maxNormTPS = r.NormalizedTPS
		}
	}

	for i := range pool {
		r := &pool[i]
		// 1. Resource efficiency (max 40)
		devRatio := float64(minDevs) / math.Max(1, float64(r.TotalDevices))
		nodeRatio := float64(minNodes) / math.Max(1, float64(r.TotalNodes))
		resScore := 40.0 * (0.75*devRatio + 0.25*nodeRatio)
		if req.SortPreference == "min_nodes" {
			resScore = 40.0 * (0.40*devRatio + 0.60*nodeRatio)
		} else if req.SortPreference == "max_efficiency" && maxNormTPS > 0 {
			effRatio := r.NormalizedTPS / maxNormTPS
			resScore = 40.0 * (0.45*devRatio + 0.55*effRatio)
		}

		// 2. SLA margin (max 25)
		ttftMargin := 0.5
		if req.TargetTTFTMS > 0 && r.ExpectedTTFTMS > 0 {
			ttftMargin = math.Max(0, math.Min(1, (req.TargetTTFTMS-r.ExpectedTTFTMS)/req.TargetTTFTMS+0.6))
		}
		tpotMargin := 0.5
		if req.TargetTPOTMS > 0 && r.ExpectedTPOTMS > 0 {
			tpotMargin = math.Max(0, math.Min(1, (req.TargetTPOTMS-r.ExpectedTPOTMS)/req.TargetTPOTMS+0.6))
		}
		slaScore := 12.5*ttftMargin + 12.5*tpotMargin

		// 3. Throughput & P/D balance (max 15)
		eff := 1.0
		if maxNormTPS > 0 && r.NormalizedTPS > 0 {
			eff = math.Max(0.3, math.Min(1.0, r.NormalizedTPS/maxNormTPS))
		}
		bal := 1.0
		if r.Mode != "aggregation" {
			bal = math.Max(0.35, 1.0-r.PDQPSGapPct/100.0)
		}
		thrScore := 15.0 * (0.6*eff + 0.4*bal)

		// 4. Engineering practicality (max 20)
		engScore := 12.0
		if r.Mode == "aggregation" {
			engScore += 4.0 // simplest ops
		} else if r.Mode == "pd_homo" {
			engScore += 2.5
		} else {
			engScore += 1.0 // hetero adds modest ops complexity
		}
		if r.VerifiedBaselineCount > 0 {
			engScore += 4.0
		} else {
			engScore += 1.0
		}
		engScore = math.Min(20.0, engScore)

		r.Breakdown = model.SizingScoreBreakdown{
			ResourceScore:    round1f(resScore),
			SLAScore:         round1f(slaScore),
			ThroughputScore:  round1f(thrScore),
			EngineeringScore: round1f(engScore),
		}
		r.Score = round1f(math.Min(100, resScore+slaScore+thrScore+engScore))
		r.Dims = []model.SizingDimStatus{
			{Key: "resource", Label: "资源精简", Status: dimStatus(resScore >= 30)},
			{Key: "sla", Label: "SLA达标", Status: dimStatus(slaScore >= 15)},
			{Key: "throughput", Label: "吞吐均衡", Status: dimStatus(thrScore >= 10)},
			{Key: "engineering", Label: "工程落地", Status: dimStatus(engScore >= 14)},
		}

		// Build human-readable reasons
		var reasons []string
		if r.Mode == "pd_hetero" {
			reasons = append(reasons, fmt.Sprintf("异构分工：Prefill 选用 %s，Decode 选用 %s，共 %d 卡（%d 节点）", shortCardLabel(r.PrefillCardName), shortCardLabel(r.DecodeCardName), r.TotalDevices, r.TotalNodes))
		} else if r.Mode == "pd_homo" {
			reasons = append(reasons, fmt.Sprintf("同构 PD 分离：%s 共 %d 卡（%dP:%dD 实例配比），兼顾长输入隔离与统一运维", shortCardLabel(r.PrefillCardName), r.TotalDevices, r.PrefillInstances, r.DecodeInstances))
		} else {
			reasons = append(reasons, fmt.Sprintf("极简混部：%s 共 %d 卡（%d 节点），运维复杂度最低", shortCardLabel(r.CardName), r.TotalDevices, r.TotalNodes))
		}
		if r.TotalDevices == minDevs {
			reasons = append(reasons, fmt.Sprintf("达成当前候选集最少总卡数（%d 卡）", r.TotalDevices))
		} else {
			reasons = append(reasons, fmt.Sprintf("较最少卡数方案多 %d 卡，但换取更优 SLA 余量或吞吐", r.TotalDevices-minDevs))
		}
		if req.TargetTTFTMS > 0 && req.TargetTPOTMS > 0 {
			reasons = append(reasons, fmt.Sprintf("仿真预期 TTFT %.1fms（限 %.0fms）、TPOT %.2fms（限 %.1fms）", r.ExpectedTTFTMS, req.TargetTTFTMS, r.ExpectedTPOTMS, req.TargetTPOTMS))
		}
		if r.VerifiedBaselineCount > 0 {
			reasons = append(reasons, fmt.Sprintf("基线库已有 %d 条同模型商用实测基线佐证", r.VerifiedBaselineCount))
		}
		r.Reasons = reasons
		r.SummaryReason = strings.Join(reasons[:minInt(2, len(reasons))], "；") + "。"
	}

	sort.Slice(pool, func(i, j int) bool {
		if pool[i].Score != pool[j].Score {
			return pool[i].Score > pool[j].Score
		}
		if pool[i].TotalDevices != pool[j].TotalDevices {
			return pool[i].TotalDevices < pool[j].TotalDevices
		}
		return pool[i].ExpectedQPS > pool[j].ExpectedQPS
	})

	// Select up to Top-3 differentiated recommendations
	selected := pickTop3Differentiated(pool)
	for i := range selected {
		selected[i].Rank = i + 1
	}
	return selected, rejected
}

func dimStatus(ok bool) string {
	if ok {
		return "ok"
	}
	return "warn"
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func shortCardLabel(name string) string {
	s := strings.TrimSpace(name)
	if s == "" {
		return "Ascend"
	}
	return s
}

func recUniqueKey(r model.SizingRecommendation) string {
	if r.Mode == "aggregation" {
		return fmt.Sprintf("agg:%d:%d", r.CardID, r.TotalDevices)
	}
	return fmt.Sprintf("%s:%d:%d:%d:%d", r.Mode, r.PrefillCardID, r.DecodeCardID, r.PrefillInstances, r.DecodeInstances)
}

func pickTop3Differentiated(sorted []model.SizingRecommendation) []model.SizingRecommendation {
	if len(sorted) == 0 {
		return nil
	}
	used := map[string]bool{}
	var out []model.SizingRecommendation
	add := func(r model.SizingRecommendation, tag string) {
		k := recUniqueKey(r)
		if used[k] || len(out) >= 3 {
			return
		}
		used[k] = true
		r.Tag = tag
		out = append(out, r)
	}

	// #1 Highest overall score
	add(sorted[0], "综合最优")

	// #2 Encourage diversity: hetero vs homo
	if sorted[0].Mode == "pd_hetero" {
		for _, r := range sorted[1:] {
			if r.Mode != "pd_hetero" {
				add(r, "同构极简")
				break
			}
		}
	} else {
		for _, r := range sorted[1:] {
			if r.Mode == "pd_hetero" {
				add(r, "异构 PD 优选")
				break
			}
		}
	}

	// #3 Best SLA margin or distinct card/mode
	bestMarginIdx := -1
	for i, r := range sorted {
		if used[recUniqueKey(r)] {
			continue
		}
		if bestMarginIdx == -1 || r.Breakdown.SLAScore > sorted[bestMarginIdx].Breakdown.SLAScore {
			bestMarginIdx = i
		}
	}
	if bestMarginIdx >= 0 && len(out) < 3 {
		tag := "性能余量最优"
		if sorted[bestMarginIdx].Mode == "pd_hetero" && out[0].Mode != "pd_hetero" && (len(out) < 2 || out[1].Mode != "pd_hetero") {
			tag = "异构 PD 优选"
		} else if sorted[bestMarginIdx].Mode == "aggregation" {
			tag = "同构极简"
		}
		add(sorted[bestMarginIdx], tag)
	}

	// Fill any remaining slot up to 3
	for _, r := range sorted {
		if len(out) >= 3 {
			break
		}
		add(r, "备选推荐")
	}
	return out
}
