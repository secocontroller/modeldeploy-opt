package engine

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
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

// asymDecay applies an asymmetric exponential penalty on ratio (> 0).
// When safe == true, decay uses lambdaSafe (mild); otherwise lambdaRisk (steep).
func asymDecay(ratio, lambdaSafe, lambdaRisk float64) float64 {
	if ratio <= 0 {
		return 0
	}
	dist := math.Abs(math.Log2(ratio))
	if ratio <= 1.0 {
		return math.Exp(-lambdaSafe * dist)
	}
	return math.Exp(-lambdaRisk * dist)
}

func resolveBaselineCard(b model.ScenarioBaseline, cardByID map[int64]model.AICardProfile, cards []model.AICardProfile) *model.AICardProfile {
	if b.CardID != nil && *b.CardID > 0 {
		if c, ok := cardByID[*b.CardID]; ok {
			cc := c
			return &cc
		}
	}
	qName := normalizeChip(b.CardName)
	qChip := normalizeChip(b.ChipModel)
	for i := range cards {
		if qName != "" && normalizeChip(cards[i].CardName) == qName {
			return &cards[i]
		}
	}
	for i := range cards {
		if qChip != "" && normalizeChip(cards[i].ChipModel) == qChip {
			return &cards[i]
		}
	}
	return nil
}

func effectiveCardTFLOPS(card *model.AICardProfile, quant string) float64 {
	if card == nil {
		return 0
	}
	q := strings.ToUpper(strings.TrimSpace(quant))
	switch {
	case (strings.Contains(q, "MXFP4") || strings.Contains(q, "W4")) && card.MXFP4TFLOPS != nil && *card.MXFP4TFLOPS > 0:
		return *card.MXFP4TFLOPS
	case (strings.Contains(q, "FP8") || strings.Contains(q, "MXFP8")) && card.FP8TFLOPS != nil && *card.FP8TFLOPS > 0:
		return *card.FP8TFLOPS
	case (strings.Contains(q, "INT8") || strings.Contains(q, "W8")) && card.INT8TOPS != nil && *card.INT8TOPS > 0:
		return *card.INT8TOPS
	case card.FP16BF16TFLOPS != nil && *card.FP16BF16TFLOPS > 0:
		return *card.FP16BF16TFLOPS
	case card.FP8TFLOPS != nil && *card.FP8TFLOPS > 0:
		return *card.FP8TFLOPS
	default:
		return 0
	}
}

func sameHardwareSKU(reqCard, blCard *model.AICardProfile, reqChip, blChip string) bool {
	if reqCard != nil && blCard != nil {
		if reqCard.ID > 0 && blCard.ID > 0 && reqCard.ID == blCard.ID {
			return true
		}
		sameHBM := math.Abs(reqCard.HBMCapacityGB-blCard.HBMCapacityGB) < 1.0
		sameCube := (reqCard.CubeCoreCount == nil && blCard.CubeCoreCount == nil) ||
			(reqCard.CubeCoreCount != nil && blCard.CubeCoreCount != nil && *reqCard.CubeCoreCount == *blCard.CubeCoreCount)
		return normalizeChip(reqCard.ChipModel) == normalizeChip(blCard.ChipModel) && sameHBM && sameCube
	}
	return reqChip != "" && reqChip == blChip
}

func estimateBaselinePhysicalBlock(req model.RecommendRequest, b model.ScenarioBaseline, targetModel *model.ModelSpec, targetCard *model.AICardProfile, reqTotalCards int) bool {
	if targetCard == nil || reqTotalCards <= 0 {
		return false
	}
	targetQuant := strings.TrimSpace(req.Quantization)
	if targetQuant == "" {
		targetQuant = b.Quantization
	}
	if targetQuant != "" && !cardSupportsPrecision(targetCard, targetQuant) {
		return true
	}
	totalHBM := targetCard.HBMCapacityGB * float64(reqTotalCards)
	minVRAM := 0.0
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
		if minVRAM == 0 && targetModel.TotalParamsB > 0 {
			weightGB := targetModel.TotalParamsB * quantBytesPerParam(targetQuant)
			inLen := req.InputLen
			if inLen <= 0 {
				inLen = b.InputLenAvg
			}
			outLen := req.OutputLen
			if outLen <= 0 {
				outLen = b.OutputLenAvg
			}
			conc := req.Concurrency
			if conc <= 0 {
				conc = b.Concurrency
			}
			kvScale := 1.0
			kvD := strings.ToLower(b.KVCacheDtype)
			if strings.Contains(kvD, "fp8") || strings.Contains(kvD, "int8") {
				kvScale = 0.55
			}
			kvGB := float64(targetModel.KVBytesPerToken) * float64(inLen+outLen) * float64(conc) * kvScale / 1e9
			minVRAM = (weightGB + kvGB) * 1.15
		}
	}
	if minVRAM == 0 && b.HBMPeakGB > 0 && b.TotalNPUs > 0 {
		minVRAM = b.HBMPeakGB * float64(b.TotalNPUs) * 0.85
	}
	return minVRAM > 0 && totalHBM < minVRAM
}

