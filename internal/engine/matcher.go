package engine

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strings"

	"modbaselib/internal/model"
)

// NormalizeModelName cleans user typos and aliases (e.g., "deekseek v4.1 Flash" -> "deepseek-v4.1-flash").
func NormalizeModelName(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	// Common typo corrections seen in FDE queries
	replacer := strings.NewReplacer(
		"deekseek", "deepseek",
		"deepseak", "deepseek",
		"deep-seek", "deepseek",
		"qwen-3", "qwen3",
		"qwen 3", "qwen3",
		"qwen-2.5", "qwen2.5",
		"qwen 2.5", "qwen2.5",
		"_", "-",
		" ", "-",
	)
	s = replacer.Replace(s)
	for strings.Contains(s, "--") {
		s = strings.ReplaceAll(s, "--", "-")
	}
	return s
}

func chipSeries(chip string) string {
	c := strings.ToUpper(chip)
	switch {
	case strings.Contains(c, "950"):
		return "A5"
	case strings.Contains(c, "910C") || strings.Contains(c, "A3"):
		return "A3"
	case strings.Contains(c, "910B") || strings.Contains(c, "A2"):
		return "A2"
	default:
		return "OTHER"
	}
}

func normalizeChip(chip string) string {
	c := strings.ToUpper(strings.TrimSpace(chip))
	c = strings.TrimPrefix(c, "ASCEND ")
	c = strings.TrimPrefix(c, "ASCEND")
	c = strings.TrimSpace(c)
	return c
}

// ResolveTargetModel finds the best matching ModelSpec from user query/model_id.
func ResolveTargetModel(req model.RecommendRequest, models []model.ModelSpec) (*model.ModelSpec, string) {
	if req.ModelID > 0 {
		for i := range models {
			if models[i].ID == req.ModelID {
				return &models[i], ""
			}
		}
	}
	norm := NormalizeModelName(req.ModelQuery)
	if norm == "" {
		return nil, ""
	}
	// 1. Exact code or normalized name match
	for i := range models {
		if NormalizeModelName(models[i].Code) == norm || NormalizeModelName(models[i].Name) == norm {
			note := ""
			if strings.ToLower(strings.TrimSpace(req.ModelQuery)) != strings.ToLower(models[i].Name) &&
				strings.ToLower(strings.TrimSpace(req.ModelQuery)) != strings.ToLower(models[i].Code) {
				note = fmt.Sprintf("已自动将输入 \"%s\" 标准化识别为模型档案「%s」", req.ModelQuery, models[i].Name)
			}
			return &models[i], note
		}
	}
	// 2. Substring / token overlap scoring
	tokens := strings.Split(norm, "-")
	bestIdx := -1
	bestScore := 0.0
	for i, m := range models {
		target := NormalizeModelName(m.Name + "-" + m.Code + "-" + m.RepoID)
		hits := 0
		for _, tok := range tokens {
			if tok != "" && strings.Contains(target, tok) {
				hits++
			}
		}
		score := float64(hits) / math.Max(1, float64(len(tokens)))
		if strings.Contains(target, norm) {
			score += 0.5
		}
		if score > bestScore {
			bestScore = score
			bestIdx = i
		}
	}
	if bestIdx >= 0 && bestScore >= 0.45 {
		m := &models[bestIdx]
		note := fmt.Sprintf("基于模糊语义匹配，将 \"%s\" 关联至模型档案「%s」", req.ModelQuery, m.Name)
		return m, note
	}
	return nil, fmt.Sprintf("未在模型库中精确命中 \"%s\"，已按跨模型近似架构进行参考推荐", req.ModelQuery)
}

// ResolveTargetCard locates the requested AI card profile by card_id or chip_model/card_name.
func ResolveTargetCard(req model.RecommendRequest, cards []model.AICardProfile) *model.AICardProfile {
	if req.CardID > 0 {
		for i := range cards {
			if cards[i].ID == req.CardID {
				return &cards[i]
			}
		}
	}
	q := normalizeChip(req.ChipModel)
	if q == "" {
		return nil
	}
	for i := range cards {
		if normalizeChip(cards[i].ChipModel) == q || normalizeChip(cards[i].CardName) == q {
			return &cards[i]
		}
	}
	return nil
}