func estimateScaledSLA(req model.RecommendRequest, b model.ScenarioBaseline, reqCard, blCard *model.AICardProfile, reqTotalCards int) (float64, float64) {
	estTTFT := b.TTFTP90MS
	estTPOT := b.TPOTP90MS
	if estTTFT > 0 {
		inRatio := 1.0
		if req.InputLen > 0 && b.InputLenAvg > 0 {
			inRatio = math.Pow(float64(req.InputLen)/float64(b.InputLenAvg), 1.05)
		}
		flopsRatio := 1.0
		rFlops := effectiveCardTFLOPS(reqCard, b.Quantization)
		bFlops := effectiveCardTFLOPS(blCard, b.Quantization)
		if rFlops > 0 && bFlops > 0 {
			flopsRatio = bFlops / rFlops
		}
		cacheFactor := 1.0
		if req.PrefixCacheHitRatio > 0 && b.PrefixCacheHitRatio > 0 {
			rEff := math.Max(0.2, 1.0-0.65*req.PrefixCacheHitRatio)
			bEff := math.Max(0.2, 1.0-0.65*b.PrefixCacheHitRatio)
			cacheFactor = rEff / bEff
		}
		rCards := math.Max(1, float64(reqTotalCards))
		bCards := math.Max(1, float64(b.TotalNPUs))
		scaleFactor := 1.0
		if reqTotalCards > 0 && b.TotalNPUs > 0 {
			scaleFactor = math.Pow(bCards/rCards, 0.85)
		}
		estTTFT = estTTFT * inRatio * flopsRatio * cacheFactor * scaleFactor
	}
	if estTPOT > 0 {
		bwRatio := 1.0
		if reqCard != nil && blCard != nil && reqCard.HBMBandwidthGBs > 0 && blCard.HBMBandwidthGBs > 0 {
			bwRatio = blCard.HBMBandwidthGBs / reqCard.HBMBandwidthGBs
		}
		concRatio := 1.0
		if req.Concurrency > 0 && b.Concurrency > 0 {
			rCards := math.Max(1, float64(reqTotalCards))
			bCards := math.Max(1, float64(b.TotalNPUs))
			rPerCard := float64(req.Concurrency) / rCards
			bPerCard := float64(b.Concurrency) / bCards
			if bPerCard > 0 {
				concRatio = math.Pow(rPerCard/bPerCard, 0.30)
			}
		}
		estTPOT = estTPOT * bwRatio * concRatio
	}
	return estTTFT, estTPOT
}

func tierRank(t string) int {
	switch t {
	case "T0":
		return 0
	case "T1":
		return 1
	default:
		return 2
	}
}

func maturityRank(m string) int {
	switch m {
	case "Verified-Prod":
		return 0
	case "Verified-Lab":
		return 1
	default:
		return 2
	}
}