func cardSupportsPrecision(card *model.AICardProfile, targetQuant string) bool {
	if card == nil || strings.TrimSpace(targetQuant) == "" {
		return true
	}
	allowed := map[string]bool{}
	for _, p := range card.SupportedPrecisions {
		allowed[strings.ToUpper(strings.TrimSpace(p))] = true
	}
	// Derive native precisions automatically from non-nil Dense peak fields
	if card.FP16BF16TFLOPS != nil {
		allowed["FP16"] = true
		allowed["BF16"] = true
	}
	if card.FP8TFLOPS != nil {
		allowed["FP8"] = true
		allowed["MXFP8"] = true
	}
	if card.INT8TOPS != nil {
		allowed["INT8"] = true
	}
	if card.MXFP4TFLOPS != nil {
		allowed["MXFP4"] = true
	}
	if len(allowed) == 0 {
		return true
	}
	parts := strings.FieldsFunc(targetQuant, func(r rune) bool {
		return r == '/' || r == ',' || r == ' ' || r == '+'
	})
	for _, p := range parts {
		tok := strings.ToUpper(strings.TrimSpace(p))
		if tok == "" {
			continue
		}
		if allowed[tok] {
			return true
		}
		switch tok {
		case "W8A8C8":
			if allowed["W8A8"] || allowed["INT8"] {
				return true
			}
		case "W4A8C8":
			if allowed["W4A8"] || allowed["INT8"] {
				return true
			}
		case "W8A8", "W4A8":
			if allowed["INT8"] {
				return true
			}
		case "W4A16", "W8A16":
			if allowed["FP16"] || allowed["BF16"] {
				return true
			}
		}
	}
	return false
}

// MatchBaselines ranks historical scenario baselines against the user's target scenario.
// Returns candidates, resolved targetModel, matchNote, and whether cold-start fallback was triggered.
func MatchBaselines(req model.RecommendRequest, models []model.ModelSpec, baselines []model.ScenarioBaseline, cards []model.AICardProfile) ([]model.MatchCandidate, *model.ModelSpec, string, bool) {
	targetModel, matchNote := ResolveTargetModel(req, models)
	targetCard := ResolveTargetCard(req, cards)
	modelByID := make(map[int64]model.ModelSpec, len(models))
	for _, m := range models {
		modelByID[m.ID] = m
	}

	reqChipStr := req.ChipModel
	if reqChipStr == "" && targetCard != nil {
		reqChipStr = targetCard.ChipModel
	}
	reqChip := normalizeChip(reqChipStr)
	reqSeries := chipSeries(reqChipStr)
	if targetCard != nil && targetCard.ArchGeneration != "" {
		reqSeries = chipSeries(targetCard.ArchGeneration + " " + targetCard.ChipModel)
	}

	reqTotalCards := req.TotalNPUs
	reqNodes := req.NodeCount
	if req.DeployHardwareConfig != nil {
		if req.DeployHardwareConfig.TotalCards > 0 {
			reqTotalCards = req.DeployHardwareConfig.TotalCards
		}
		if req.DeployHardwareConfig.Nodes > 0 {
			reqNodes = req.DeployHardwareConfig.Nodes
		}
	}

	scoreAll := func(allowCrossModel bool) []model.MatchCandidate {
		var list []model.MatchCandidate
		for _, b := range baselines {
			bm := modelByID[b.ModelID]

			// 1. Model dimension (max 30)
			modelScore := 0.0
			if targetModel != nil {
				if b.ModelID == targetModel.ID {
					modelScore = 30.0
				} else if strings.EqualFold(bm.Family, targetModel.Family) && strings.EqualFold(bm.ArchType, targetModel.ArchType) {
					if !allowCrossModel {
						modelScore = 16.0
					} else {
						modelScore = 18.0
					}
				} else if strings.EqualFold(bm.ArchType, targetModel.ArchType) {
					modelScore = 10.0
				} else {
					modelScore = 4.0
				}
			} else {
				modelScore = 25.0
			}

			// Filter out unrelated models unless cross-model fallback is active
			if targetModel != nil && b.ModelID != targetModel.ID && !allowCrossModel && modelScore < 15.0 {
				continue
			}

			// 2. Hardware chip affinity (max 20)
			hwScore := 20.0
			blChip := normalizeChip(b.ChipModel)
			blSeries := chipSeries(b.ChipModel)
			if reqChip != "" {
				if blChip == reqChip {
					hwScore = 20.0
				} else if blSeries == reqSeries && reqSeries != "OTHER" {
					hwScore = 17.0
				} else if (reqSeries == "A5" && blSeries == "A3") || (reqSeries == "A3" && blSeries == "A5") {
					hwScore = 10.5
				} else {
					hwScore = 6.5
				}
			}

			// 3. Scale & Topology (max 15)
			scaleScore := 15.0
			if reqTotalCards > 0 {
				if b.TotalNPUs == reqTotalCards && (reqNodes == 0 || b.NodeCount == reqNodes) {
					scaleScore = 15.0
				} else if b.TotalNPUs == reqTotalCards {
					scaleScore = 12.0
				} else {
					ratio := math.Abs(math.Log2(float64(reqTotalCards) / math.Max(1, float64(b.TotalNPUs))))
					scaleScore = 15.0 * math.Exp(-ratio*0.55)
				}
			}

			// 4. Workload similarity (max 15: input 9 + output 6)
			workloadScore := 15.0
			if req.InputLen > 0 || req.OutputLen > 0 {
				inScore := 9.0
				outScore := 6.0
				if req.InputLen > 0 && b.InputLenAvg > 0 {
					diff := math.Abs(math.Log2(float64(req.InputLen+1) / float64(b.InputLenAvg+1)))
					inScore = 9.0 * math.Exp(-diff*0.6)
				}
				if req.OutputLen > 0 && b.OutputLenAvg > 0 {
					diff := math.Abs(math.Log2(float64(req.OutputLen+1) / float64(b.OutputLenAvg+1)))
					outScore = 6.0 * math.Exp(-diff*0.6)
				}
				workloadScore = inScore + outScore
			}

			// 5. SLA feasibility (max 15: TTFT 7.5 + TPOT 7.5)
			slaScore := 15.0
			ttftFeasible := true
			tpotFeasible := true
			ttftTight := false
			tpotTight := false

			if req.TargetTTFTMS > 0 && b.TTFTP90MS > 0 {
				if b.TTFTP90MS <= req.TargetTTFTMS {
					slaScore = 7.5
				} else if b.TTFTP90MS <= req.TargetTTFTMS*1.35 {
					ratio := (b.TTFTP90MS - req.TargetTTFTMS) / (req.TargetTTFTMS * 0.35)
					slaScore = 7.5 - 3.5*ratio
					ttftTight = true
				} else {
					slaScore = 2.0
					ttftFeasible = false
				}
			} else {
				slaScore = 7.5
			}

			tpotScore := 7.5
			if req.TargetTPOTMS > 0 && b.TPOTP90MS > 0 {
				if b.TPOTP90MS <= req.TargetTPOTMS {
					tpotScore = 7.5
				} else if b.TPOTP90MS <= req.TargetTPOTMS*1.35 {
					ratio := (b.TPOTP90MS - req.TargetTPOTMS) / (req.TargetTPOTMS * 0.35)
					tpotScore = 7.5 - 3.5*ratio
					tpotTight = true
				} else {
					tpotScore = 2.0
					tpotFeasible = false
				}
			}
			slaScore += tpotScore

			// 6. Optional preferences & maturity (max 5)
			prefScore := 0.0
			if req.EngineName == "" || strings.EqualFold(req.EngineName, b.EngineName) {
				prefScore += 2.0
			}
			if req.DeployMode == "" || strings.EqualFold(req.DeployMode, b.DeployMode) {
				prefScore += 1.0
			}
			switch b.Maturity {
			case "Verified-Prod":
				prefScore += 2.0
			case "Verified-Lab":
				prefScore += 1.2
			default:
				prefScore += 0.4
			}

			total := math.Round((modelScore+hwScore+scaleScore+workloadScore+slaScore+prefScore)*10) / 10
			isCustSpec := b.ReuseScope == "customer_specific"
			if isCustSpec {
				total = math.Round((total-6.0)*10) / 10
				if total < 0 {
					total = 0
				}
			}
			if total > 100 {
				total = 100
			}

			grade := "Reference"
			switch {
			case total >= 90:
				grade = "Exact"
			case total >= 78:
				grade = "High"
			case total >= 65:
				grade = "Medium"
			}

			feasibility := "LIKELY_PASS"
			if !ttftFeasible || !tpotFeasible {
				feasibility = "AT_RISK"
			} else if ttftTight || tpotTight {
				feasibility = "NEEDS_TUNING"
			}

			gaps, hints, l1Blocked := analyzeGapsAndHints(req, b, targetModel, targetCard, reqTotalCards, reqNodes)
			if isCustSpec {
				custLabel := b.CustomerName
				if custLabel == "" {
					custLabel = "客户私有"
				}
				action := "导出部署包前请将受限镜像/权重替换为通用镜像与公共权重制品"
				if len(b.ProfileJSON) > 0 {
					var prof struct {
						Practice struct {
							ReplacementGuide string `json:"replacement_guide"`
						} `json:"practice"`
					}
					if json.Unmarshal(b.ProfileJSON, &prof) == nil && strings.TrimSpace(prof.Practice.ReplacementGuide) != "" {
						action = strings.TrimSpace(prof.Practice.ReplacementGuide)
					}
				}
				gaps = append(gaps, model.GapItem{
					Dimension:   "reuse_scope",
					Severity:    "warning",
					Requested:   "通用可复用交付件",
					BaselineVal: fmt.Sprintf("客户定制（%s）", custLabel),
					Impact:      "含客户受限镜像或特制权重，不可直接原样交付至其它客户",
					Action:      action,
				})
			}
			if l1Blocked {
				feasibility = "AT_RISK"
			}

			list = append(list, model.MatchCandidate{
				Baseline:   b,
				TotalScore: total,
				MatchGrade: grade,
				Breakdown: model.ScoreBreakdown{
					ModelScore:    round1(modelScore),
					HardwareScore: round1(hwScore),
					ScaleScore:    round1(scaleScore),
					WorkloadScore: round1(workloadScore),
					SLAScore:      round1(slaScore),
					PrefScore:     round1(prefScore),
				},
				SLAFeasibility: feasibility,
				Gaps:           gaps,
				TuningHints:    hints,
			})
		}
		return list
	}

	candidates := scoreAll(req.IncludeCrossModel)
	fallbackUsed := false
	// Cold-start graceful fallback: never return empty candidates if baselines exist
	if len(candidates) == 0 && len(baselines) > 0 {
		fallbackUsed = true
		candidates = scoreAll(true)
		if matchNote != "" {
			matchNote += "；"
		}
		if targetModel != nil {
			matchNote += fmt.Sprintf("基线库暂无「%s」精确历史基线，已触发冷启动降级推荐同架构（%s）参考基线", targetModel.Name, targetModel.ArchType)
		} else {
			matchNote += "已触发跨模型参考推荐，请重点核对下方差距分析与 L1 预检结果"
		}
	}

	sort.Slice(candidates, func(i, j int) bool {
		if targetModel != nil {
			iSame := candidates[i].Baseline.ModelID == targetModel.ID
			jSame := candidates[j].Baseline.ModelID == targetModel.ID
			if iSame != jSame {
				return iSame
			}
		}
		iCust := candidates[i].Baseline.ReuseScope == "customer_specific"
		jCust := candidates[j].Baseline.ReuseScope == "customer_specific"
		if iCust != jCust && math.Abs(candidates[i].TotalScore-candidates[j].TotalScore) <= 5.0 {
			return !iCust
		}
		if candidates[i].TotalScore != candidates[j].TotalScore {
			return candidates[i].TotalScore > candidates[j].TotalScore
		}
		return candidates[i].Baseline.ID < candidates[j].Baseline.ID
	})

	if len(candidates) > 6 {
		candidates = candidates[:6]
	}

	return candidates, targetModel, matchNote, fallbackUsed
}