// MatchBaselines ranks historical scenario baselines using first-principles hard gates
// (same model + same hardware architecture), strict T0/T1/T2 bucketing, asymmetric
// workload/hardware coverage scoring, and Roofline-scaled SLA estimation.
func MatchBaselines(req model.RecommendRequest, models []model.ModelSpec, baselines []model.ScenarioBaseline, cards []model.AICardProfile) ([]model.MatchCandidate, *model.ModelSpec, string, bool) {
	targetModel, matchNote := ResolveTargetModel(req, models)
	targetCard := ResolveTargetCard(req, cards)
	cardByID := make(map[int64]model.AICardProfile, len(cards))
	for _, c := range cards {
		cardByID[c.ID] = c
	}

	// Mandatory Hard Gate 1: Target model must match an existing model profile.
	if targetModel == nil {
		if matchNote != "" {
			matchNote += "；"
		}
		matchNote += "未命中强制准入条件（模型相同），已停止匹配。请在模型档案库录入该模型并补齐对应基线后再寻优。"
		return []model.MatchCandidate{}, nil, matchNote, false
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
	reqPerNode := 0
	if req.DeployHardwareConfig != nil {
		if req.DeployHardwareConfig.TotalCards > 0 {
			reqTotalCards = req.DeployHardwareConfig.TotalCards
		}
		if req.DeployHardwareConfig.Nodes > 0 {
			reqNodes = req.DeployHardwareConfig.Nodes
		}
		if req.DeployHardwareConfig.CardsPerNode > 0 {
			reqPerNode = req.DeployHardwareConfig.CardsPerNode
		}
	}
	if reqPerNode <= 0 && reqNodes > 0 && reqTotalCards > 0 {
		reqPerNode = reqTotalCards / reqNodes
	}

	reqBT := normalizeBusinessType(req.BusinessType)
	var candidates []model.MatchCandidate
	sameModelCount := 0
	sameBusinessCount := 0
	for _, b := range baselines {
		// Mandatory Hard Gate 0: Exact same business type (text_gen / image_gen / audio_interactive / video_gen).
		blBT := normalizeBusinessType(b.BusinessType)
		if reqBT != blBT {
			continue
		}
		sameBusinessCount++

		// Mandatory Hard Gate 1: Exact same model.
		if b.ModelID != targetModel.ID {
			continue
		}
		sameModelCount++

		blCard := resolveBaselineCard(b, cardByID, cards)
		blChip := normalizeChip(b.ChipModel)
		blSeries := chipSeries(b.ChipModel)
		if blCard != nil && blCard.ArchGeneration != "" {
			blSeries = chipSeries(blCard.ArchGeneration + " " + blCard.ChipModel)
		}

		// Mandatory Hard Gate 2: Exact same hardware architecture generation (A2/A3/A5).
		if reqSeries != "" && reqSeries != "OTHER" && blSeries != "" && blSeries != "OTHER" && reqSeries != blSeries {
			continue
		}

		// 1. Model dimension (guaranteed exact after Hard Gate 1 -> 30)
		modelScore := 30.0

		// 2. Hardware SKU & physical affinity (max 20)
		skuExact := sameHardwareSKU(targetCard, blCard, reqChip, blChip)
		hwScore := 20.0
		if !skuExact {
			if targetCard != nil && blCard != nil && blCard.HBMCapacityGB > 0 {
				hbmFactor := asymDecay(blCard.HBMCapacityGB/targetCard.HBMCapacityGB, 0.25, 0.85)
				rFlops := effectiveCardTFLOPS(targetCard, b.Quantization)
				bFlops := effectiveCardTFLOPS(blCard, b.Quantization)
				flopsFactor := 1.0
				if rFlops > 0 && bFlops > 0 {
					flopsFactor = asymDecay(bFlops/rFlops, 0.20, 0.70)
				}
				hwScore = 10.0 + 9.0*(0.6*hbmFactor+0.4*flopsFactor)
				if reqChip != blChip {
					hwScore -= 1.5
				}
				hwScore = math.Max(6.0, math.Min(19.0, hwScore))
			} else if reqChip != "" && reqChip == blChip {
				hwScore = 18.0
			} else {
				hwScore = 14.0
			}
		}

		// 3. Scale & Topology (max 15, asymmetric coverage)
		blPerNode := b.NPUsPerNode
		if blPerNode <= 0 && b.NodeCount > 0 && b.TotalNPUs > 0 {
			blPerNode = b.TotalNPUs / b.NodeCount
		}
		quotaExact := true
		scaleScore := 15.0
		if reqTotalCards > 0 {
			nodesMatch := reqNodes == 0 || b.NodeCount == reqNodes
			perNodeMatch := reqPerNode == 0 || blPerNode == reqPerNode
			if b.TotalNPUs == reqTotalCards && nodesMatch && perNodeMatch {
				scaleScore = 15.0
				quotaExact = true
			} else {
				quotaExact = false
				if b.TotalNPUs == reqTotalCards {
					scaleScore = 12.5
				} else {
					// safe if target >= baseline (scale-up); risky if target < baseline (deficit)
					scaleScore = 15.0 * asymDecay(float64(b.TotalNPUs)/math.Max(1, float64(reqTotalCards)), 0.22, 0.75)
				}
			}
		}

		// 4. Workload coverage & similarity (max 15) + 5. SLA check (max 15)
		var workloadScore, slaScore float64
		var workloadCovered, directSLAPass bool
		var ttftFeasible, tpotFeasible, qpsFeasible bool
		var ttftTight, tpotTight, qpsTight bool

		if reqBT == "text_gen" {
			// text_gen: In 8 + Out 4 + Prefix/Topo 2 + Multimodal 1; concurrency excluded from matching
			inCovered := true
			outCovered := true
			mmCovered := true
			inScore, outScore, prefixScore, mmScore := 8.0, 4.0, 2.0, 1.0
			if req.InputLen > 0 && b.InputLenAvg > 0 {
				ratio := float64(req.InputLen) / float64(b.InputLenAvg)
				inScore = 8.0 * asymDecay(ratio, 0.18, 0.85)
				inCovered = ratio <= 1.10
			}
			if req.OutputLen > 0 && b.OutputLenAvg > 0 {
				ratio := float64(req.OutputLen) / float64(b.OutputLenAvg)
				outScore = 4.0 * asymDecay(ratio, 0.18, 0.80)
				outCovered = ratio <= 1.10
			}
			if req.PrefixCacheHitRatio >= 0.4 {
				if strings.Contains(strings.ToLower(b.DeployMode), "memcache") {
					prefixScore = 2.0
				} else if strings.Contains(strings.ToLower(b.DeployMode), "pd-") {
					prefixScore = 1.4
				} else {
					prefixScore = 1.0
				}
			}
			if req.MultimodalEnabled && !b.MultimodalEnabled {
				mmScore = 0.0
				mmCovered = false
			}
			workloadScore = inScore + outScore + prefixScore + mmScore
			workloadCovered = inCovered && outCovered && mmCovered

			// SLA check (max 15: TTFT + TPOT, plus optional QPS capacity constraint when req.TargetQPS > 0)
			directSLAPass = true
			if req.TargetTTFTMS > 0 && b.TTFTP90MS > 0 && b.TTFTP90MS > req.TargetTTFTMS {
				directSLAPass = false
			}
			if req.TargetTPOTMS > 0 && b.TPOTP90MS > 0 && b.TPOTP90MS > req.TargetTPOTMS {
				directSLAPass = false
			}
			evalQPS := 0.0
			if b.TotalThroughputTPS > 0 && b.OutputLenAvg > 0 {
				evalQPS = b.TotalThroughputTPS / float64(b.OutputLenAvg)
				if reqTotalCards > 0 && b.TotalNPUs > 0 && reqTotalCards != b.TotalNPUs {
					evalQPS = evalQPS * (float64(reqTotalCards) / float64(b.TotalNPUs))
				}
			}
			evalTTFT, evalTPOT := b.TTFTP90MS, b.TPOTP90MS
			if !(skuExact && quotaExact && workloadCovered) {
				evalTTFT, evalTPOT = estimateScaledSLA(req, b, targetCard, blCard, reqTotalCards)
			}

			ttftWeight, tpotWeight, qpsWeight := 7.5, 7.5, 0.0
			if req.TargetQPS > 0 {
				ttftWeight, tpotWeight, qpsWeight = 5.0, 5.0, 5.0
			}
			ttftScore, tpotScore, qpsScore := ttftWeight, tpotWeight, qpsWeight
			ttftFeasible, tpotFeasible, qpsFeasible = true, true, true
			if req.TargetTTFTMS > 0 && evalTTFT > 0 {
				if evalTTFT <= req.TargetTTFTMS {
					ttftScore = ttftWeight
				} else if evalTTFT <= req.TargetTTFTMS*1.35 {
					ratio := (evalTTFT - req.TargetTTFTMS) / (req.TargetTTFTMS * 0.35)
					ttftScore = ttftWeight - (ttftWeight*0.47)*ratio
					ttftTight = true
				} else {
					ttftScore = ttftWeight * 0.25
					ttftFeasible = false
				}
			}
			if req.TargetTPOTMS > 0 && evalTPOT > 0 {
				if evalTPOT <= req.TargetTPOTMS {
					tpotScore = tpotWeight
				} else if evalTPOT <= req.TargetTPOTMS*1.35 {
					ratio := (evalTPOT - req.TargetTPOTMS) / (req.TargetTPOTMS * 0.35)
					tpotScore = tpotWeight - (tpotWeight*0.47)*ratio
					tpotTight = true
				} else {
					tpotScore = tpotWeight * 0.25
					tpotFeasible = false
				}
			}
			if req.TargetQPS > 0 && evalQPS > 0 {
				if evalQPS >= req.TargetQPS {
					qpsScore = qpsWeight
				} else {
					directSLAPass = false
					if evalQPS >= req.TargetQPS*0.75 {
						ratio := (req.TargetQPS - evalQPS) / (req.TargetQPS * 0.25)
						qpsScore = qpsWeight - (qpsWeight*0.47)*ratio
						qpsTight = true
					} else {
						qpsScore = qpsWeight * 0.25
						qpsFeasible = false
					}
				}
			}
			slaScore = ttftScore + tpotScore + qpsScore
		} else {
			workloadScore, workloadCovered = scoreBusinessWorkload(reqBT, req.WorkloadProfile, b.WorkloadProfile)
			slaScore, directSLAPass, ttftFeasible, ttftTight = scoreBusinessSLA(reqBT, req.SLATargets, b.SLAAchieved, reqTotalCards, b.TotalNPUs)
			tpotFeasible, qpsFeasible = true, true
		}

		// 6. Software preferences & maturity (max 5)
		engineMatch := req.EngineName == "" || strings.EqualFold(req.EngineName, b.EngineName)
		engineVerMatch := strings.TrimSpace(req.EngineVersion) == "" || strings.EqualFold(strings.TrimSpace(req.EngineVersion), strings.TrimSpace(b.EngineVersion))
		deployModeMatch := req.DeployMode == "" || strings.EqualFold(req.DeployMode, b.DeployMode)
		proxyMatch := true
		if strings.TrimSpace(req.ProxyMode) != "" && len(b.ProfileJSON) > 0 {
			var pMeta struct {
				Practice struct {
					ProxyMode string `json:"proxy_mode"`
				} `json:"practice"`
			}
			if json.Unmarshal(b.ProfileJSON, &pMeta) == nil {
				bmProxy := strings.ToLower(strings.TrimSpace(pMeta.Practice.ProxyMode))
				if bmProxy == "" {
					bmProxy = "bundled"
				}
				proxyMatch = strings.EqualFold(bmProxy, strings.TrimSpace(req.ProxyMode))
			}
		}

		prefScore := 0.0
		if engineMatch && engineVerMatch {
			prefScore += 2.0
		} else if engineMatch {
			prefScore += 1.0
		}
		if deployModeMatch && proxyMatch {
			prefScore += 1.0
		} else if deployModeMatch {
			prefScore += 0.5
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
		engineMismatch := req.EngineName != "" && !engineMatch
		if engineMismatch {
			// Explicit heavy penalty (-18.0, plus -2.0 lost in prefScore = -20.0 total),
			// strictly larger than hardware SKU mismatch penalty (max -14.0).
			total = math.Round((total-18.0)*10) / 10
			if total < 0 {
				total = 0
			}
		}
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

		gaps, hints, l1Blocked := analyzeGapsAndHints(req, b, targetModel, targetCard, blCard, reqTotalCards, reqNodes)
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

		// Strict T0 / T1 / T2 bucketing (all already passed Hard Gates: same model + same architecture)
		isT0 := skuExact && quotaExact && workloadCovered && directSLAPass &&
			engineMatch && engineVerMatch && proxyMatch &&
			!isCustSpec && b.Maturity != "Draft" && !l1Blocked

		// Guarantee exact clean score for T0 direct reuse when fully matched
		if isT0 && (reqBT != "text_gen" || (req.InputLen == b.InputLenAvg && req.OutputLen == b.OutputLenAvg)) &&
			(req.DeployMode == "" || deployModeMatch) && b.Maturity == "Verified-Prod" {
			total = 100.0
		}

		matchTier := "T1"
		grade := "High"
		feasibility := "LIKELY_PASS"
		switch {
		case isT0:
			matchTier = "T0"
			grade = "Exact"
			feasibility = "LIKELY_PASS"
		case l1Blocked || b.Maturity == "Draft" || !ttftFeasible || !tpotFeasible || !qpsFeasible:
			matchTier = "T2"
			grade = "Reference"
			feasibility = "AT_RISK"
		case engineMismatch:
			matchTier = "T2"
			grade = "Reference"
			if ttftTight || tpotTight || qpsTight {
				feasibility = "NEEDS_TUNING"
			} else {
				feasibility = "LIKELY_PASS"
			}
		default:
			matchTier = "T1"
			if total >= 78 {
				grade = "High"
			} else {
				grade = "Medium"
			}
			if ttftTight || tpotTight || qpsTight {
				feasibility = "NEEDS_TUNING"
			} else {
				feasibility = "LIKELY_PASS"
			}
		}

		candidates = append(candidates, model.MatchCandidate{
			Baseline:   b,
			TotalScore: total,
			MatchTier:  matchTier,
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

	if len(candidates) == 0 {
		if matchNote != "" {
			matchNote += "；"
		}
		if sameBusinessCount == 0 && reqBT != "text_gen" {
			matchNote += fmt.Sprintf("未命中强制准入条件：基线库暂无「%s」业务类型的历史基线。请先在场景基线库录入对应业务类型的实测基线。", businessTypeLabelZH(reqBT))
		} else if sameModelCount == 0 {
			matchNote += fmt.Sprintf("未命中强制准入条件：基线库暂无「%s」历史基线（同模型与同业务类型约束）。若模型与设备均支持仿真，可启动仿真寻优或提交 FDE 适配。", targetModel.Name)
		} else {
			matchNote += fmt.Sprintf("未命中强制准入条件：「%s」暂无 %s 架构代际的历史基线（同硬件架构约束）。若模型与设备均支持仿真，可启动仿真寻优或提交 FDE 适配。", targetModel.Name, reqSeries)
		}
		return []model.MatchCandidate{}, targetModel, matchNote, false
	}

	// Strict tier-first sorting: T0 > T1 > T2; never allow a lower tier to outrank a higher tier.
	sort.Slice(candidates, func(i, j int) bool {
		ti, tj := tierRank(candidates[i].MatchTier), tierRank(candidates[j].MatchTier)
		if ti != tj {
			return ti < tj
		}
		if candidates[i].MatchTier == "T0" {
			mi, mj := maturityRank(candidates[i].Baseline.Maturity), maturityRank(candidates[j].Baseline.Maturity)
			if mi != mj {
				return mi < mj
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

	return candidates, targetModel, matchNote, false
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

func analyzeGapsAndHints(req model.RecommendRequest, b model.ScenarioBaseline, targetModel *model.ModelSpec, targetCard *model.AICardProfile, blCard *model.AICardProfile, reqTotalCards, reqNodes int) ([]model.GapItem, []string, bool) {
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
	if !sameHardwareSKU(targetCard, blCard, reqChip, blChip) {
		sev := "warning"
		reqLabel := reqChipStr
		blLabel := b.ChipModel
		if targetCard != nil && targetCard.CardName != "" {
			reqLabel = targetCard.CardName
		}
		if blCard != nil && blCard.CardName != "" {
			blLabel = blCard.CardName
		}
		impact := "芯片型号或显存/核数档位存在差异，需校验算子库与量化权重格式兼容性。"
		action := fmt.Sprintf("确认 %s 对应 CANN 版本与镜像标签，并重新执行烟测与精度回归。", reqLabel)
		if chipSeries(reqChipStr) == chipSeries(b.ChipModel) {
			sev = "info"
			impact = fmt.Sprintf("同属 %s 代际架构（%s ↔ %s），但型号或 SKU 档位不同（显存/算力/Cube核数）。", chipSeries(reqChipStr), reqLabel, blLabel)
			action = "核验实际卡型 Cube Core 数量与显存容量，必要时通过仿真寻优重新确定并行与 batch 参数。"
		}
		gaps = append(gaps, model.GapItem{
			Dimension:   "hardware",
			Severity:    sev,
			Requested:   reqLabel,
			BaselineVal: blLabel,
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

	reqBT := normalizeBusinessType(req.BusinessType)
	if reqBT == "text_gen" {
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

		if req.TargetQPS > 0 && b.TotalThroughputTPS > 0 && b.OutputLenAvg > 0 {
			estQPS := b.TotalThroughputTPS / float64(b.OutputLenAvg)
			if reqTotalCards > 0 && b.TotalNPUs > 0 && reqTotalCards != b.TotalNPUs {
				estQPS = estQPS * (float64(reqTotalCards) / float64(b.TotalNPUs))
			}
			if estQPS < req.TargetQPS {
				sev := "warning"
				if estQPS < req.TargetQPS*0.75 {
					sev = "critical"
				}
				gaps = append(gaps, model.GapItem{
					Dimension:   "sla",
					Severity:    sev,
					Requested:   fmt.Sprintf("QPS ≥ %.1f req/s", req.TargetQPS),
					BaselineVal: fmt.Sprintf("预估 %.1f req/s", estQPS),
					Impact:      "当前规模下基线预估吞吐 QPS 低于目标要求，可能无法满足业务峰值流量。",
					Action:      "建议通过仿真寻优进行容量规划（估算所需最小集群卡数）或横向扩容实例数。",
				})
			}
		}
	} else {
		bg, bh := analyzeBusinessGaps(reqBT, req.WorkloadProfile, b.WorkloadProfile, req.SLATargets, b.SLAAchieved, reqTotalCards, b.TotalNPUs)
		gaps = append(gaps, bg...)
		hints = append(hints, bh...)
	}

	if req.MultimodalEnabled && !b.MultimodalEnabled {
		gaps = append(gaps, model.GapItem{
			Dimension:   "workload",
			Severity:    "warning",
			Requested:   "多模态（含视觉塔）",
			BaselineVal: "纯文本验证",
			Impact:      "多模态会引入额外视觉塔显存与图像编码时延，纯文本基线未覆盖该开销。",
			Action:      "请确认镜像支持多模态并在部署后补测图文请求 TTFT/TPOT。",
		})
	}

	if req.EngineName != "" && !strings.EqualFold(req.EngineName, b.EngineName) {
		gaps = append(gaps, model.GapItem{
			Dimension:   "engine",
			Severity:    "critical",
			Requested:   req.EngineName,
			BaselineVal: b.EngineName,
			Impact:      "推理框架与用户偏好不一致，需重写启动参数、容器镜像及 KV/并行通信配置，无法直接复用。",
			Action:      fmt.Sprintf("当前配方基于已验证的 %s (%s) 生成，如需切换至 %s 请参照对应引擎映射表二次验证。", b.EngineName, b.EngineVersion, req.EngineName),
		})
	} else if strings.TrimSpace(req.EngineVersion) != "" && !strings.EqualFold(strings.TrimSpace(req.EngineVersion), strings.TrimSpace(b.EngineVersion)) {
		gaps = append(gaps, model.GapItem{
			Dimension:   "engine",
			Severity:    "info",
			Requested:   fmt.Sprintf("%s %s", req.EngineName, req.EngineVersion),
			BaselineVal: fmt.Sprintf("%s %s", b.EngineName, b.EngineVersion),
			Impact:      "推理框架版本不一致，部分算子或 CLI 参数行为可能存在差异。",
			Action:      "请在部署前核验目标镜像版本的参数兼容性并执行烟测验证。",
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

func normalizeBusinessType(raw string) string {
	bt := strings.ToLower(strings.TrimSpace(raw))
	switch bt {
	case "image_gen", "audio_interactive", "video_gen":
		return bt
	default:
		return "text_gen"
	}
}

func businessTypeLabelZH(bt string) string {
	switch bt {
	case "image_gen":
		return "图像生成"
	case "audio_interactive":
		return "语音交互"
	case "video_gen":
		return "视频生成"
	default:
		return "文本生成"
	}
}

func parseResolutionPixels(res string) float64 {
	s := strings.ToUpper(strings.TrimSpace(res))
	switch s {
	case "480P":
		return 854 * 480
	case "720P":
		return 1280 * 720
	case "1080P":
		return 1920 * 1080
	case "2K", "1440P":
		return 2560 * 1440
	case "4K", "2160P":
		return 3840 * 2160
	}
	s = strings.ReplaceAll(s, "×", "X")
	s = strings.ReplaceAll(s, "*", "X")
	parts := strings.Split(s, "X")
	if len(parts) == 2 {
		w, err1 := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
		h, err2 := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
		if err1 == nil && err2 == nil && w > 0 && h > 0 {
			return w * h
		}
	}
	return 0
}

func scoreBusinessWorkload(bt string, reqW, blW *model.WorkloadProfile) (float64, bool) {
	if reqW == nil || blW == nil {
		return 15.0, true
	}
	covered := true
	switch bt {
	case "image_gen":
		resScore, stepsScore, batchScore := 7.0, 5.0, 3.0
		rp, bp := parseResolutionPixels(reqW.Resolution), parseResolutionPixels(blW.Resolution)
		if rp > 0 && bp > 0 {
			ratio := rp / bp
			resScore = 7.0 * asymDecay(ratio, 0.18, 0.85)
			if ratio > 1.10 {
				covered = false
			}
		} else if reqW.Resolution != "" && blW.Resolution != "" && !strings.EqualFold(reqW.Resolution, blW.Resolution) {
			resScore = 4.0
			covered = false
		}
		if reqW.Steps > 0 && blW.Steps > 0 {
			ratio := float64(reqW.Steps) / float64(blW.Steps)
			stepsScore = 5.0 * asymDecay(ratio, 0.18, 0.80)
			if ratio > 1.10 {
				covered = false
			}
		}
		if reqW.BatchImages > 0 && blW.BatchImages > 0 {
			ratio := float64(reqW.BatchImages) / float64(blW.BatchImages)
			batchScore = 3.0 * asymDecay(ratio, 0.18, 0.80)
			if ratio > 1.10 {
				covered = false
			}
		}
		return resScore + stepsScore + batchScore, covered

	case "audio_interactive":
		inScore, outScore := 7.5, 7.5
		if reqW.InputAudioSec > 0 && blW.InputAudioSec > 0 {
			ratio := reqW.InputAudioSec / blW.InputAudioSec
			inScore = 7.5 * asymDecay(ratio, 0.18, 0.80)
			if ratio > 1.10 {
				covered = false
			}
		}
		if reqW.OutputAudioSec > 0 && blW.OutputAudioSec > 0 {
			ratio := reqW.OutputAudioSec / blW.OutputAudioSec
			outScore = 7.5 * asymDecay(ratio, 0.18, 0.80)
			if ratio > 1.10 {
				covered = false
			}
		}
		return inScore + outScore, covered

	case "video_gen":
		resScore, durScore, stepsScore := 6.0, 5.0, 4.0
		rp, bp := parseResolutionPixels(reqW.Resolution), parseResolutionPixels(blW.Resolution)
		if rp > 0 && bp > 0 {
			ratio := rp / bp
			resScore = 6.0 * asymDecay(ratio, 0.18, 0.85)
			if ratio > 1.10 {
				covered = false
			}
		} else if reqW.Resolution != "" && blW.Resolution != "" && !strings.EqualFold(reqW.Resolution, blW.Resolution) {
			resScore = 3.5
			covered = false
		}
		if reqW.VideoDurationS > 0 && blW.VideoDurationS > 0 {
			ratio := reqW.VideoDurationS / blW.VideoDurationS
			durScore = 5.0 * asymDecay(ratio, 0.18, 0.85)
			if ratio > 1.10 {
				covered = false
			}
		}
		if reqW.Steps > 0 && blW.Steps > 0 {
			ratio := float64(reqW.Steps) / float64(blW.Steps)
			stepsScore = 4.0 * asymDecay(ratio, 0.18, 0.80)
			if ratio > 1.10 {
				covered = false
			}
		}
		return resScore + durScore + stepsScore, covered

	default:
		return 15.0, true
	}
}

func scoreLowerBetter(target, achieved, weight float64) (score float64, pass bool, feasible bool, tight bool) {
	if target <= 0 || achieved <= 0 {
		return weight, true, true, false
	}
	if achieved <= target {
		return weight, true, true, false
	}
	if achieved <= target*1.35 {
		ratio := (achieved - target) / (target * 0.35)
		return weight - (weight*0.47)*ratio, false, true, true
	}
	return weight * 0.25, false, false, false
}

func scoreHigherBetter(target, achieved, weight float64) (score float64, pass bool, feasible bool, tight bool) {
	if target <= 0 || achieved <= 0 {
		return weight, true, true, false
	}
	if achieved >= target {
		return weight, true, true, false
	}
	if achieved >= target*0.75 {
		ratio := (target - achieved) / (target * 0.25)
		return weight - (weight*0.47)*ratio, false, true, true
	}
	return weight * 0.25, false, false, false
}

func scoreBusinessSLA(bt string, reqS, blS *model.BusinessSLAMetrics, reqCards, blCards int) (float64, bool, bool, bool) {
	if blS == nil {
		return 12.0, true, true, false
	}
	if reqS == nil {
		reqS = &model.BusinessSLAMetrics{}
	}
	scaleRatio := 1.0
	if reqCards > 0 && blCards > 0 && reqCards != blCards {
		scaleRatio = float64(reqCards) / float64(blCards)
	}
	directPass, feasible, tight := true, true, false
	switch bt {
	case "image_gen":
		s1, p1, f1, t1 := scoreLowerBetter(reqS.E2ELatencyS, blS.E2ELatencyS, 8.5)
		s2, p2, f2, t2 := scoreHigherBetter(reqS.ImagesPerMin, blS.ImagesPerMin*scaleRatio, 6.5)
		directPass = p1 && p2
		feasible = f1 && f2
		tight = t1 || t2
		return s1 + s2, directPass, feasible, tight

	case "audio_interactive":
		// Real-time red-line: RTF >= 1.0 cannot sustain real-time voice interaction.
		if blS.RTF >= 1.0 {
			return 3.0, false, false, false
		}
		ttfaW, rtfW, qpsW := 7.5, 7.5, 0.0
		if reqS.QPS > 0 {
			ttfaW, rtfW, qpsW = 5.0, 5.0, 5.0
		}
		s1, p1, f1, t1 := scoreLowerBetter(reqS.TTFAMs, blS.TTFAMs, ttfaW)
		s2, p2, f2, t2 := scoreLowerBetter(reqS.RTF, blS.RTF, rtfW)
		s3, p3, f3, t3 := qpsW, true, true, false
		if reqS.QPS > 0 {
			s3, p3, f3, t3 = scoreHigherBetter(reqS.QPS, blS.QPS*scaleRatio, qpsW)
		}
		directPass = p1 && p2 && p3
		feasible = f1 && f2 && f3
		tight = t1 || t2 || t3
		return s1 + s2 + s3, directPass, feasible, tight

	case "video_gen":
		s1, p1, f1, t1 := scoreLowerBetter(reqS.E2ELatencyS, blS.E2ELatencyS, 8.5)
		s2, p2, f2, t2 := scoreHigherBetter(reqS.VideosPerMin, blS.VideosPerMin*scaleRatio, 6.5)
		directPass = p1 && p2
		feasible = f1 && f2
		tight = t1 || t2
		return s1 + s2, directPass, feasible, tight

	default:
		return 15.0, true, true, false
	}
}

func analyzeBusinessGaps(bt string, reqW, blW *model.WorkloadProfile, reqS, blS *model.BusinessSLAMetrics, reqCards, blCards int) ([]model.GapItem, []string) {
	var gaps []model.GapItem
	var hints []string
	scaleRatio := 1.0
	if reqCards > 0 && blCards > 0 && reqCards != blCards {
		scaleRatio = float64(reqCards) / float64(blCards)
	}
	if reqW == nil {
		reqW = &model.WorkloadProfile{}
	}
	if blW == nil {
		blW = &model.WorkloadProfile{}
	}
	if reqS == nil {
		reqS = &model.BusinessSLAMetrics{}
	}
	if blS == nil {
		blS = &model.BusinessSLAMetrics{}
	}

	switch bt {
	case "image_gen":
		rp, bp := parseResolutionPixels(reqW.Resolution), parseResolutionPixels(blW.Resolution)
		if (rp > 0 && bp > 0 && rp > bp*1.1) || (reqW.Steps > 0 && blW.Steps > 0 && float64(reqW.Steps) > float64(blW.Steps)*1.1) {
			gaps = append(gaps, model.GapItem{
				Dimension:   "workload",
				Severity:    "warning",
				Requested:   fmt.Sprintf("%s · %d步 · Batch %d", reqW.Resolution, reqW.Steps, reqW.BatchImages),
				BaselineVal: fmt.Sprintf("%s · %d步 · Batch %d", blW.Resolution, blW.Steps, blW.BatchImages),
				Impact:      "目标分辨率或采样步数高于历史基线，DiT/UNet 单步计算耗时与峰值显存将上升。",
				Action:      "建议扩容序列并行/USP 卡数，或评估减少采样步数 / 启用量化加速。",
			})
		}
		if reqS.E2ELatencyS > 0 && blS.E2ELatencyS > reqS.E2ELatencyS {
			sev := "warning"
			if blS.E2ELatencyS > reqS.E2ELatencyS*1.35 {
				sev = "critical"
			}
			gaps = append(gaps, model.GapItem{
				Dimension:   "sla",
				Severity:    sev,
				Requested:   fmt.Sprintf("E2E ≤ %.1fs", reqS.E2ELatencyS),
				BaselineVal: fmt.Sprintf("实测 %.1fs", blS.E2ELatencyS),
				Impact:      "单图端到端生成时延超出目标要求。",
				Action:      "建议启用 FlashAttention / Cache 复用 / 多卡序列并行降低单图生成耗时。",
			})
		}
		if reqS.ImagesPerMin > 0 && blS.ImagesPerMin > 0 && blS.ImagesPerMin*scaleRatio < reqS.ImagesPerMin {
			sev := "warning"
			if blS.ImagesPerMin*scaleRatio < reqS.ImagesPerMin*0.75 {
				sev = "critical"
			}
			gaps = append(gaps, model.GapItem{
				Dimension:   "sla",
				Severity:    sev,
				Requested:   fmt.Sprintf("吞吐 ≥ %.1f img/min", reqS.ImagesPerMin),
				BaselineVal: fmt.Sprintf("预估 %.1f img/min", blS.ImagesPerMin*scaleRatio),
				Impact:      "当前规模下图像生成吞吐低于目标要求。",
				Action:      "建议按比例横向扩容实例副本数或增大 Batch。",
			})
		}
		if len(hints) == 0 {
			hints = append(hints, "当前为图像生成业务：暂未接入 msModeling 仿真建模，建议直接基于实测基线生成配方并复测 E2E 与 Images/min。")
		}

	case "audio_interactive":
		if blS.RTF >= 1.0 {
			gaps = append(gaps, model.GapItem{
				Dimension:   "sla",
				Severity:    "critical",
				Requested:   "RTF < 1.0（实时语音交互红线）",
				BaselineVal: fmt.Sprintf("实测 RTF = %.2f", blS.RTF),
				Impact:      "RTF ≥ 1.0，无法满足实时语音交互要求（生成速度慢于播放速度，会出现明显卡顿）。",
				Action:      "必须通过算子融合、流式 Chunk 切分、量化加速或增加卡数将 RTF 压至 < 0.8。",
			})
		} else if reqS.RTF > 0 && blS.RTF > reqS.RTF {
			sev := "warning"
			if blS.RTF > reqS.RTF*1.35 {
				sev = "critical"
			}
			gaps = append(gaps, model.GapItem{
				Dimension:   "sla",
				Severity:    sev,
				Requested:   fmt.Sprintf("RTF ≤ %.2f", reqS.RTF),
				BaselineVal: fmt.Sprintf("实测 RTF = %.2f", blS.RTF),
				Impact:      "基线实时率高于目标要求，高并发下余量不足。",
				Action:      "建议降低单卡并发路数或开启低精度量化提升语音解码吞吐。",
			})
		}
		if reqS.TTFAMs > 0 && blS.TTFAMs > reqS.TTFAMs {
			sev := "warning"
			if blS.TTFAMs > reqS.TTFAMs*1.35 {
				sev = "critical"
			}
			gaps = append(gaps, model.GapItem{
				Dimension:   "sla",
				Severity:    sev,
				Requested:   fmt.Sprintf("TTFA ≤ %.0f ms", reqS.TTFAMs),
				BaselineVal: fmt.Sprintf("实测 %.0f ms", blS.TTFAMs),
				Impact:      "首包音频时延高于目标，用户感知开口响应变慢。",
				Action:      "建议缩短流式首包 Chunk 长度并优化 ASR/TTS 流水线调度。",
			})
		}
		if reqS.QPS > 0 && blS.QPS > 0 && blS.QPS*scaleRatio < reqS.QPS {
			gaps = append(gaps, model.GapItem{
				Dimension:   "sla",
				Severity:    "warning",
				Requested:   fmt.Sprintf("QPS ≥ %.1f req/s", reqS.QPS),
				BaselineVal: fmt.Sprintf("预估 %.1f req/s", blS.QPS*scaleRatio),
				Impact:      "当前规模下语音交互并发能力低于目标要求。",
				Action:      "建议横向扩容副本数以满足目标并发路数。",
			})
		}
		if len(hints) == 0 {
			hints = append(hints, "当前为语音交互业务：暂未接入 msModeling 仿真建模，建议直接基于实测基线生成配方并复测 TTFA 与 RTF。")
		}

	case "video_gen":
		rp, bp := parseResolutionPixels(reqW.Resolution), parseResolutionPixels(blW.Resolution)
		if (rp > 0 && bp > 0 && rp > bp*1.1) || (reqW.VideoDurationS > 0 && blW.VideoDurationS > 0 && reqW.VideoDurationS > blW.VideoDurationS*1.1) {
			gaps = append(gaps, model.GapItem{
				Dimension:   "workload",
				Severity:    "warning",
				Requested:   fmt.Sprintf("%s · %.0fs · %d步", reqW.Resolution, reqW.VideoDurationS, reqW.Steps),
				BaselineVal: fmt.Sprintf("%s · %.0fs · %d步", blW.Resolution, blW.VideoDurationS, blW.Steps),
				Impact:      "目标分辨率或视频时长高于历史基线，显存与单条生成时延将显著上升。",
				Action:      "建议增加序列并行卡数或启用蒸馏/少步采样模型变体。",
			})
		}
		if reqS.E2ELatencyS > 0 && blS.E2ELatencyS > reqS.E2ELatencyS {
			sev := "warning"
			if blS.E2ELatencyS > reqS.E2ELatencyS*1.35 {
				sev = "critical"
			}
			gaps = append(gaps, model.GapItem{
				Dimension:   "sla",
				Severity:    sev,
				Requested:   fmt.Sprintf("E2E ≤ %.1fs", reqS.E2ELatencyS),
				BaselineVal: fmt.Sprintf("实测 %.1fs", blS.E2ELatencyS),
				Impact:      "单条视频端到端生成时延超出目标要求。",
				Action:      "建议启用多卡序列并行/CFG 并行与特征缓存复用。",
			})
		}
		if reqS.VideosPerMin > 0 && blS.VideosPerMin > 0 && blS.VideosPerMin*scaleRatio < reqS.VideosPerMin {
			gaps = append(gaps, model.GapItem{
				Dimension:   "sla",
				Severity:    "warning",
				Requested:   fmt.Sprintf("吞吐 ≥ %.1f vid/min", reqS.VideosPerMin),
				BaselineVal: fmt.Sprintf("预估 %.1f vid/min", blS.VideosPerMin*scaleRatio),
				Impact:      "当前规模下视频生成吞吐低于目标要求。",
				Action:      "建议横向扩容集群副本数以满足目标吞吐。",
			})
		}
		if len(hints) == 0 {
			hints = append(hints, "当前为视频生成业务：暂未接入 msModeling 仿真建模，建议直接基于实测基线生成配方并复测 E2E 与 Videos/min。")
		}
	}
	return gaps, hints
}