func quantBytesPerParam(quant string) float64 {
	q := strings.ToUpper(strings.TrimSpace(quant))
	switch {
	case strings.Contains(q, "MXFP4") || strings.Contains(q, "W4") || strings.Contains(q, "INT4"):
		return 0.60
	case strings.Contains(q, "FP8") || strings.Contains(q, "W8") || strings.Contains(q, "INT8") || strings.Contains(q, "MXFP8"):
		return 1.05
	default:
		return 2.0
	}
}

// EvaluateL1Precheck performs structured L1 hard-constraint validation & Roofline VRAM/TPOT estimation.
func EvaluateL1Precheck(req model.RecommendRequest, targetModel *model.ModelSpec, targetCard *model.AICardProfile, topBaseline *model.ScenarioBaseline) *model.L1PrecheckResult {
	totalCards := req.TotalNPUs
	if req.DeployHardwareConfig != nil && req.DeployHardwareConfig.TotalCards > 0 {
		totalCards = req.DeployHardwareConfig.TotalCards
	}
	if totalCards <= 0 && topBaseline != nil {
		totalCards = topBaseline.TotalNPUs
	}
	if totalCards <= 0 {
		totalCards = 1
	}

	effectiveQuant := strings.TrimSpace(req.Quantization)
	if effectiveQuant == "" && topBaseline != nil {
		effectiveQuant = topBaseline.Quantization
	}

	res := &model.L1PrecheckResult{
		OverallStatus:  "PASS",
		EffectiveQuant: effectiveQuant,
		TotalCards:     totalCards,
		HBMCheck:       model.L1CheckItem{Status: "PASS", Title: "HBM 显存下界预检", Detail: "显存充裕，可满足模型权重与目标并发 KV Cache。"},
		PrecisionCheck: model.L1CheckItem{Status: "PASS", Title: "推理精度兼容校验", Detail: "目标精度与设备支持矩阵兼容。"},
		OperatorProfileCheck: model.L1CheckItem{
			Status: "PASS",
			Title:  "算子画像状态 (Escalation Path)",
			Detail: "设备已完成算子画像建模，允许执行性能仿真与基线复用。",
		},
	}

	if targetModel != nil {
		res.TargetModelName = targetModel.Name
	} else {
		res.TargetModelName = req.ModelQuery
	}

	if targetCard != nil {
		res.TargetCardName = targetCard.CardName
		if targetCard.HasOperatorProfile {
			detail := fmt.Sprintf("设备「%s」已完成仿真适配，支持性能仿真与基线复用。", targetCard.CardName)
			if strings.TrimSpace(targetCard.SimHardwareName) != "" {
				detail = fmt.Sprintf("设备「%s」已完成仿真适配（仿真平台硬件名：%s）。", targetCard.CardName, targetCard.SimHardwareName)
			}
			res.OperatorProfileCheck = model.L1CheckItem{
				Status: "PASS",
				Title:  "仿真适配校验通过",
				Detail: detail,
			}
		}
		res.TotalHBMGB = round1(targetCard.HBMCapacityGB * float64(totalCards))
		ic := targetCard.InterconnectProtocol
		if targetCard.InterconnectBandwidthGBs > 0 {
			ic = fmt.Sprintf("%s %.0fGB/s", targetCard.InterconnectProtocol, targetCard.InterconnectBandwidthGBs)
		}
		res.InterconnectSummary = ic
	} else if topBaseline != nil {
		res.TargetCardName = topBaseline.ChipModel
	}

	// 1. Estimate weight VRAM (GB)
	bytesPerParam := quantBytesPerParam(effectiveQuant)
	weightGB := 0.0
	if targetModel != nil {
		for _, v := range targetModel.Variants {
			if effectiveQuant != "" && strings.Contains(strings.ToUpper(v.QuantFormat), strings.ToUpper(effectiveQuant)) {
				if v.DiskGB > 0 {
					weightGB = v.DiskGB
					break
				}
				if v.MinVRAMGB > 0 {
					weightGB = v.MinVRAMGB * 0.85
					break
				}
			}
		}
		if weightGB == 0 && targetModel.TotalParamsB > 0 {
			weightGB = targetModel.TotalParamsB * bytesPerParam
		}
		if weightGB == 0 {
			for _, v := range targetModel.Variants {
				if v.DiskGB > 0 && (weightGB == 0 || v.DiskGB < weightGB) {
					weightGB = v.DiskGB
				}
			}
		}
	}
	if weightGB == 0 && topBaseline != nil && topBaseline.HBMPeakGB > 0 && topBaseline.TotalNPUs > 0 {
		weightGB = topBaseline.HBMPeakGB * float64(topBaseline.TotalNPUs) * 0.65
	}
	res.EstimatedWeightGB = round1(weightGB)

	// 2. Estimate KV Cache VRAM (GB) with 15% runtime activation/fragmentation overhead
	inLen := req.InputLen
	outLen := req.OutputLen
	conc := req.Concurrency
	if topBaseline != nil {
		if inLen <= 0 {
			inLen = topBaseline.InputLenAvg
		}
		if outLen <= 0 {
			outLen = topBaseline.OutputLenAvg
		}
		if conc <= 0 {
			conc = topBaseline.Concurrency
		}
	}
	if inLen <= 0 {
		inLen = 4096
	}
	if outLen <= 0 {
		outLen = 1024
	}
	if conc <= 0 {
		conc = 16
	}
	kvScale := 1.0
	kvDtype := "bf16"
	if topBaseline != nil && topBaseline.KVCacheDtype != "" {
		kvDtype = strings.ToLower(topBaseline.KVCacheDtype)
	}
	if strings.Contains(kvDtype, "fp8") || strings.Contains(kvDtype, "int8") {
		kvScale = 0.55
	}
	kvBytesPerTok := 0.0
	if targetModel != nil && targetModel.KVBytesPerToken > 0 {
		kvBytesPerTok = float64(targetModel.KVBytesPerToken)
	}
	kvGB := kvBytesPerTok * float64(inLen+outLen) * float64(conc) * kvScale / 1e9
	// Apply 15% runtime/fragmentation safety margin on top of weight + KV
	requiredVRAM := (weightGB + kvGB) * 1.15
	res.EstimatedKVGB = round1(kvGB)
	res.RequiredVRAMGB = round1(requiredVRAM)

	if targetCard != nil && targetCard.HBMCapacityGB > 0 && requiredVRAM > 0 {
		res.RecommendedMinCards = int(math.Ceil(requiredVRAM / (targetCard.HBMCapacityGB * 0.85)))
		if res.RecommendedMinCards < 1 {
			res.RecommendedMinCards = 1
		}
		if res.TotalHBMGB > 0 {
			res.HBMUtilizationPct = round1(requiredVRAM / res.TotalHBMGB * 100.0)
		}
		if res.TotalHBMGB < requiredVRAM || res.HBMUtilizationPct > 95 {
			deficit := requiredVRAM - res.TotalHBMGB
			res.HBMCheck = model.L1CheckItem{
				Status: "BLOCKED",
				Title:  "HBM 显存下界预检未通过",
				Detail: fmt.Sprintf("预估需求 %.1f GB（权重 %.1f + KV %.1f + 15%% 余量）超出总 HBM %.1f GB（利用率 %.1f%%，缺口 %.1f GB）。",
					res.RequiredVRAMGB, res.EstimatedWeightGB, res.EstimatedKVGB, res.TotalHBMGB, res.HBMUtilizationPct, math.Max(0, deficit)),
				Action: fmt.Sprintf("建议至少扩容至 %d 卡（%s），或切换更低比特量化权重 / 降低并发 / 开启 KV Offload。", res.RecommendedMinCards, targetCard.CardName),
			}
		} else if res.HBMUtilizationPct > 85 {
			res.HBMCheck = model.L1CheckItem{
				Status: "WARN",
				Title:  "HBM 显存水位偏高",
				Detail: fmt.Sprintf("预估需求 %.1f GB / 总 HBM %.1f GB（利用率 %.1f%%），并发突发或超长输入可能逼近 OOM。",
					res.RequiredVRAMGB, res.TotalHBMGB, res.HBMUtilizationPct),
				Action: fmt.Sprintf("建议预留 >=15%% 显存余量，推荐扩容至 %d 卡或调低 max-num-seqs / 启用 Prefix Cache。", res.RecommendedMinCards),
			}
		} else {
			res.HBMCheck = model.L1CheckItem{
				Status: "PASS",
				Title:  "HBM 显存下界预检通过",
				Detail: fmt.Sprintf("预估需求 %.1f GB（权重 %.1f + KV %.1f + 15%% 余量）/ 总 HBM %.1f GB（利用率 %.1f%%）。",
					res.RequiredVRAMGB, res.EstimatedWeightGB, res.EstimatedKVGB, res.TotalHBMGB, res.HBMUtilizationPct),
			}
		}
	} else {
		res.HBMCheck = model.L1CheckItem{
			Status: "WARN",
			Title:  "HBM 显存估算信息不完整",
			Detail: "未命中完整的设备 HBM 容量或模型参数量，无法精确校验下界。",
			Action: "请在设备档案库确认目标设备 HBM 容量并补充模型参数量。",
		}
	}

	// 3. Theoretical Roofline Decode bandwidth lower-bound TPOT (ms/token)
	if targetCard != nil && targetCard.HBMBandwidthGBs > 0 && targetModel != nil {
		activeB := targetModel.ActiveParamsB
		if activeB <= 0 {
			activeB = targetModel.TotalParamsB
		}
		if activeB > 0 {
			// Optimistic aggregate Decode bandwidth across up to 8 cards (single decode node/replica)
			effCards := float64(totalCards)
			if effCards > 8 {
				effCards = 8
			}
			activeBytesGB := activeB * bytesPerParam
			theoTPOT := activeBytesGB / (targetCard.HBMBandwidthGBs * effCards) * 1000.0
			res.TheoreticalTPOTMS = math.Round(theoTPOT*100) / 100
		}
	}

	// 4. Precision compatibility check
	if targetCard != nil && effectiveQuant != "" {
		if !cardSupportsPrecision(targetCard, effectiveQuant) {
			res.PrecisionCheck = model.L1CheckItem{
				Status: "BLOCKED",
				Title:  "推理精度兼容校验拦截",
				Detail: fmt.Sprintf("设备「%s」不支持目标精度/量化 %s（支持列表：%s）。",
					targetCard.CardName, effectiveQuant, strings.Join(targetCard.SupportedPrecisions, ", ")),
				Action: fmt.Sprintf("请改选该设备支持的量化权重（如 %s），或切换支持原生 FP8/MXFP4 的昇腾 A5 设备。", strings.Join(targetCard.SupportedPrecisions, "/")),
			}
		} else {
			res.PrecisionCheck = model.L1CheckItem{
				Status: "PASS",
				Title:  "推理精度兼容校验通过",
				Detail: fmt.Sprintf("目标精度 %s 在设备「%s」支持能力范围内（%s）。",
					effectiveQuant, targetCard.CardName, strings.Join(targetCard.SupportedPrecisions, ", ")),
			}
		}
	} else {
		res.PrecisionCheck = model.L1CheckItem{
			Status: "PASS",
			Title:  "推理精度自动适配",
			Detail: "未指定强制精度，系统已按目标设备支持能力匹配最优基线量化格式。",
		}
	}

	// 5. Simulation adaptation / operator profile check
	if targetCard != nil && !targetCard.HasOperatorProfile {
		res.OperatorProfileCheck = model.L1CheckItem{
			Status: "BLOCKED",
			Title:  "未完成仿真适配（触发阻断）",
			Detail: fmt.Sprintf("设备「%s」尚未完成仿真适配，已自动阻断精准性能仿真。", targetCard.CardName),
			Action: "请前往设备档案库「仿真适配」勾选支持性能仿真并填写仿真平台硬件名称，或改选已适配的昇腾主力设备。",
		}
	}

	// Overall status aggregation
	statuses := []string{res.HBMCheck.Status, res.PrecisionCheck.Status, res.OperatorProfileCheck.Status}
	for _, st := range statuses {
		if st == "BLOCKED" {
			res.OverallStatus = "BLOCKED"
			break
		}
		if st == "WARN" {
			res.OverallStatus = "WARN"
		}
	}
	return res
}

func round1(v float64) float64 {
	return math.Round(v*10) / 10
}

func analyzeGapsAndHints(req model.RecommendRequest, b model.ScenarioBaseline, targetModel *model.ModelSpec, targetCard *model.AICardProfile, reqTotalCards, reqNodes int) ([]model.GapItem, []string, bool) {
	var gaps []model.GapItem
	var hints []string
	l1Blocked := false

	// L1 Check 1: Operator Profile Escalation Path
	if targetCard != nil && !targetCard.HasOperatorProfile {
		l1Blocked = true
		gaps = append(gaps, model.GapItem{
			Dimension:   "operator_profile",
			Severity:    "critical",
			Requested:   fmt.Sprintf("%s (算子画像未建)", targetCard.CardName),
			BaselineVal: "需具备算子画像 (has_operator_profile=true)",
			Impact:      fmt.Sprintf("设备「%s」尚未完成算子画像建模，已自动阻断性能仿真。", targetCard.CardName),
			Action:      "触发 Escalation Path：请先补齐该设备算子画像（has_operator_profile=true）后再执行精准仿真，或改选已建画像的昇腾主力设备。",
		})
	}

	// L1 Check 2: HBM lower-bound capacity check (card.hbm_capacity_gb * total_cards)
	if targetCard != nil && reqTotalCards > 0 {
		totalHBM := targetCard.HBMCapacityGB * float64(reqTotalCards)
		minVRAM := 0.0
		targetQuant := req.Quantization
		if targetQuant == "" {
			targetQuant = b.Quantization
		}
		if targetModel != nil {
			for _, v := range targetModel.Variants {
				if v.MinVRAMGB > 0 {
					if targetQuant != "" && strings.Contains(strings.ToUpper(v.QuantFormat), strings.ToUpper(targetQuant)) {
						minVRAM = v.MinVRAMGB
						break
					}
					if minVRAM == 0 || v.MinVRAMGB < minVRAM {
						minVRAM = v.MinVRAMGB
					}
				}
			}
		}
		if minVRAM == 0 && b.HBMPeakGB > 0 && b.TotalNPUs > 0 {
			minVRAM = b.HBMPeakGB * float64(b.TotalNPUs) * 0.85
		}
		if minVRAM > 0 && totalHBM < minVRAM {
			l1Blocked = true
			gaps = append(gaps, model.GapItem{
				Dimension:   "l1_hbm",
				Severity:    "critical",
				Requested:   fmt.Sprintf("%s × %d卡 = %.0f GB HBM", targetCard.CardName, reqTotalCards, totalHBM),
				BaselineVal: fmt.Sprintf("模型最低显存下界 ≈ %.0f GB", minVRAM),
				Impact:      fmt.Sprintf("L1 显存下界预检未通过：总 HBM 显存 (%.0f GB) 小于模型部署所需最低显存 (%.0f GB)，将直接触发 OOM。", totalHBM, minVRAM),
				Action:      "请增加卡数/节点数，或切换更低比特量化权重（如 W4A8 / MXFP4），或启用 Engram CPU Offload。",
			})
		}
	}

	// L1 Check 3: Precision compatibility check (target.precision ∈ supported_precisions ∪ non-nil Dense peaks)
	if targetCard != nil {
		targetQuant := req.Quantization
		if targetQuant == "" {
			targetQuant = b.Quantization
		}
		if targetQuant != "" && !cardSupportsPrecision(targetCard, targetQuant) {
			l1Blocked = true
			gaps = append(gaps, model.GapItem{
				Dimension:   "precision",
				Severity:    "critical",
				Requested:   fmt.Sprintf("精度 %s @ %s", targetQuant, targetCard.CardName),
				BaselineVal: fmt.Sprintf("支持精度[%s]", strings.Join(targetCard.SupportedPrecisions, ",")),
				Impact:      fmt.Sprintf("L1 精度兼容校验拦截：设备「%s」不支持 %s 计算精度或量化格式。", targetCard.CardName, targetQuant),
				Action:      "请切换至该设备支持的推理精度/量化权重制品（如 W4A8/W8A8），或更换支持原生 FP8/MXFP4 的昇腾设备。",
			})
		}
	}

	reqChipStr := req.ChipModel
	if reqChipStr == "" && targetCard != nil {
		reqChipStr = targetCard.ChipModel
	}
	reqChip := normalizeChip(reqChipStr)
	blChip := normalizeChip(b.ChipModel)
	if reqChip != "" && reqChip != blChip {
		sev := "warning"
		impact := "芯片型号存在差异，需校验算子库与量化权重格式兼容性。"
		action := fmt.Sprintf("确认 %s 对应 CANN 版本与镜像标签，并重新执行烟测与精度回归。", reqChipStr)
		if chipSeries(reqChipStr) == chipSeries(b.ChipModel) {
			sev = "info"
			impact = fmt.Sprintf("同属 %s 代际架构（%s ↔ %s），核心镜像、FP8/MXFP4 算子与 PD 分离拓扑高度兼容。", chipSeries(reqChipStr), reqChipStr, b.ChipModel)
			action = "核验实际卡型 Cube Core 数量（36 vs 28 Core）与节点形态（Atlas 850 用 deep_gemm_mega_moe，SuperPoD 可用 deep_gemm_mega_moe_opt）。"
		}
		gaps = append(gaps, model.GapItem{
			Dimension:   "hardware",
			Severity:    sev,
			Requested:   reqChipStr,
			BaselineVal: b.ChipModel,
			Impact:      impact,
			Action:      action,
		})
	}

	if reqTotalCards > 0 && (reqTotalCards != b.TotalNPUs || (reqNodes > 0 && reqNodes != b.NodeCount)) {
		gaps = append(gaps, model.GapItem{
			Dimension:   "scale",
			Severity:    "warning",
			Requested:   fmt.Sprintf("%d节点 / %d卡", reqNodes, reqTotalCards),
			BaselineVal: fmt.Sprintf("%d节点 / %d卡", b.NodeCount, b.TotalNPUs),
			Impact:      "资源配额与历史基线不一致，需重新规划 DP/TP/EP 或 P:D 节点配比。",
			Action:      "优先按整数倍扩缩 DP 副本数或调整 Prefill/Decode 节点比例，保持单 Rank 显存余量 >= 15%。",
		})
	}

	if req.InputLen > 0 && b.InputLenAvg > 0 && float64(req.InputLen) > float64(b.InputLenAvg)*1.35 {
		gaps = append(gaps, model.GapItem{
			Dimension:   "workload",
			Severity:    "warning",
			Requested:   fmt.Sprintf("Input %d / Output %d", req.InputLen, req.OutputLen),
			BaselineVal: fmt.Sprintf("Input %d / Output %d", b.InputLenAvg, b.OutputLenAvg),
			Impact:      "目标输入长度显著大于历史基线，Prefill 计算量与 KV Cache 峰值显存将上升，TTFT 存在抬升风险。",
			Action:      "已自动在生成配方中上调 --max-model-len，建议开启 Chunked Prefill (8192) 与 Memcache/Prefix Cache 池化。",
		})
		hints = append(hints, "长文本场景建议开启 --enable-prefix-caching 及 Memcache DRAM/SSD 外部 KV 池以显著压低重复前缀 TTFT。")
	}

	if req.TargetTTFTMS > 0 && b.TTFTP90MS > req.TargetTTFTMS {
		sev := "warning"
		if b.TTFTP90MS > req.TargetTTFTMS*1.35 {
			sev = "critical"
		}
		gaps = append(gaps, model.GapItem{
			Dimension:   "sla",
			Severity:    sev,
			Requested:   fmt.Sprintf("TTFT < %.0f ms", req.TargetTTFTMS),
			BaselineVal: fmt.Sprintf("实测 P90 %.0f ms (Avg %.0f ms)", b.TTFTP90MS, b.TTFTAvgMS),
			Impact:      "历史基线 P90 TTFT 高于本次目标阈值，直接复用可能在高并发长输入下触发 TTFT 违约。",
			Action:      "建议：1) 采用 PD 分离架构并增加 Prefill 节点/DP 并发；2) 启用 Prefix Caching + Memcache KV 池；3) 确认开启 VLLM_USE_FASTOKENS=1 与 Chunked Prefill。",
		})
		hints = append(hints, "降 TTFT 关键手段：开启 PD 分离避免 Decode 阻塞 Prefill、调优 --long-prefill-token-threshold=8192、启用 Prefix Cache。")
	}

	if req.TargetTPOTMS > 0 && b.TPOTP90MS > req.TargetTPOTMS {
		sev := "warning"
		if b.TPOTP90MS > req.TargetTPOTMS*1.35 {
			sev = "critical"
		}
		gaps = append(gaps, model.GapItem{
			Dimension:   "sla",
			Severity:    sev,
			Requested:   fmt.Sprintf("TPOT < %.1f ms", req.TargetTPOTMS),
			BaselineVal: fmt.Sprintf("实测 P90 %.1f ms (Avg %.1f ms)", b.TPOTP90MS, b.TPOTAvgMS),
			Impact:      "历史基线 P90 TPOT 高于目标阈值，单流解码速度需进一步优化。",
			Action:      "建议：1) 开启投机解码（DSpark/MTP，5-token draft）；2) Decode 侧压低 --max-num-seqs 控制单步 Batch 规模；3) 开启 ACLGraph 全图捕获与 deep_gemm_mega_moe_opt。",
		})
		hints = append(hints, "降 TPOT 关键手段：开启 DSpark/MTP 投机解码、Decode 侧启用 ACLGraph/FULL_DECODE_ONLY、限制并发 Batch 规模并启用 EPLB 负载均衡。")
	}

	if req.EngineName != "" && !strings.EqualFold(req.EngineName, b.EngineName) {
		gaps = append(gaps, model.GapItem{
			Dimension:   "engine",
			Severity:    "info",
			Requested:   req.EngineName,
			BaselineVal: b.EngineName,
			Impact:      "用户偏好引擎与历史基线引擎不同，CLI 参数名与配置文件格式需对应转换。",
			Action:      fmt.Sprintf("当前配方基于已验证的 %s (%s) 生成，如需切换至 %s 请参照对应引擎映射表二次验证。", b.EngineName, b.EngineVersion, req.EngineName),
		})
	}

	if targetModel != nil && targetModel.HasVisionTower && !req.MultimodalEnabled {
		hints = append(hints, "若业务为纯文本场景，建议添加 --language-model-only 裁剪 ViT 视觉塔，可释放显存给 KV Cache 并降低 TTFT。")
	}
	if len(hints) == 0 {
		hints = append(hints, "当前匹配基线与目标场景高度贴合，建议直接使用交付包部署并运行 06_verify_sla_benchmark.sh 完成验收。")
	}
	return gaps, hints, l1Blocked
}
