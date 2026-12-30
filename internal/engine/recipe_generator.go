package engine

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"modbaselib/internal/model"
)

var (
	reAscendVisibleDev   = regexp.MustCompile(`(ASCEND_VISIBLE_DEVICES=)["']?([^\s\\"']+)["']?`)
	reAscendRTVisibleDev = regexp.MustCompile(`(ASCEND_RT_VISIBLE_DEVICES=)["']?([^$\s\\"']+)["']?`)
	reShmSize            = regexp.MustCompile(`--shm-size=[^\s\\"']+`)
	reVllmStartPort      = regexp.MustCompile(`(--vllm-start-port\s+)\d+`)
	reServicePort        = regexp.MustCompile(`(--port\s+)(?:8000|7100)\b`)
	reDPRPCPort          = regexp.MustCompile(`(--data-parallel-rpc-port\s+)\d+`)
	rePort1999           = regexp.MustCompile(`(--port\s+)1999\b`)
	reColon1999          = regexp.MustCompile(`:1999\b`)
	reMetaServiceURL     = regexp.MustCompile(`(ock\.mmc\.meta_service_url\s*=\s*tcp://)([^:\s]+)(:\d+)`)
	reMetaCfgStoreURL    = regexp.MustCompile(`(ock\.mmc\.(?:meta_service|local_service)\.config_store_url\s*=\s*tcp://)([^:\s]+)(:\d+)`)
	reNVMePathLine       = regexp.MustCompile(`(ubsio\.disk\.path\s*=\s*)([^\s]+)`)
	reServedModelName       = regexp.MustCompile(`--served-model-name\s+["']?([^\s"'\\]+)`)
	reEnvAssign             = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
	reUnresolvedPlaceholder = regexp.MustCompile(`\{\{[A-Z0-9_]+\}\}`)
)

func applySceneParamOverrides(content, key string, req model.RecommendRequest) string {
	visDev := strings.TrimSpace(req.VisibleDevices)
	if visDev == "" {
		visDev = "0-7"
	}
	lowKey := strings.ToLower(key)
	if strings.Contains(lowKey, "prefill") && strings.TrimSpace(req.PrefillVisibleDevices) != "" {
		visDev = strings.TrimSpace(req.PrefillVisibleDevices)
	} else if strings.Contains(lowKey, "decode") && strings.TrimSpace(req.DecodeVisibleDevices) != "" {
		visDev = strings.TrimSpace(req.DecodeVisibleDevices)
	}
	shmSize := strings.TrimSpace(req.ShmSize)
	if shmSize == "" {
		shmSize = "512g"
	}
	svcPort := req.ServicePort
	if svcPort <= 0 {
		svcPort = 8000
	}
	proxyPort := req.ProxyPort
	if proxyPort <= 0 {
		proxyPort = 1999
	}
	dpRPCPort := req.DPRPCPort
	if dpRPCPort <= 0 {
		dpRPCPort = 13355
	}
	metaIP := strings.TrimSpace(req.MetaServiceIP)
	if metaIP == "" {
		metaIP = strings.TrimSpace(req.PrefillHostIP)
	}
	if metaIP == "" {
		metaIP = "10.10.1.11"
	}
	nvmeDev := strings.TrimSpace(req.DedicatedNVMeDevice)
	if nvmeDev == "" {
		nvmeDev = "/dev/nvme0n1"
	}

	ph := strings.NewReplacer(
		"{{VISIBLE_DEVICES}}", visDev,
		"{{SERVICE_PORT}}", fmt.Sprintf("%d", svcPort),
		"{{PROXY_PORT}}", fmt.Sprintf("%d", proxyPort),
		"{{DP_RPC_PORT}}", fmt.Sprintf("%d", dpRPCPort),
		"{{SHM_SIZE}}", shmSize,
		"{{META_SERVICE_IP}}", metaIP,
		"{{DEDICATED_NVME_DEVICE}}", nvmeDev,
	)
	out := ph.Replace(content)

	if strings.TrimSpace(req.VisibleDevices) != "" {
		out = reAscendVisibleDev.ReplaceAllString(out, "${1}"+visDev)
		out = reAscendRTVisibleDev.ReplaceAllString(out, `${1}"`+visDev+`"`)
	}
	if strings.TrimSpace(req.ShmSize) != "" {
		if reShmSize.MatchString(out) {
			out = reShmSize.ReplaceAllString(out, "--shm-size="+shmSize)
		} else if strings.Contains(strings.ToLower(key), "cluster_env") && !strings.Contains(out, "export SHM_SIZE=") {
			out = strings.TrimRight(out, "\n") + fmt.Sprintf("\nexport SHM_SIZE=%q  # docker run --shm-size=${SHM_SIZE}\n", shmSize)
		}
	}
	if req.ServicePort > 0 {
		svcStr := fmt.Sprintf("%d", req.ServicePort)
		out = reVllmStartPort.ReplaceAllString(out, "${1}"+svcStr)
		if !strings.Contains(strings.ToLower(key), "proxy") {
			out = reServicePort.ReplaceAllString(out, "${1}"+svcStr)
		}
	}
	if req.DPRPCPort > 0 {
		out = reDPRPCPort.ReplaceAllString(out, "${1}"+fmt.Sprintf("%d", req.DPRPCPort))
	}
	if req.ProxyPort > 0 {
		proxyStr := fmt.Sprintf("%d", req.ProxyPort)
		out = rePort1999.ReplaceAllString(out, "${1}"+proxyStr)
		out = reColon1999.ReplaceAllString(out, ":"+proxyStr)
	}
	if strings.TrimSpace(req.MetaServiceIP) != "" {
		out = reMetaServiceURL.ReplaceAllString(out, "${1}"+metaIP+"${3}")
		out = reMetaCfgStoreURL.ReplaceAllString(out, "${1}"+metaIP+"${3}")
		out = strings.ReplaceAll(out, "<META_SERVICE_IP>", metaIP)
	}
	if strings.TrimSpace(req.DedicatedNVMeDevice) != "" {
		out = reNVMePathLine.ReplaceAllString(out, "${1}"+nvmeDev)
		out = strings.ReplaceAll(out, "<DEDICATED_NVME_DEVICE>", nvmeDev)
	}
	return out
}

func deployFormLabel(form string) string {
	switch strings.ToLower(strings.TrimSpace(form)) {
	case "card":
		return "单卡/插卡交付"
	case "superpod":
		return "超节点 (SuperPod)"
	default:
		return "标准服务器节点"
	}
}

func formatOptFloat(p *float64, unit string) string {
	if p == nil {
		return "不支持"
	}
	return fmt.Sprintf("%.0f %s", *p, unit)
}

func isPDDisaggregatedMode(mode string) bool {
	m := strings.ToLower(strings.TrimSpace(mode))
	return strings.Contains(m, "pd-disagg") || strings.Contains(m, "pd-memcache") || strings.Contains(m, "pd分离")
}

func extractPDArtifacts(b model.ScenarioBaseline, req model.RecommendRequest, defaultWeightDir string) *model.PDArtifactsSummary {
	if !isPDDisaggregatedMode(b.DeployMode) {
		return nil
	}
	var prof struct {
		Practice struct {
			ProxyMode             string `json:"proxy_mode"`
			ProxyOrchestrationAPI string `json:"proxy_orchestration_api"`
			PrefillImage          string `json:"prefill_image"`
			DecodeImage           string `json:"decode_image"`
			ProxyImage            string `json:"proxy_image"`
			PrefillWeight         string `json:"prefill_weight_uri"`
			DecodeWeight          string `json:"decode_weight_uri"`
		} `json:"practice"`
	}
	if len(b.ProfileJSON) > 0 {
		_ = json.Unmarshal(b.ProfileJSON, &prof)
	}
	p := prof.Practice
	proxyMode := strings.ToLower(strings.TrimSpace(req.ProxyMode))
	if proxyMode != "bundled" && proxyMode != "custom" {
		proxyMode = strings.ToLower(strings.TrimSpace(p.ProxyMode))
	}
	if proxyMode != "bundled" && proxyMode != "custom" {
		proxyMode = "bundled"
	}

	prefillImg := strings.TrimSpace(p.PrefillImage)
	if prefillImg == "" {
		prefillImg = b.ImageURI
	}
	decodeImg := strings.TrimSpace(p.DecodeImage)
	if decodeImg == "" {
		decodeImg = b.ImageURI
	}
	proxyImg := strings.TrimSpace(p.ProxyImage)
	if proxyMode == "bundled" && proxyImg == "" {
		proxyImg = b.ImageURI
	}
	if proxyMode == "custom" {
		proxyImg = ""
	}

	prefillW := strings.TrimSpace(p.PrefillWeight)
	if prefillW == "" {
		prefillW = defaultWeightDir
	}
	decodeW := strings.TrimSpace(p.DecodeWeight)
	if decodeW == "" {
		decodeW = defaultWeightDir
	}

	proxyAPI := strings.TrimSpace(p.ProxyOrchestrationAPI)
	note := ""
	if proxyMode == "custom" {
		note = "客户侧自定义 Proxy 节点：交付包不包含独立 Proxy 镜像与启动配置，请在验证脚本（06_verify_target_sla.sh）中使用 Proxy Demo 编排 P/D 进行端到端压测验收。"
		if proxyAPI != "" {
			note += fmt.Sprintf(" 编排接口：%s", proxyAPI)
		}
	}
	return &model.PDArtifactsSummary{
		ProxyMode:             proxyMode,
		PrefillImage:          prefillImg,
		DecodeImage:           decodeImg,
		ProxyImage:            proxyImg,
		PrefillWeight:         prefillW,
		DecodeWeight:          decodeW,
		ProxyOrchestrationAPI: proxyAPI,
		ProxyDemoNote:         note,
	}
}

func isRemoteArchiveURI(u string) bool {
	lu := strings.ToLower(strings.TrimSpace(u))
	return strings.HasPrefix(lu, "https://") ||
		strings.HasPrefix(lu, "http://") ||
		strings.HasPrefix(lu, "obs://") ||
		strings.HasPrefix(lu, "s3://") ||
		strings.HasPrefix(lu, "hf://") ||
		strings.HasPrefix(lu, "ms://")
}

// GenerateRecipe builds an actionable, Ascend-specialized deployment recipe from a matched baseline and user request.
func GenerateRecipe(req model.RecommendRequest, cand model.MatchCandidate, deliverables []model.Deliverable, cards []model.AICardProfile) *model.DeploymentRecipe {
	b := cand.Baseline
	now := time.Now().UTC().Format(time.RFC3339)
	targetCard := ResolveTargetCard(req, cards)
	if targetCard == nil {
		targetCard = ResolveTargetCard(model.RecommendRequest{ChipModel: b.ChipModel}, cards)
	}

	prefillIP := req.PrefillHostIP
	if prefillIP == "" {
		prefillIP = "10.10.1.11"
	}
	decodeIP := req.DecodeHostIP
	if decodeIP == "" {
		decodeIP = "10.10.1.12"
	}
	proxyIP := req.ProxyHostIP
	if proxyIP == "" {
		proxyIP = prefillIP
	}
	nicName := req.NICName
	if nicName == "" {
		nicName = "enp189s0f0"
	}
	weightDir := req.WeightDir
	if weightDir == "" {
		weightDir = b.WeightURI
		if weightDir == "" {
			weightDir = "/data/models/" + b.ModelCode
		}
	}
	archiveDefault := weightDir
	if !isRemoteArchiveURI(archiveDefault) && isRemoteArchiveURI(b.WeightURI) {
		archiveDefault = strings.TrimSpace(b.WeightURI)
	}
	pdArtifacts := extractPDArtifacts(b, req, archiveDefault)
	effectiveProxyMode := ""
	if pdArtifacts != nil {
		effectiveProxyMode = pdArtifacts.ProxyMode
	}

	targetChip := req.ChipModel
	if targetChip == "" && targetCard != nil {
		targetChip = targetCard.ChipModel
	}
	if targetChip == "" {
		targetChip = b.ChipModel
	}
	targetNodes := req.NodeCount
	targetNPUs := req.TotalNPUs
	deployForm := ""
	interconnectDesc := b.Interconnect
	hostDDR := b.HostDRAMGB
	if req.DeployHardwareConfig != nil {
		dhc := req.DeployHardwareConfig
		if dhc.DeployForm != "" {
			deployForm = dhc.DeployForm
		}
		if dhc.Nodes > 0 {
			targetNodes = dhc.Nodes
		}
		if dhc.TotalCards > 0 {
			targetNPUs = dhc.TotalCards
		}
		if dhc.InterconnectType != "" {
			interconnectDesc = dhc.InterconnectType
			if dhc.InterNodeNetwork != "" {
				interconnectDesc += " + " + dhc.InterNodeNetwork
			}
		}
		if dhc.HostDDRGB > 0 {
			hostDDR = dhc.HostDDRGB
		}
	} else if b.DeployHardwareConfig != nil {
		deployForm = b.DeployHardwareConfig.DeployForm
	}
	if targetNodes <= 0 {
		targetNodes = b.NodeCount
	}
	if targetNPUs <= 0 {
		targetNPUs = b.TotalNPUs
	}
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
	targetTTFT := req.TargetTTFTMS
	if targetTTFT <= 0 {
		targetTTFT = b.TTFTP90MS
	}
	targetTPOT := req.TargetTPOTMS
	if targetTPOT <= 0 {
		targetTPOT = b.TPOTP90MS
	}

	// Calculate adapted parameters
	var adapted []model.RecipeParamDiff
	requiredMaxLen := nextPowerOfTwoStep(inLen + outLen + 2048)
	baseMaxLen := 32768
	if b.ParallelConfig.Prefill != nil && b.ParallelConfig.Prefill.MaxModelLen > 0 {
		baseMaxLen = b.ParallelConfig.Prefill.MaxModelLen
	} else if b.ParallelConfig.Colocated != nil && b.ParallelConfig.Colocated.MaxModelLen > 0 {
		baseMaxLen = b.ParallelConfig.Colocated.MaxModelLen
	}
	adaptedMaxLen := baseMaxLen
	if requiredMaxLen > baseMaxLen {
		adaptedMaxLen = requiredMaxLen
		adapted = append(adapted, model.RecipeParamDiff{
			Param:       "--max-model-len",
			BaselineVal: fmt.Sprintf("%d", baseMaxLen),
			AdaptedVal:  fmt.Sprintf("%d", adaptedMaxLen),
			Reason:      fmt.Sprintf("目标负载 %d+%d tokens 超出基线默认上限，自动扩容并预留 2K 安全余量", inLen, outLen),
		})
	}

	if normalizeChip(targetChip) != normalizeChip(b.ChipModel) {
		adapted = append(adapted, model.RecipeParamDiff{
			Param:       "TARGET_CHIP_PROFILE",
			BaselineVal: b.ChipModel,
			AdaptedVal:  targetChip,
			Reason:      "基于同代际昇腾亲缘基线派生，部署前请核验 Cube Core 数量与 moe_backend 配置",
		})
	}

	if targetTPOT > 0 && targetTPOT <= 10.0 && b.DeployMode != "Colocated" {
		adapted = append(adapted, model.RecipeParamDiff{
			Param:       "DECODE_SPEC_AND_BATCH",
			BaselineVal: fmt.Sprintf("baseline TPOT P90=%.1fms", b.TPOTP90MS),
			AdaptedVal:  "DSpark/MTP=ON, max-num-seqs<=64, ACLGraph=FULL_DECODE_ONLY",
			Reason:      fmt.Sprintf("目标 TPOT < %.1fms 属于低时延高交互场景，严格控制 Decode Batch 规模并启用投机解码", targetTPOT),
		})
	}

	if !req.MultimodalEnabled && strings.Contains(strings.ToLower(b.ModelCode), "v4.1") {
		adapted = append(adapted, model.RecipeParamDiff{
			Param:       "--language-model-only",
			BaselineVal: "Vision tower enabled by default",
			AdaptedVal:  "Enabled (--language-model-only)",
			Reason:      "当前场景未勾选多模态图像输入，裁剪 ViT 视觉塔可释放 HBM 给 KV Cache 并降低 TTFT",
		})
	}

	// Prerequisites & Risk warnings
	hwPrereq := fmt.Sprintf("硬件资源：%s · %s × %d 节点（总计 %d 卡），互联 %s", deployFormLabel(deployForm), targetChip, targetNodes, targetNPUs, interconnectDesc)
	swPrereq := fmt.Sprintf("基础软件栈：%s | HDK %s | 推理引擎 %s %s", b.CANNVersion, b.HDKVersion, b.EngineName, b.EngineVersion)
	if targetCard != nil {
		totalHBM := targetCard.HBMCapacityGB * float64(targetNPUs)
		cardInterconnect := targetCard.InterconnectProtocol
		if targetCard.InterconnectBandwidthGBs > 0 {
			cardInterconnect = fmt.Sprintf("%s %.0fGB/s", targetCard.InterconnectProtocol, targetCard.InterconnectBandwidthGBs)
		}
		hwPrereq = fmt.Sprintf(
			"硬件资源：%s · 设备「%s」(%s / %s) × %d 卡（%d 节点，总 HBM %.0f GB，单卡带宽 %.0f GB/s，Dense FP16=%s / FP8=%s / MXFP4=%s），卡间互联 %s，拓扑互联 %s",
			deployFormLabel(deployForm), targetCard.CardName, targetCard.ArchGeneration, targetCard.FormFactor, targetNPUs, targetNodes,
			totalHBM, targetCard.HBMBandwidthGBs,
			formatOptFloat(targetCard.FP16BF16TFLOPS, "TFLOPS"),
			formatOptFloat(targetCard.FP8TFLOPS, "TFLOPS"),
			formatOptFloat(targetCard.MXFP4TFLOPS, "TFLOPS"),
			cardInterconnect,
			interconnectDesc,
		)
	}
	prereqs := []string{
		hwPrereq,
		swPrereq,
	}
	if pdArtifacts != nil {
		imgLine := fmt.Sprintf("容器镜像：Prefill=%s | Decode=%s", pdArtifacts.PrefillImage, pdArtifacts.DecodeImage)
		if pdArtifacts.PrefillImage != pdArtifacts.DecodeImage {
			imgLine += "（P/D 使用异构容器镜像，请分别拉取）"
		}
		if pdArtifacts.ProxyMode == "bundled" {
			imgLine += fmt.Sprintf(" | Proxy=%s", pdArtifacts.ProxyImage)
		}
		prereqs = append(prereqs, imgLine)

		wLine := fmt.Sprintf("模型权重（%s / KV:%s）：Prefill=%s | Decode=%s", b.Quantization, b.KVCacheDtype, pdArtifacts.PrefillWeight, pdArtifacts.DecodeWeight)
		if pdArtifacts.PrefillWeight != pdArtifacts.DecodeWeight {
			wLine += "（P/D 使用不同模型权重制品，请分别挂载）"
		}
		prereqs = append(prereqs, wLine)

		if pdArtifacts.ProxyMode == "custom" {
			line := "Proxy 节点模式：客户自定义 Proxy（交付件不含独立 Proxy 镜像与服务启动配置；已在验证脚本 06_verify_target_sla.sh 中提供 Proxy Demo 编排 P/D）"
			if pdArtifacts.ProxyOrchestrationAPI != "" {
				line += fmt.Sprintf("，编排接口：%s", pdArtifacts.ProxyOrchestrationAPI)
			}
			prereqs = append(prereqs, line)
		} else {
			prereqs = append(prereqs, fmt.Sprintf("Proxy 节点模式：交付件自带 Proxy（节点 IP %s，请同步部署 Proxy 容器与路由启动脚本）", proxyIP))
		}
	} else {
		prereqs = append(prereqs,
			fmt.Sprintf("容器镜像：%s", b.ImageURI),
			fmt.Sprintf("模型权重：%s（量化格式：%s，KV精度：%s），要求所有节点挂载至同一路径 %s", b.ModelVariant, b.Quantization, b.KVCacheDtype, weightDir),
		)
	}
	prereqs = append(prereqs, fmt.Sprintf("主机内存要求：Host DDR >= %d GB（Engram/KV Offload 需预留锁页内存 ulimit -l unlimited）", hostDDR))
	if b.NVMeSSDRequired {
		prereqs = append(prereqs, "本地缓存盘：需预留独立未挂载 NVMe SSD 用于 Memcache L3 池化（复用旧池务必设置 ubsio.standalone.force_new_disk=false）")
	}

	var risks []string
	if strings.Contains(strings.ToUpper(targetChip), "950") {
		risks = append(risks, "Ascend 950 硬件核验：36 Cube Core 卡型需在容器内安装 flash-mla-ascend 与 deep-jit-cache-a5 补丁包；28 Cube Core 不可套用该补丁。")
		risks = append(risks, "MoE 后端约束：Atlas 850/850E 请保持 moe_backend=deep_gemm_mega_moe；仅 Atlas 950 SuperPoD 支持 deep_gemm_mega_moe_opt。")
	}
	if pdArtifacts != nil && pdArtifacts.PrefillImage != pdArtifacts.DecodeImage {
		risks = append(risks, "[HETEROGENEOUS_IMAGE] Prefill 与 Decode 节点使用不同容器镜像，请确认 Mooncake/KV Transfer 协议版本兼容。")
	}
	if pdArtifacts != nil && pdArtifacts.PrefillWeight != pdArtifacts.DecodeWeight {
		risks = append(risks, "[HETEROGENEOUS_WEIGHT] Prefill 与 Decode 节点挂载不同模型权重制品，请确认 Tokenizer/词表与层结构完全一致。")
	}
	for _, g := range cand.Gaps {
		if g.Severity == "critical" || g.Severity == "warning" {
			risks = append(risks, fmt.Sprintf("[%s] %s -> %s", strings.ToUpper(g.Dimension), g.Impact, g.Action))
		}
	}
	if len(b.ProfileJSON) > 0 {
		var prof struct {
			Practice struct {
				RiskNotes string `json:"risk_notes"`
			} `json:"practice"`
		}
		if json.Unmarshal(b.ProfileJSON, &prof) == nil && strings.TrimSpace(prof.Practice.RiskNotes) != "" {
			for _, line := range strings.Split(prof.Practice.RiskNotes, "\n") {
				ln := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), "-"))
				if ln != "" {
					risks = append(risks, ln)
				}
			}
		}
	}
	if len(risks) == 0 {
		risks = append(risks, "当前目标配置与历史商用基线高度一致，建议先执行 05_smoke_test.sh 确认精度与功能，再运行 06_verify_sla_benchmark.sh。")
	}

	// Extract customer-specific governance fields
	var restrictedItems []string
	replacementGuide := ""
	var origImages []string
	var origWeights []string
	if len(b.ProfileJSON) > 0 {
		var prof struct {
			Practice struct {
				RestrictedItems  []string `json:"restricted_items"`
				ReplacementGuide string   `json:"replacement_guide"`
				PrefillImage     string   `json:"prefill_image"`
				DecodeImage      string   `json:"decode_image"`
				ProxyImage       string   `json:"proxy_image"`
				PrefillWeight    string   `json:"prefill_weight_uri"`
				DecodeWeight     string   `json:"decode_weight_uri"`
			} `json:"practice"`
		}
		if json.Unmarshal(b.ProfileJSON, &prof) == nil {
			restrictedItems = prof.Practice.RestrictedItems
			replacementGuide = strings.TrimSpace(prof.Practice.ReplacementGuide)
			for _, u := range []string{b.ImageURI, prof.Practice.PrefillImage, prof.Practice.DecodeImage, prof.Practice.ProxyImage} {
				if su := strings.TrimSpace(u); su != "" {
					origImages = append(origImages, su)
				}
			}
			for _, u := range []string{b.WeightURI, prof.Practice.PrefillWeight, prof.Practice.DecodeWeight} {
				if su := strings.TrimSpace(u); su != "" {
					origWeights = append(origWeights, su)
				}
			}
		}
	}
	isCustSpec := b.ReuseScope == "customer_specific"
	restrictImage, restrictWeight := false, false
	if isCustSpec {
		for _, item := range restrictedItems {
			switch strings.ToLower(strings.TrimSpace(item)) {
			case "image":
				restrictImage = true
			case "weight":
				restrictWeight = true
			}
		}
	}
	effImageURI := b.ImageURI
	effWeightDir := weightDir
	if restrictImage {
		if strings.TrimSpace(req.TargetImageURI) != "" {
			effImageURI = strings.TrimSpace(req.TargetImageURI)
		} else {
			effImageURI = "{{TARGET_IMAGE_URI}}"
		}
		if pdArtifacts != nil {
			if pdArtifacts.PrefillImage != "" {
				pdArtifacts.PrefillImage = effImageURI
			}
			if pdArtifacts.DecodeImage != "" {
				pdArtifacts.DecodeImage = effImageURI
			}
			if pdArtifacts.ProxyImage != "" {
				pdArtifacts.ProxyImage = effImageURI
			}
		}
	}
	if restrictWeight {
		if strings.TrimSpace(req.TargetWeightURI) != "" {
			effWeightDir = strings.TrimSpace(req.TargetWeightURI)
		} else {
			effWeightDir = "{{TARGET_WEIGHT_DIR}}"
		}
		if pdArtifacts != nil {
			if pdArtifacts.PrefillWeight != "" {
				pdArtifacts.PrefillWeight = effWeightDir
			}
			if pdArtifacts.DecodeWeight != "" {
				pdArtifacts.DecodeWeight = effWeightDir
			}
		}
	}

	// Build executable tabbed sections by rendering historical deliverables + dynamic customization
	sections := buildRecipeSections(req, b, deliverables, prefillIP, decodeIP, proxyIP, nicName, effWeightDir, targetChip, targetNodes, targetNPUs, inLen, outLen, conc, targetTTFT, targetTPOT, adaptedMaxLen, cand, pdArtifacts)

	// Redact restricted customer-specific URIs in rendered script sections
	if restrictImage || restrictWeight {
		for i := range sections {
			if restrictImage {
				for _, u := range origImages {
					sections[i].Content = strings.ReplaceAll(sections[i].Content, u, effImageURI)
				}
			}
			if restrictWeight {
				for _, u := range origWeights {
					sections[i].Content = strings.ReplaceAll(sections[i].Content, u, effWeightDir)
				}
			}
		}
	}

	if isCustSpec {
		custLabel := b.CustomerName
		if custLabel == "" {
			custLabel = "客户私有"
		}
		headerWarn := fmt.Sprintf("[客户定制 · %s] 该基线包含受限交付件（%s），跨客户交付前务必替换为通用镜像与公共权重制品。", custLabel, strings.Join(restrictedItems, ", "))
		if replacementGuide != "" {
			headerWarn += " 替代指引：" + replacementGuide
		}
		risks = append([]string{headerWarn}, risks...)
	}

	targetHwSummary := fmt.Sprintf("%s · %s · %d节点/%d卡", targetChip, deployFormLabel(deployForm), targetNodes, targetNPUs)
	if targetCard != nil {
		targetHwSummary = fmt.Sprintf("%s · %d节点/%d卡 (总HBM %.0fGB)", targetCard.CardName, targetNodes, targetNPUs, targetCard.HBMCapacityGB*float64(targetNPUs))
	}

	var hostReqs *model.HostEnvRequirements
	var verifyAtts []model.AttachmentFile
	var manualAtts []model.AttachmentFile
	manualDocURL := ""
	preflightScriptURL := ""
	verifyScriptURL := ""
	weightDist := ""
	kvBackend := ""
	multiNodeLauncher := ""
	interNodeNet := ""
	if b.DeployHardwareConfig != nil {
		interNodeNet = strings.TrimSpace(b.DeployHardwareConfig.InterNodeNetwork)
	}
	if req.DeployHardwareConfig != nil && strings.TrimSpace(req.DeployHardwareConfig.InterNodeNetwork) != "" {
		interNodeNet = strings.TrimSpace(req.DeployHardwareConfig.InterNodeNetwork)
	}
	var rawPrefillDocker, rawDecodeDocker, rawProxyDocker, rawColocatedDocker, rawPreflight, rawDeployCfg string
	if len(b.ProfileJSON) > 0 {
		var profExtra struct {
			DeployHardwareConfig struct {
				InterNodeNetwork string `json:"inter_node_network"`
			} `json:"deploy_hardware_config"`
			Practice struct {
				HostRequirements     *model.HostEnvRequirements `json:"host_requirements"`
				VerifyAttachments    []model.AttachmentFile     `json:"verify_attachments"`
				VerifyScriptURL      string                     `json:"verify_script_url"`
				PreflightScriptURL   string                     `json:"preflight_script_url"`
				WeightDistribution   string                     `json:"weight_distribution"`
				KVTransferBackend    string                     `json:"kv_transfer_backend"`
				MultiNodeLauncher    string                     `json:"multi_node_launcher"`
				ManualAttachments    []model.AttachmentFile     `json:"manual_attachments"`
				ManualDocURL         string                     `json:"manual_doc_url"`
				ProxyInterfaceDocURL string                     `json:"proxy_interface_doc_url"`
				ProxyInterfaceDocs   []model.AttachmentFile     `json:"proxy_interface_docs"`
				PrefillDockerArgs    string                         `json:"prefill_docker_args"`
				DecodeDockerArgs     string                         `json:"decode_docker_args"`
				ProxyDockerArgs      string                         `json:"proxy_docker_args"`
				ColocatedDockerArgs  string                         `json:"colocated_docker_args"`
				PDSameContainer      *bool                          `json:"pd_same_container"`
				ContainerConfigs     map[string]containerConfigSpec `json:"container_configs"`
				PreflightScript      string                         `json:"preflight_script"`
				DeployConfig         string                     `json:"deploy_config"`
			} `json:"practice"`
		}
		if json.Unmarshal(b.ProfileJSON, &profExtra) == nil {
			hostReqs = profExtra.Practice.HostRequirements
			verifyAtts = profExtra.Practice.VerifyAttachments
			verifyScriptURL = strings.TrimSpace(profExtra.Practice.VerifyScriptURL)
			preflightScriptURL = strings.TrimSpace(profExtra.Practice.PreflightScriptURL)
			weightDist = strings.TrimSpace(profExtra.Practice.WeightDistribution)
			kvBackend = strings.TrimSpace(profExtra.Practice.KVTransferBackend)
			multiNodeLauncher = strings.TrimSpace(profExtra.Practice.MultiNodeLauncher)
			if interNodeNet == "" {
				interNodeNet = strings.TrimSpace(profExtra.DeployHardwareConfig.InterNodeNetwork)
			}
			manualAtts = profExtra.Practice.ManualAttachments
			manualDocURL = strings.TrimSpace(profExtra.Practice.ManualDocURL)
			rawPrefillDocker = strings.TrimSpace(profExtra.Practice.PrefillDockerArgs)
			rawDecodeDocker = strings.TrimSpace(profExtra.Practice.DecodeDockerArgs)
			rawProxyDocker = strings.TrimSpace(profExtra.Practice.ProxyDockerArgs)
			rawColocatedDocker = strings.TrimSpace(profExtra.Practice.ColocatedDockerArgs)
			cfgs := profExtra.Practice.ContainerConfigs
			pdSame := profExtra.Practice.PDSameContainer == nil || *profExtra.Practice.PDSameContainer
			getCfg := func(role string) *containerConfigSpec {
				if cfgs == nil {
					return nil
				}
				if c, ok := cfgs[role]; ok {
					cc := c
					return &cc
				}
				return nil
			}
			pCfg := getCfg("prefill")
			dCfg := getCfg("decode")
			if pdSame && pCfg != nil {
				dCfg = pCfg
			}
			if raw := renderCanonicalDockerRun("prefill", pCfg, rawPrefillDocker); raw != "" || pCfg != nil {
				rawPrefillDocker = raw
			}
			if raw := renderCanonicalDockerRun("decode", dCfg, rawDecodeDocker); raw != "" || dCfg != nil {
				rawDecodeDocker = raw
			}
			if pxyCfg := getCfg("proxy"); pxyCfg != nil || rawProxyDocker != "" {
				rawProxyDocker = renderCanonicalDockerRun("proxy", pxyCfg, rawProxyDocker)
			}
			if colCfg := getCfg("colocated"); colCfg != nil || rawColocatedDocker != "" {
				rawColocatedDocker = renderCanonicalDockerRun("colocated", colCfg, rawColocatedDocker)
			}
			rawPreflight = strings.TrimSpace(profExtra.Practice.PreflightScript)
			rawDeployCfg = strings.TrimSpace(profExtra.Practice.DeployConfig)
			if pdArtifacts != nil {
				pdArtifacts.ProxyInterfaceDocURL = strings.TrimSpace(profExtra.Practice.ProxyInterfaceDocURL)
				pdArtifacts.ProxyInterfaceDocs = profExtra.Practice.ProxyInterfaceDocs
			}
		}
	}

	// Ensure every active role always has a canonical docker run command for consistent display & export.
	if isPDDisaggregatedMode(b.DeployMode) {
		if rawPrefillDocker == "" {
			rawPrefillDocker = renderCanonicalDockerRun("prefill", &containerConfigSpec{}, "")
		}
		if rawDecodeDocker == "" {
			rawDecodeDocker = renderCanonicalDockerRun("decode", &containerConfigSpec{}, "")
		}
		if effectiveProxyMode != "custom" && rawProxyDocker == "" {
			rawProxyDocker = renderCanonicalDockerRun("proxy", &containerConfigSpec{}, "")
		}
	} else {
		if rawColocatedDocker == "" {
			rawColocatedDocker = renderCanonicalDockerRun("colocated", &containerConfigSpec{}, "")
		}
	}

	// Preserve legacy 00_preflight_and_patch.sh and 01_cluster_env.sh content inside canonical outputs.
	if rawPreflight == "" {
		for _, sec := range sections {
			fn := strings.ToLower(filepath.Base(strings.TrimSpace(sec.Filename)))
			if strings.HasSuffix(fn, ".sh") && strings.Contains(fn, "preflight") && strings.TrimSpace(sec.Content) != "" {
				rawPreflight = strings.TrimSpace(sec.Content)
				break
			}
		}
	}
	if rawDeployCfg == "" {
		for _, sec := range sections {
			fn := strings.ToLower(filepath.Base(strings.TrimSpace(sec.Filename)))
			if fn == "01_cluster_env.sh" && strings.TrimSpace(sec.Content) != "" {
				var envLines []string
				for _, line := range strings.Split(sec.Content, "\n") {
					t := strings.TrimSpace(line)
					if t == "" || strings.HasPrefix(t, "#") {
						continue
					}
					if strings.HasPrefix(t, "export ") {
						envLines = append(envLines, strings.TrimSpace(strings.TrimPrefix(t, "export ")))
					}
				}
				if len(envLines) > 0 {
					rawDeployCfg = strings.Join(envLines, "\n")
				}
				break
			}
		}
	}

	renderStr := func(s, key string) string {
		if s == "" {
			return ""
		}
		out := renderPlaceholders(s, prefillIP, decodeIP, proxyIP, nicName, effWeightDir, effImageURI, pdArtifacts, adaptedMaxLen, targetNodes, targetNPUs, inLen, outLen, conc, targetTTFT, targetTPOT)
		out = applySceneParamOverrides(out, key, req)
		if restrictImage {
			for _, u := range origImages {
				out = strings.ReplaceAll(out, u, effImageURI)
			}
		}
		if restrictWeight {
			for _, u := range origWeights {
				out = strings.ReplaceAll(out, u, effWeightDir)
			}
		}
		return out
	}

	servedModel := ""
	for _, sec := range sections {
		if m := reServedModelName.FindStringSubmatch(sec.Content); len(m) == 2 {
			servedModel = m[1]
			break
		}
	}
	if servedModel == "" {
		if strings.Contains(strings.ToLower(b.ModelName), "deepseek-v4.1-flash") {
			servedModel = "dsv41"
		} else {
			servedModel = strings.ToLower(strings.ReplaceAll(b.ModelCode, " ", "-"))
		}
	}

	visDev := strings.TrimSpace(req.VisibleDevices)
	if visDev == "" {
		visDev = "0-7"
	}
	prefillVis := strings.TrimSpace(req.PrefillVisibleDevices)
	decodeVis := strings.TrimSpace(req.DecodeVisibleDevices)
	if isPDDisaggregatedMode(b.DeployMode) {
		if prefillVis == "" && decodeVis == "" && strings.TrimSpace(req.VisibleDevices) == "" && targetNodes == 1 && targetNPUs >= 2 {
			half := targetNPUs / 2
			prefillVis = fmt.Sprintf("0-%d", half-1)
			decodeVis = fmt.Sprintf("%d-%d", half, targetNPUs-1)
		}
		if prefillVis == "" {
			prefillVis = visDev
		}
		if decodeVis == "" {
			decodeVis = visDev
		}
	}
	shmSize := strings.TrimSpace(req.ShmSize)
	if shmSize == "" {
		shmSize = "512g"
	}
	svcPort := req.ServicePort
	if svcPort <= 0 {
		svcPort = 8000
	}
	proxyPort := req.ProxyPort
	if proxyPort <= 0 {
		proxyPort = 1999
	}
	dpRPCPort := req.DPRPCPort
	if dpRPCPort <= 0 {
		dpRPCPort = 13355
	}
	metaIP := strings.TrimSpace(req.MetaServiceIP)
	if metaIP == "" {
		metaIP = prefillIP
	}
	nvmeDev := strings.TrimSpace(req.DedicatedNVMeDevice)
	if nvmeDev == "" {
		nvmeDev = "/dev/nvme0n1"
	}

	dockerWeightDir := strings.TrimSpace(effWeightDir)
	if dockerWeightDir == "" || isRemoteArchiveURI(dockerWeightDir) {
		dockerWeightDir = "${BUNDLE_ROOT}/weights"
	}
	renderDockerStr := func(s, key string) string {
		if s == "" {
			return ""
		}
		out := renderPlaceholders(s, prefillIP, decodeIP, proxyIP, nicName, dockerWeightDir, effImageURI, pdArtifacts, adaptedMaxLen, targetNodes, targetNPUs, inLen, outLen, conc, targetTTFT, targetTPOT)
		out = applySceneParamOverrides(out, key, req)
		if restrictImage {
			for _, u := range origImages {
				out = strings.ReplaceAll(out, u, effImageURI)
			}
		}
		if restrictWeight {
			for _, u := range origWeights {
				out = strings.ReplaceAll(out, u, dockerWeightDir)
			}
		}
		return out
	}

	deployCtx := &model.BundleDeployContext{
		PrefillHostIP:       prefillIP,
		DecodeHostIP:        decodeIP,
		ProxyHostIP:         proxyIP,
		MetaServiceIP:       metaIP,
		NICName:             nicName,
		WeightDir:             effWeightDir,
		VisibleDevices:        visDev,
		PrefillVisibleDevices: prefillVis,
		DecodeVisibleDevices:  decodeVis,
		ServicePort:         svcPort,
		ProxyPort:           proxyPort,
		DPRPCPort:           dpRPCPort,
		ShmSize:             shmSize,
		DedicatedNVMeDevice: nvmeDev,
		ServedModelName:     servedModel,
		PrefillDockerArgs:   renderDockerStr(rawPrefillDocker, "prefill_docker"),
		DecodeDockerArgs:    renderDockerStr(rawDecodeDocker, "decode_docker"),
		ProxyDockerArgs:     renderDockerStr(rawProxyDocker, "proxy_docker"),
		ColocatedDockerArgs: renderDockerStr(rawColocatedDocker, "colocated_docker"),
		PreflightScript:     renderStr(rawPreflight, "preflight"),
		DeployConfig:        renderStr(rawDeployCfg, "deploy_config"),
	}

	recipeWeightURI := effWeightDir
	if !restrictWeight {
		if isRemoteArchiveURI(req.WeightDir) {
			recipeWeightURI = strings.TrimSpace(req.WeightDir)
		} else if isRemoteArchiveURI(b.WeightURI) {
			recipeWeightURI = strings.TrimSpace(b.WeightURI)
		}
	}

	recipe := &model.DeploymentRecipe{
		RecipeID:           fmt.Sprintf("RCP-%s-%d", b.Code, time.Now().Unix()%10000),
		GeneratedAt:        now,
		SourceBaselineCode: b.Code,
		SourceBaselineID:   b.ID,
		Maturity:           b.Maturity,
		ReuseScope:         b.ReuseScope,
		CustomerName:       b.CustomerName,
		RestrictedItems:    restrictedItems,
		ReplacementGuide:   replacementGuide,
		HostRequirements:   hostReqs,
		VerifyAttachments:  verifyAtts,
		ManualAttachments:  manualAtts,
		ManualDocURL:       manualDocURL,
		PreflightScriptURL: preflightScriptURL,
		VerifyScriptURL:    verifyScriptURL,
		WeightDistribution: weightDist,
		KVTransferBackend:  kvBackend,
		MultiNodeLauncher:  multiNodeLauncher,
		InterNodeNetwork:   interNodeNet,
		DeployContext:      deployCtx,
		ModelName:          b.ModelName,
		ModelVariant:       b.ModelVariant,
		TargetHardware:     targetHwSummary,
		DeployMode:         b.DeployMode,
		ProxyMode:          effectiveProxyMode,
		PDArtifacts:        pdArtifacts,
		TopologySummary:    b.TopologySummary,
		EngineSummary:      fmt.Sprintf("%s %s (%s)", b.EngineName, b.EngineVersion, b.CANNVersion),
		ImageURI:           effImageURI,
		WeightURI:          recipeWeightURI,
		Quantization:       b.Quantization,
		KVCacheDtype:       b.KVCacheDtype,
		ExpectedTTFTMS:     b.TTFTP90MS,
		ExpectedTPOTMS:     b.TPOTP90MS,
		ExpectedThroughput: b.TotalThroughputTPS,
		SLAFeasibility:     cand.SLAFeasibility,
		Prerequisites:      prereqs,
		RiskWarnings:       risks,
		AdaptedParams:      adapted,
		Sections:           sections,
	}
	recipeV2Card := targetCard
	if strings.TrimSpace(b.ChipModel) != "" && (recipeV2Card == nil || !strings.EqualFold(strings.TrimSpace(recipeV2Card.ChipModel), strings.TrimSpace(b.ChipModel))) {
		for i := range cards {
			if strings.EqualFold(strings.TrimSpace(cards[i].ChipModel), strings.TrimSpace(b.ChipModel)) {
				c := cards[i]
				recipeV2Card = &c
				break
			}
		}
	}
	recipe.RecipeV2 = BuildRecipeV2(recipe, &b, recipeV2Card)
	recipe.RecipeYAML = MarshalRecipeV2YAML(recipe.RecipeV2)
	return recipe
}

func nextPowerOfTwoStep(v int) int {
	steps := []int{8192, 16384, 32768, 65536, 131072, 262144, 524288, 1048576}
	for _, s := range steps {
		if v <= s {
			return s
		}
	}
	return 1048576
}

type containerConfigItem struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type containerConfigSpec struct {
	ViewMode       string                `json:"view_mode,omitempty"`
	CustomOverride bool                  `json:"custom_override"`
	ExtraItems     []containerConfigItem `json:"extra_items,omitempty"`
	CustomScript   string                `json:"custom_script,omitempty"`
}

// renderCanonicalDockerRun synthesizes a single-line docker run command from
// Ascend standard conventions + non-convention delta items, or returns the
// explicit custom override / legacy script when present.
func renderCanonicalDockerRun(role string, cfg *containerConfigSpec, legacyRaw string) string {
	if cfg != nil && cfg.CustomOverride && strings.TrimSpace(cfg.CustomScript) != "" {
		return strings.TrimSpace(cfg.CustomScript)
	}
	if cfg == nil && strings.TrimSpace(legacyRaw) != "" {
		return strings.TrimSpace(legacyRaw)
	}
	if cfg == nil {
		return ""
	}
	isProxy := role == "proxy"
	isMemcache := role == "memcache" || role == "kv_pool"
	type canonFlag struct {
		key   string
		token string
	}
	canon := []canonFlag{
		{key: "--net", token: "--net=host"},
	}
	if !isProxy {
		canon = append(canon,
			canonFlag{key: "--shm-size", token: "--shm-size={{SHM_SIZE}}"},
			canonFlag{key: "--ulimit-memlock", token: "--ulimit memlock=-1:-1"},
		)
	}
	canon = append(canon, canonFlag{key: "--env-file", token: "--env-file ${BUNDLE_ROOT}/config/cluster.env"})
	if !isProxy {
		canon = append(canon, canonFlag{key: "--driver-mount", token: "-v /usr/local/Ascend/driver:/usr/local/Ascend/driver"})
	}
	if !isProxy && !isMemcache {
		canon = append(canon, canonFlag{key: "--weight-mount", token: "-v {{WEIGHT_DIR}}:/models:ro"})
	}
	canon = append(canon, canonFlag{key: "--bundle-mount", token: "-v ${BUNDLE_ROOT}:/opt/ascend-bundle:ro"})

	singleVal := map[string]bool{
		"--net": true, "--network": true, "--shm-size": true,
		"--ipc": true, "--pid": true, "--name": true,
		"--restart": true, "--entrypoint": true,
	}
	var extras []string
	for _, it := range cfg.ExtraItems {
		k := strings.TrimSpace(it.Key)
		v := strings.TrimSpace(it.Value)
		if k == "" {
			continue
		}
		normK := k
		if k == "--network" {
			normK = "--net"
		}
		if singleVal[k] {
			tok := k
			if v != "" {
				if k == "--shm-size" || k == "--net" || k == "--network" {
					tok = k + "=" + v
				} else {
					tok = k + " " + v
				}
			}
			replaced := false
			for i := range canon {
				if canon[i].key == normK {
					canon[i].token = tok
					replaced = true
					break
				}
			}
			if !replaced {
				extras = append(extras, tok)
			}
		} else if v != "" {
			extras = append(extras, k+" "+v)
		} else {
			extras = append(extras, k)
		}
	}

	parts := []string{"docker run -itd"}
	for _, c := range canon {
		parts = append(parts, c.token)
	}
	parts = append(parts, extras...)
	parts = append(parts, "{{IMAGE_URI}} bash")
	return strings.Join(parts, " ")
}

func renderPlaceholders(content, prefillIP, decodeIP, proxyIP, nicName, weightDir, imageURI string, pd *model.PDArtifactsSummary, maxModelLen, nodes, npus, inLen, outLen, conc int, targetTTFT, targetTPOT float64) string {
	prefillImg := imageURI
	decodeImg := imageURI
	proxyImg := imageURI
	prefillWeight := weightDir
	decodeWeight := weightDir
	if pd != nil {
		if pd.PrefillImage != "" {
			prefillImg = pd.PrefillImage
		}
		if pd.DecodeImage != "" {
			decodeImg = pd.DecodeImage
		}
		if pd.ProxyImage != "" {
			proxyImg = pd.ProxyImage
		}
		if pd.PrefillWeight != "" {
			prefillWeight = pd.PrefillWeight
		}
		if pd.DecodeWeight != "" {
			decodeWeight = pd.DecodeWeight
		}
	}
	r := strings.NewReplacer(
		"{{PREFILL_HOST_IP}}", prefillIP,
		"{{DECODE_HOST_IP}}", decodeIP,
		"{{PROXY_HOST_IP}}", proxyIP,
		"{{NIC_NAME}}", nicName,
		"{{WEIGHT_DIR}}", weightDir,
		"{{PREFILL_WEIGHT_DIR}}", prefillWeight,
		"{{DECODE_WEIGHT_DIR}}", decodeWeight,
		"{{IMAGE_URI}}", imageURI,
		"{{PREFILL_IMAGE_URI}}", prefillImg,
		"{{DECODE_IMAGE_URI}}", decodeImg,
		"{{PROXY_IMAGE_URI}}", proxyImg,
		"{{MAX_MODEL_LEN}}", fmt.Sprintf("%d", maxModelLen),
		"{{NODE_COUNT}}", fmt.Sprintf("%d", nodes),
		"{{TOTAL_NPUS}}", fmt.Sprintf("%d", npus),
		"{{INPUT_LEN}}", fmt.Sprintf("%d", inLen),
		"{{OUTPUT_LEN}}", fmt.Sprintf("%d", outLen),
		"{{CONCURRENCY}}", fmt.Sprintf("%d", conc),
		"{{TARGET_TTFT_MS}}", fmt.Sprintf("%.1f", targetTTFT),
		"{{TARGET_TPOT_MS}}", fmt.Sprintf("%.1f", targetTPOT),
	)
	return r.Replace(content)
}

func buildRecipeSections(
	req model.RecommendRequest,
	b model.ScenarioBaseline,
	deliverables []model.Deliverable,
	prefillIP, decodeIP, proxyIP, nicName, weightDir, targetChip string,
	targetNodes, targetNPUs, inLen, outLen, conc int,
	targetTTFT, targetTPOT float64,
	adaptedMaxLen int,
	cand model.MatchCandidate,
	pd *model.PDArtifactsSummary,
) []model.RecipeSection {
	var sections []model.RecipeSection

	// 1. Always render historical deliverables with live placeholder substitution
	hasBenchmark := false
	hasSmoke := false
	for _, d := range deliverables {
		// When customer supplies custom Proxy, omit standalone proxy_router deliverables
		if pd != nil && pd.ProxyMode == "custom" && d.Category == "proxy_router" {
			continue
		}
		rendered := renderPlaceholders(d.Content, prefillIP, decodeIP, proxyIP, nicName, weightDir, b.ImageURI, pd, adaptedMaxLen, targetNodes, targetNPUs, inLen, outLen, conc, targetTTFT, targetTPOT)
		if d.Category == "sla_benchmark" {
			hasBenchmark = true
		}
		if d.Category == "smoke_test" {
			hasSmoke = true
		}
		sections = append(sections, model.RecipeSection{
			Key:         fmt.Sprintf("del_%d_%s", d.ID, d.Category),
			Title:       d.Title,
			Filename:    d.Filename,
			Format:      d.Format,
			Description: d.Description,
			Content:     rendered,
			Executable:  d.Format == "bash",
		})
	}

	// 2. Append tailored Smoke Test if baseline lacked one
	if !hasSmoke {
		sections = append(sections, model.RecipeSection{
			Key:         "auto_smoke_test",
			Title:       "健康检查与烟测验证",
			Filename:    "05_smoke_test.sh",
			Format:      "bash",
			Description: "核验服务端口健康状态与基础推理正确性（输出为标准英文日志）",
			Executable:  true,
			Content: fmt.Sprintf(`#!/usr/bin/env bash
set -euo pipefail
ENDPOINT="${SERVICE_URL:-${ENDPOINT:-http://%s:${SERVICE_PORT:-8000}}}"
MODEL_NAME="${SERVED_MODEL_NAME:-${MODEL_NAME:-%s}}"

echo "[INFO] Checking service health at ${ENDPOINT}/health ..."
curl --noproxy '*' --fail -s "${ENDPOINT}/health" && echo " -> OK"

echo "[INFO] Running chat completion smoke test against model=${MODEL_NAME} ..."
RESP=$(curl --noproxy '*' -sS -w "\n%%{http_code}" "${ENDPOINT}/v1/chat/completions" \
  -H "Content-Type: application/json" \
  -d "{
    \"model\": \"${MODEL_NAME}\",
    \"messages\": [{\"role\": \"user\", \"content\": \"What is 17*19? Return only the integer.\"}],
    \"temperature\": 0,
    \"max_tokens\": 32
  }")
HTTP_CODE="$(printf '%%s' "${RESP}" | tail -n 1)"
BODY="$(printf '%%s' "${RESP}" | sed '$d')"
echo "[INFO] HTTP status: ${HTTP_CODE}"
echo "[INFO] Raw response: ${BODY}"
if [ "${HTTP_CODE}" != "200" ]; then
  echo "[FAIL] Smoke test HTTP error: ${HTTP_CODE}"
  exit 1
fi
python3 - "${BODY}" <<'PYEOF'
import json, sys
data = json.loads(sys.argv[1])
choices = data.get("choices") or []
if not choices:
    print("[FAIL] Response contains no choices.")
    sys.exit(1)
msg = choices[0].get("message") or {}
text = (msg.get("content") or choices[0].get("text") or "").strip()
print(f"[PASS] Smoke test succeeded. Output: {text!r}")
PYEOF
`, prefillIP, b.ModelCode),
		})
	}

	// 3. Always generate a customized Target-SLA Benchmark verification script bound to this exact request!
	routerPort := b.ParallelConfig.RouterPort
	if routerPort == 0 {
		routerPort = 8000
	}
	proxyDemoSnippet := ""
	benchTitle := "目标 SLA 自动化压测验收脚本（已按本次输入定制）"
	benchDesc := fmt.Sprintf("直接按 %d输入/%d输出、并发 %d、门禁 TTFT<%.0fms & TPOT<%.1fms 生成的可执行验收脚本", inLen, outLen, conc, targetTTFT, targetTPOT)
	if pd != nil && pd.ProxyMode == "custom" {
		benchTitle = "目标 SLA 验收脚本（含 Proxy Demo 编排 P/D）"
		benchDesc = "客户自定义 Proxy 模式：内置轻量 Proxy Demo 编排 Prefill/Decode 节点，完成端到端 SLA 压测验收"
		orchComment := ""
		if pd.ProxyOrchestrationAPI != "" {
			orchComment = fmt.Sprintf("# Proxy Orchestration API : %s\n", pd.ProxyOrchestrationAPI)
		}
		proxyDemoSnippet = fmt.Sprintf(`
# ------------------------------------------------------------------------------
# Custom Proxy Demo Orchestrator (Customer provides production Proxy separately)
# Launches a lightweight local Proxy Demo fronting P (%s) and D (%s).
%s# ------------------------------------------------------------------------------
PREFILL_URL="${PREFILL_URL:-http://%s:8100}"
DECODE_URL="${DECODE_URL:-http://%s:8200}"
PROXY_DEMO_PORT="${PROXY_DEMO_PORT:-%d}"

echo "[INFO] Starting lightweight Proxy Demo orchestrating P=${PREFILL_URL} and D=${DECODE_URL} ..."
python3 - <<PYEOF &
import http.server, json, urllib.request
PREFILL, DECODE = "${PREFILL_URL}", "${DECODE_URL}"
class ProxyDemoHandler(http.server.BaseHTTPRequestHandler):
    def do_POST(self):
        length = int(self.headers.get("Content-Length", "0"))
        body = self.rfile.read(length)
        payload = json.loads(body or b"{}")
        # Step 1: Prefill pass (max_tokens=1) to populate KV cache
        pf_req = dict(payload, max_tokens=1, stream=False)
        req1 = urllib.request.Request(PREFILL + self.path, data=json.dumps(pf_req).encode(), headers={"Content-Type": "application/json"})
        with urllib.request.urlopen(req1) as r1:
            r1.read()
        # Step 2: Decode pass for full completion
        req2 = urllib.request.Request(DECODE + self.path, data=body, headers={"Content-Type": "application/json"})
        with urllib.request.urlopen(req2) as r2:
            resp = r2.read()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.end_headers()
        self.wfile.write(resp)
http.server.ThreadingHTTPServer(("0.0.0.0", ${PROXY_DEMO_PORT}), ProxyDemoHandler).serve_forever()
PYEOF
PROXY_DEMO_PID=$!
trap 'kill ${PROXY_DEMO_PID} 2>/dev/null || true' EXIT
sleep 1
ENDPOINT="http://127.0.0.1:${PROXY_DEMO_PORT}"
`, prefillIP, decodeIP, orchComment, prefillIP, decodeIP, routerPort)
	}
	benchScript := fmt.Sprintf(`#!/usr/bin/env bash
# ==============================================================================
# ModBaseLib Auto-Generated Target SLA Verification Script
# Source Baseline : %s (%s)
# Target Hardware : %s (%d nodes, %d NPUs)
# Target Workload : Input=%d tokens, Output=%d tokens, Concurrency=%d
# Target SLA      : TTFT P90 < %.1f ms, TPOT P90 < %.1f ms
# ==============================================================================
set -euo pipefail

ENDPOINT="${ENDPOINT:-http://%s:%d}"
%sMODEL_NAME="${MODEL_NAME:-%s}"
INPUT_LEN=%d
OUTPUT_LEN=%d
CONCURRENCY=%d
NUM_PROMPTS=$((CONCURRENCY * 4))
TARGET_TTFT_MS=%.1f
TARGET_TPOT_MS=%.1f
RESULT_JSON="sla_verify_result.json"

echo "[INFO] Starting SLA benchmark against ${ENDPOINT} ..."
echo "[INFO] Workload: input=${INPUT_LEN}, output=${OUTPUT_LEN}, concurrency=${CONCURRENCY}, prompts=${NUM_PROMPTS}"
echo "[INFO] SLA Gates: TTFT_P90 < ${TARGET_TTFT_MS} ms, TPOT_P90 < ${TARGET_TPOT_MS} ms"

vllm bench serve \
  --backend openai-chat \
  --base-url "${ENDPOINT}" \
  --endpoint /v1/chat/completions \
  --model "${MODEL_NAME}" \
  --dataset-name random \
  --random-input-len "${INPUT_LEN}" \
  --random-output-len "${OUTPUT_LEN}" \
  --max-concurrency "${CONCURRENCY}" \
  --num-prompts "${NUM_PROMPTS}" \
  --ignore-eos \
  --save-result \
  --result-filename "${RESULT_JSON}"

python3 - <<'PYEOF'
import json, sys

with open("sla_verify_result.json") as f:
    data = json.load(f)

ttft_p90 = float(data.get("p90_ttft_ms", data.get("mean_ttft_ms", 0)))
tpot_p90 = float(data.get("p90_tpot_ms", data.get("mean_tpot_ms", 0)))
tps = float(data.get("output_throughput", 0))
target_ttft = float(%0.1f)
target_tpot = float(%0.1f)

print("============================================================")
print(f"[REPORT] Measured TTFT P90 : {ttft_p90:.2f} ms (Target < {target_ttft:.1f} ms)")
print(f"[REPORT] Measured TPOT P90 : {tpot_p90:.2f} ms (Target < {target_tpot:.1f} ms)")
print(f"[REPORT] Output Throughput : {tps:.2f} tokens/s")
print("============================================================")

ttft_ok = ttft_p90 <= target_ttft
tpot_ok = tpot_p90 <= target_tpot
if ttft_ok and tpot_ok:
    print("[VERDICT] PASS - Target SLA achieved. Ready for commercial handoff.")
    sys.exit(0)
else:
    print("[VERDICT] FAIL - SLA gap detected. Please record run in ModBaseLib and fork for tuning.")
    sys.exit(2)
PYEOF
`, b.Code, b.Title, targetChip, targetNodes, targetNPUs, inLen, outLen, conc, targetTTFT, targetTPOT,
		proxyIP, routerPort, proxyDemoSnippet, b.ModelCode, inLen, outLen, conc, targetTTFT, targetTPOT, targetTTFT, targetTPOT)

	if hasBenchmark && !(pd != nil && pd.ProxyMode == "custom") {
		benchTitle = "本次场景定制 SLA 验收压测脚本"
	}
	sections = append(sections, model.RecipeSection{
		Key:         "custom_sla_verify",
		Title:       benchTitle,
		Filename:    "06_verify_target_sla.sh",
		Format:      "bash",
		Description: benchDesc,
		Content:     benchScript,
		Executable:  true,
	})

	// 4. Append a tailored Gap & Tuning Advisory Markdown report
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# Ascend Deployment & Tuning Advisory (%s)\n\n", b.Code))
	sb.WriteString(fmt.Sprintf("- **Matched Baseline**: `%s` (Score: `%.1f/100`, Grade: `%s`)\n", b.Code, cand.TotalScore, cand.MatchGrade))
	sb.WriteString(fmt.Sprintf("- **Target Hardware**: %s (%d nodes / %d NPUs)\n", targetChip, targetNodes, targetNPUs))
	sb.WriteString(fmt.Sprintf("- **Target Workload**: %d input / %d output, Concurrency %d\n", inLen, outLen, conc))
	sb.WriteString(fmt.Sprintf("- **SLA Gate**: TTFT < %.1f ms, TPOT < %.1f ms (Feasibility: `%s`)\n\n", targetTTFT, targetTPOT, cand.SLAFeasibility))
	sb.WriteString("## Gap Analysis\n\n")
	if len(cand.Gaps) == 0 {
		sb.WriteString("No critical gap detected against historical commercial baseline.\n\n")
	} else {
		for _, g := range cand.Gaps {
			sb.WriteString(fmt.Sprintf("- **[%s | %s]** Requested `%s` vs Baseline `%s`\n  - Impact: %s\n  - Action: %s\n",
				strings.ToUpper(g.Severity), g.Dimension, g.Requested, g.BaselineVal, g.Impact, g.Action))
		}
		sb.WriteString("\n")
	}
	sb.WriteString("## Tuning Recommendations\n\n")
	for _, h := range cand.TuningHints {
		sb.WriteString("- " + h + "\n")
	}

	sections = append(sections, model.RecipeSection{
		Key:         "advisory_md",
		Title:       "差距分析与二次调优指南",
		Filename:    "07_gap_and_tuning_advisory.md",
		Format:      "markdown",
		Description: "基于历史基线与当前需求的差距分析报告与昇腾调优抓手清单",
		Content:     sb.String(),
		Executable:  false,
	})

	for i := range sections {
		sections[i].Content = applySceneParamOverrides(sections[i].Content, sections[i].Key+" "+sections[i].Filename, req)
	}
	return sections
}

type bundleEntry struct {
	rel  string
	data []byte
	mode int64
}

type bundleManifestFile struct {
	Path       string `json:"path"`
	SHA256     string `json:"sha256"`
	SizeBytes  int    `json:"size_bytes"`
	Executable bool   `json:"executable"`
}

type bundleManifest struct {
	BundleSchemaVersion     string                  `json:"bundle_schema_version"`
	RecipeID                string                  `json:"recipe_id"`
	SourceBaselineCode      string                  `json:"source_baseline_code"`
	GeneratedAt             string                  `json:"generated_at"`
	Maturity                string                  `json:"maturity,omitempty"`
	ModelName               string                  `json:"model_name"`
	ModelVariant            string                  `json:"model_variant,omitempty"`
	TargetHardware          string                  `json:"target_hardware"`
	DeployMode              string                  `json:"deploy_mode"`
	ProxyMode               string                  `json:"proxy_mode"`
	ReuseScope              string                  `json:"reuse_scope,omitempty"`
	CustomerName            string                  `json:"customer_name,omitempty"`
	RestrictedItems         []string                `json:"restricted_items,omitempty"`
	FromSimulation          bool                       `json:"from_simulation"`
	HostRequirements        *model.HostEnvRequirements `json:"host_requirements,omitempty"`
	EditableFiles           []string                   `json:"editable_files"`
	HasUnreplacedPlaceholders bool                  `json:"has_unreplaced_placeholders"`
	UnresolvedPlaceholders  []string                `json:"unresolved_placeholders"`
	Files                   []bundleManifestFile    `json:"files"`
}

func yamlQuote(s string) string {
	b, _ := json.Marshal(s)
	return string(b)
}

func buildRecipeYAML(recipe *model.DeploymentRecipe) string {
	if recipe != nil && strings.TrimSpace(recipe.RecipeYAML) != "" {
		return recipe.RecipeYAML
	}
	v2 := recipe.RecipeV2
	if v2 == nil {
		v2 = BuildRecipeV2(recipe, nil, nil)
	}
	return MarshalRecipeV2YAML(v2)
}

func buildBundleManifest(recipe *model.DeploymentRecipe, entries []bundleEntry) ([]byte, error) {
	proxyMode := strings.ToLower(strings.TrimSpace(recipe.ProxyMode))
	if proxyMode != "custom" {
		proxyMode = "bundled"
	}
	unresolvedSet := map[string]bool{}
	files := make([]bundleManifestFile, 0, len(entries))
	for _, e := range entries {
		sum := sha256.Sum256(e.data)
		files = append(files, bundleManifestFile{
			Path:       e.rel,
			SHA256:     hex.EncodeToString(sum[:]),
			SizeBytes:  len(e.data),
			Executable: (e.mode & 0o111) != 0,
		})
		for _, m := range reUnresolvedPlaceholder.FindAllString(string(e.data), -1) {
			unresolvedSet[m] = true
		}
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	unresolved := make([]string, 0, len(unresolvedSet))
	for k := range unresolvedSet {
		unresolved = append(unresolved, k)
	}
	sort.Strings(unresolved)

	m := bundleManifest{
		BundleSchemaVersion:       "1.0",
		RecipeID:                  recipe.RecipeID,
		SourceBaselineCode:        recipe.SourceBaselineCode,
		GeneratedAt:               recipe.GeneratedAt,
		Maturity:                  recipe.Maturity,
		ModelName:                 recipe.ModelName,
		ModelVariant:              recipe.ModelVariant,
		TargetHardware:            recipe.TargetHardware,
		DeployMode:                recipe.DeployMode,
		ProxyMode:                 proxyMode,
		ReuseScope:                recipe.ReuseScope,
		CustomerName:              recipe.CustomerName,
		RestrictedItems:           recipe.RestrictedItems,
		FromSimulation:            recipe.FromSimulation,
		HostRequirements:          recipe.HostRequirements,
		EditableFiles:             []string{"config/cluster.env"},
		HasUnreplacedPlaceholders: len(unresolved) > 0,
		UnresolvedPlaceholders:    unresolved,
		Files:                     files,
	}
	return json.MarshalIndent(m, "", "  ")
}

// BuildBundleTarGz packages a DeploymentRecipe into an executable .tar.gz archive in memory.
func BuildBundleTarGz(recipe *model.DeploymentRecipe) ([]byte, error) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)

	rootDir := recipe.RecipeID
	custNotice := ""
	if recipe.ReuseScope == "customer_specific" {
		custLabel := recipe.CustomerName
		if custLabel == "" {
			custLabel = "客户私有"
		}
		custNotice = fmt.Sprintf("> **⚠️ 受限交付件替换提示（客户定制：%s）**\n> - 受限项：%s\n", custLabel, strings.Join(recipe.RestrictedItems, ", "))
		if recipe.ReplacementGuide != "" {
			custNotice += fmt.Sprintf("> - 替代指引：%s\n", recipe.ReplacementGuide)
		}
		custNotice += "\n"
	}
	readme := fmt.Sprintf(`# Ascend Inference Deployment Bundle: %s

%s- Generated At : %s
- Source Base  : %s
- Model        : %s (%s)
- Hardware     : %s
- Deploy Mode  : %s (%s)
- Engine Stack : %s
- Image URI    : %s
- Weight Path  : %s

## Quick Start (One-Click Deployment & Lifecycle)
` + "```bash" + `
# Dry-run the entire pipeline (contract checks + runtime overrides + verify_report.json)
./deploy.sh --dry-run

# Full 1-click deployment (00 preflight -> 01 pull -> 02 containers -> 03 services -> 04 health check)
./deploy.sh up

# Individual lifecycle actions
./deploy.sh preflight                 # Contract gates (placeholders + SHA256) + host checks
./deploy.sh prepare                   # Pull images & weights (or --offline-dir /path/to/offline)
./deploy.sh verify                    # Run L1->L3 health & smoke check -> verify_report.json
./deploy.sh status                    # Show container status
./deploy.sh logs --role prefill       # Tail service logs
./deploy.sh down                      # Stop & remove managed containers

# Resume from a specific step (after updating ONLY config/cluster.env)
./deploy.sh up --from-step 2

# Offline / air-gapped deployment (expects images/*.tar and weights/ under offline dir)
./deploy.sh up --offline-dir /mnt/offline-bundle
` + "```" + `

## Directory Structure
` + "```text" + `
.
├── manifest.json                 # Strong contract: schema, SHA256 integrity, placeholder & host metadata
├── recipe.yaml                   # Immutable recipe spec (host-independent model/topology/SLA/artifacts)
├── deploy.sh                     # Unified lifecycle entry (up/preflight/prepare/verify/status/logs/down)
├── README_DEPLOY.md              # Quick-start delivery guide
├── config/
│   └── cluster.env               # ONLY file operators need to edit for target environment overrides
├── scripts/
│   ├── 00_preflight.sh           # Step 0: Placeholder + SHA256 gates + host preflight checks
│   ├── 01_pull_artifacts.sh      # Step 1: Online pull or --offline-dir image load & weight sync
│   ├── 02_run_containers.sh      # Step 2: Launch P/D/Proxy containers (reads overrides from cluster.env)
│   ├── 03_start_services.sh      # Step 3: Execute role entrypoints inside containers
│   └── 04_health_check.sh        # Step 4: L1->L3 checks & structured verify_report.json output
├── entrypoints/                  # In-container role entrypoints (unnumbered, invoked by 03_start_services.sh)
├── tests/                        # Smoke, SLA benchmark, accuracy scripts & uploaded test attachments
└── docs/                         # Advisories, deployment manuals & docs/proxy/ interface docs
` + "```" + `

## Execution Order (Recommended)
`, recipe.RecipeID, custNotice, recipe.GeneratedAt, recipe.SourceBaselineCode, recipe.ModelName, recipe.ModelVariant,
		recipe.TargetHardware, recipe.DeployMode, recipe.TopologySummary, recipe.EngineSummary, recipe.ImageURI, recipe.WeightURI)

	readmeIdx := 1
	for _, sec := range recipe.Sections {
		if isRedundantBundleSection(sec) {
			continue
		}
		readme += fmt.Sprintf("%d. `%s` - %s\n", readmeIdx, bundleSectionRelPath(sec), sec.Title)
		readmeIdx++
	}
	readme += "\n## Prerequisites\n"
	for _, p := range recipe.Prerequisites {
		readme += "- " + p + "\n"
	}
	if len(recipe.RiskWarnings) > 0 {
		readme += "\n## High-Risk Warnings & Constraints\n"
		for _, rw := range recipe.RiskWarnings {
			readme += "- " + rw + "\n"
		}
	}
	if hr := recipe.HostRequirements; hr != nil {
		var hLines []string
		if strings.TrimSpace(hr.NPUDriverHDK) != "" {
			hLines = append(hLines, "- Version: "+strings.TrimSpace(hr.NPUDriverHDK))
		}
		if strings.TrimSpace(hr.NPUDriverHDKURI) != "" {
			hLines = append(hLines, "- Archive URI: "+strings.TrimSpace(hr.NPUDriverHDKURI))
		}
		if len(hLines) > 0 {
			readme += "\n## Host Base Package (Ascend HDK / NPU Driver & Firmware)\n" + strings.Join(hLines, "\n") + "\n"
		}
	}
	if recipe.PDArtifacts != nil && (recipe.PDArtifacts.ProxyInterfaceDocURL != "" || len(recipe.PDArtifacts.ProxyInterfaceDocs) > 0) {
		readme += "\n## P/D Orchestration Interface for Customer Proxy\n"
		if recipe.PDArtifacts.ProxyOrchestrationAPI != "" {
			readme += "- Interface: " + recipe.PDArtifacts.ProxyOrchestrationAPI + "\n"
		}
		if recipe.PDArtifacts.ProxyInterfaceDocURL != "" {
			readme += "- Interface Doc URL: " + recipe.PDArtifacts.ProxyInterfaceDocURL + "\n"
		}
		for _, att := range recipe.PDArtifacts.ProxyInterfaceDocs {
			safe := filepath.Base(strings.TrimSpace(att.Filename))
			if safe != "" && safe != "." {
				readme += fmt.Sprintf("- `docs/proxy/%s`\n", safe)
			}
		}
	}
	if recipe.PreflightScriptURL != "" {
		readme += "\n## Host Preflight Script URL\n- " + recipe.PreflightScriptURL + "\n"
	}
	if recipe.VerifyScriptURL != "" {
		readme += "\n## Verification Scripts URL\n- " + recipe.VerifyScriptURL + "\n"
	}
	if recipe.ManualDocURL != "" || len(recipe.ManualAttachments) > 0 {
		readme += "\n## Deployment & Verification Manual\n"
		if recipe.ManualDocURL != "" {
			readme += "- Online Manual: " + recipe.ManualDocURL + "\n"
		}
		for _, att := range recipe.ManualAttachments {
			safe := filepath.Base(strings.TrimSpace(att.Filename))
			if safe != "" && safe != "." {
				readme += fmt.Sprintf("- `docs/%s`\n", safe)
			}
		}
	}

	var entries []bundleEntry
	entries = append(entries, bundleEntry{rel: "README_DEPLOY.md", data: []byte(readme), mode: 0o644})
	entries = append(entries, bundleEntry{rel: "recipe.yaml", data: []byte(buildRecipeYAML(recipe)), mode: 0o644})

	seenRel := map[string]bool{
		"README_DEPLOY.md": true,
		"recipe.yaml":      true,
	}
	for _, sec := range recipe.Sections {
		if isRedundantBundleSection(sec) {
			continue
		}
		mode := int64(0o644)
		if sec.Executable || strings.HasSuffix(sec.Filename, ".sh") {
			mode = 0o755
		}
		rel := bundleSectionRelPath(sec)
		if seenRel[rel] {
			fn := filepath.Base(strings.TrimSpace(sec.Filename))
			if strings.HasPrefix(rel, "entrypoints/") && fn != "" && !seenRel["entrypoints/"+fn] {
				rel = "entrypoints/" + fn
			} else {
				continue
			}
		}
		seenRel[rel] = true
		content := sec.Content
		if strings.HasPrefix(rel, "entrypoints/") {
			content = stripLegacyEnvSource(content)
		}
		entries = append(entries, bundleEntry{rel: rel, data: []byte(content), mode: mode})
	}
	for _, att := range recipe.VerifyAttachments {
		safe := filepath.Base(strings.TrimSpace(att.Filename))
		if safe == "" || safe == "." {
			continue
		}
		raw := []byte(att.Content)
		if att.Encoding == "base64" {
			if decoded, err := base64.StdEncoding.DecodeString(att.Content); err == nil {
				raw = decoded
			}
		}
		mode := int64(0o644)
		if strings.HasSuffix(strings.ToLower(safe), ".sh") {
			mode = 0o755
		}
		entries = append(entries, bundleEntry{rel: "tests/" + safe, data: raw, mode: mode})
	}
	for _, att := range recipe.ManualAttachments {
		safe := filepath.Base(strings.TrimSpace(att.Filename))
		if safe == "" || safe == "." {
			continue
		}
		raw := []byte(att.Content)
		if att.Encoding == "base64" {
			if decoded, err := base64.StdEncoding.DecodeString(att.Content); err == nil {
				raw = decoded
			}
		}
		entries = append(entries, bundleEntry{rel: "docs/" + safe, data: raw, mode: 0o644})
	}

	if recipe.PDArtifacts != nil {
		for _, att := range recipe.PDArtifacts.ProxyInterfaceDocs {
			safe := filepath.Base(strings.TrimSpace(att.Filename))
			if safe == "" || safe == "." {
				continue
			}
			raw := []byte(att.Content)
			if att.Encoding == "base64" {
				if decoded, err := base64.StdEncoding.DecodeString(att.Content); err == nil {
					raw = decoded
				}
			}
			entries = append(entries, bundleEntry{rel: "docs/proxy/" + safe, data: raw, mode: 0o644})
		}
	}

	// Generate standardized 1-click deployment layout
	clusterEnv, deployAll, s00, s01, s02, s03, s04 := buildOneClickScripts(recipe)
	generatedFiles := []bundleEntry{
		{rel: "config/cluster.env", data: []byte(clusterEnv), mode: 0o644},
		{rel: "deploy.sh", data: []byte(deployAll), mode: 0o755},
		{rel: "scripts/00_preflight.sh", data: []byte(s00), mode: 0o755},
		{rel: "scripts/01_pull_artifacts.sh", data: []byte(s01), mode: 0o755},
		{rel: "scripts/02_run_containers.sh", data: []byte(s02), mode: 0o755},
		{rel: "scripts/03_start_services.sh", data: []byte(s03), mode: 0o755},
		{rel: "scripts/04_health_check.sh", data: []byte(s04), mode: 0o755},
		{rel: "tests/.gitkeep", data: nil, mode: 0o644},
		{rel: "docs/.gitkeep", data: nil, mode: 0o644},
	}
	entries = append(entries, generatedFiles...)

	// Deduplicate by rel path (later generated canonical files win if any collision exists).
	dedup := make([]bundleEntry, 0, len(entries))
	idxByRel := make(map[string]int, len(entries))
	for _, e := range entries {
		if idx, exists := idxByRel[e.rel]; exists {
			dedup[idx] = e
			continue
		}
		idxByRel[e.rel] = len(dedup)
		dedup = append(dedup, e)
	}
	entries = dedup

	manifestBytes, err := buildBundleManifest(recipe, entries)
	if err != nil {
		return nil, err
	}
	entries = append(entries, bundleEntry{rel: "manifest.json", data: manifestBytes, mode: 0o644})

	for _, e := range entries {
		if err := addTarFile(tw, rootDir+"/"+e.rel, e.data, e.mode); err != nil {
			return nil, err
		}
	}

	if err := tw.Close(); err != nil {
		return nil, err
	}
	if err := gz.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func shellSingleQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", "'\"'\"'") + "'"
}

func isPDMode(deployMode string) bool {
	m := strings.ToLower(strings.TrimSpace(deployMode))
	return strings.Contains(m, "pd-disagg") || strings.Contains(m, "pd-memcache") || strings.Contains(m, "pd分离")
}

func parseExtraEnvLines(raw string) []string {
	var out []string
	seen := map[string]bool{}
	for _, line := range strings.Split(raw, "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "#") {
			continue
		}
		t = strings.TrimPrefix(t, "export ")
		var k, v string
		if idx := strings.Index(t, "="); idx > 0 {
			k = strings.TrimSpace(t[:idx])
			v = strings.TrimSpace(t[idx+1:])
		} else if idx := strings.Index(t, ":"); idx > 0 {
			k = strings.TrimSpace(t[:idx])
			v = strings.TrimSpace(t[idx+1:])
		} else {
			continue
		}
		v = strings.Trim(v, `"'`)
		if !reEnvAssign.MatchString(k) || seen[k] {
			continue
		}
		seen[k] = true
		out = append(out, fmt.Sprintf("%s=%s", k, shellSingleQuote(v)))
	}
	return out
}

func isRedundantBundleSection(sec model.RecipeSection) bool {
	low := strings.ToLower(filepath.Base(strings.TrimSpace(sec.Filename)))
	if low == "01_cluster_env.sh" || low == "00_preflight_and_patch.sh" {
		return true
	}
	if strings.HasSuffix(low, ".sh") && strings.Contains(low, "preflight") {
		return true
	}
	return false
}

func stripLegacyEnvSource(content string) string {
	var out []string
	for _, line := range strings.Split(content, "\n") {
		t := strings.TrimSpace(line)
		if strings.Contains(t, "01_cluster_env.sh") && (strings.HasPrefix(t, "source ") || strings.HasPrefix(t, ". ")) {
			continue
		}
		out = append(out, line)
	}
	return strings.Join(out, "\n")
}

func bundleSectionRelPath(sec model.RecipeSection) string {
	fn := filepath.Base(strings.TrimSpace(sec.Filename))
	low := strings.ToLower(fn)
	key := strings.ToLower(strings.TrimSpace(sec.Key))
	switch {
	case strings.HasSuffix(low, ".conf") || strings.HasSuffix(low, ".env") || strings.Contains(low, "cluster_env"):
		return "config/" + fn
	case strings.Contains(low, "smoke") || strings.Contains(low, "verify_target_sla") || strings.Contains(low, "sla_benchmark") || strings.Contains(low, "accuracy") || strings.Contains(key, "smoke") || strings.Contains(key, "verify") || strings.Contains(key, "accuracy"):
		return "tests/" + fn
	case strings.HasSuffix(low, ".md") || strings.Contains(key, "runbook") || strings.Contains(key, "advisory"):
		return "docs/" + fn
	case strings.HasSuffix(low, ".sh"):
		switch {
		case strings.Contains(low, "prefill") || strings.Contains(key, "startup_prefill"):
			return "entrypoints/prefill.sh"
		case strings.Contains(low, "decode") || strings.Contains(key, "startup_decode"):
			return "entrypoints/decode.sh"
		case strings.Contains(low, "proxy") || strings.Contains(key, "proxy_router"):
			return "entrypoints/proxy.sh"
		case strings.Contains(low, "colocated") || strings.Contains(low, "start_service") || strings.Contains(low, "run_server") || strings.Contains(key, "startup_colocated"):
			return "entrypoints/colocated.sh"
		case strings.Contains(low, "meta_service") || strings.Contains(low, "kv_pool"):
			return "entrypoints/kv_pool.sh"
		default:
			return "entrypoints/" + fn
		}
	default:
		return "entrypoints/" + fn
	}
}

func findRoleScript(sections []model.RecipeSection, role string) string {
	for _, sec := range sections {
		if isRedundantBundleSection(sec) {
			continue
		}
		fn := strings.ToLower(sec.Filename)
		if !strings.HasSuffix(fn, ".sh") {
			continue
		}
		key := strings.ToLower(strings.TrimSpace(sec.Key))
		switch role {
		case "prefill":
			if strings.Contains(fn, "prefill") || strings.Contains(key, "startup_prefill") {
				return bundleSectionRelPath(sec)
			}
		case "decode":
			if strings.Contains(fn, "decode") || strings.Contains(key, "startup_decode") {
				return bundleSectionRelPath(sec)
			}
		case "proxy":
			if strings.Contains(fn, "proxy") || strings.Contains(key, "proxy_router") {
				return bundleSectionRelPath(sec)
			}
		case "colocated":
			if strings.Contains(fn, "start_service") || strings.Contains(fn, "colocated") || strings.Contains(fn, "run_server") || strings.Contains(key, "startup_colocated") {
				return bundleSectionRelPath(sec)
			}
		}
	}
	return ""
}

func buildOneClickScripts(recipe *model.DeploymentRecipe) (clusterEnv, deployAll, s00, s01, s02, s03, s04 string) {
	ctx := recipe.DeployContext
	if ctx == nil {
		ctx = &model.BundleDeployContext{
			PrefillHostIP:  "10.10.1.11",
			DecodeHostIP:   "10.10.1.12",
			ProxyHostIP:    "10.10.1.10",
			MetaServiceIP:  "10.10.1.11",
			NICName:        "enp189s0f0",
			WeightDir:      recipe.WeightURI,
			VisibleDevices: "0-7",
			ServicePort:    8000,
			ProxyPort:      1999,
			DPRPCPort:      13355,
			ShmSize:        "512g",
			ServedModelName: "dsv41",
		}
	}
	pdMode := isPDMode(recipe.DeployMode)
	proxyMode := strings.ToLower(strings.TrimSpace(recipe.ProxyMode))
	if proxyMode != "custom" {
		proxyMode = "bundled"
	}
	prefillImg, decodeImg, proxyImg := recipe.ImageURI, recipe.ImageURI, recipe.ImageURI
	weightURI := strings.TrimSpace(recipe.WeightURI)
	if weightURI == "" {
		weightURI = strings.TrimSpace(ctx.WeightDir)
	}
	prefillW, decodeW := weightURI, weightURI
	if recipe.PDArtifacts != nil {
		if recipe.PDArtifacts.PrefillImage != "" {
			prefillImg = recipe.PDArtifacts.PrefillImage
		}
		if recipe.PDArtifacts.DecodeImage != "" {
			decodeImg = recipe.PDArtifacts.DecodeImage
		}
		if proxyMode == "bundled" && recipe.PDArtifacts.ProxyImage != "" {
			proxyImg = recipe.PDArtifacts.ProxyImage
		} else if proxyMode == "custom" {
			proxyImg = ""
		}
		if recipe.PDArtifacts.PrefillWeight != "" {
			prefillW = recipe.PDArtifacts.PrefillWeight
		}
		if recipe.PDArtifacts.DecodeWeight != "" {
			decodeW = recipe.PDArtifacts.DecodeWeight
		}
	}
	hdkVer, hdkURI := "", ""
	if recipe.HostRequirements != nil {
		hdkVer = strings.TrimSpace(recipe.HostRequirements.NPUDriverHDK)
		hdkURI = strings.TrimSpace(recipe.HostRequirements.NPUDriverHDKURI)
	}

	// Extra ENV lines from DeployConfig (skip duplicate core keys)
	extraEnvs := parseExtraEnvLines(ctx.DeployConfig)
	coreKeys := map[string]bool{
		"BASELINE_CODE": true, "MODEL_NAME": true, "SERVED_MODEL_NAME": true,
		"DEPLOY_MODE": true, "PROXY_MODE": true, "PREFILL_HOST_IP": true,
		"DECODE_HOST_IP": true, "PROXY_HOST_IP": true, "META_SERVICE_IP": true,
		"NIC_NAME": true, "WEIGHT_DIR": true, "VISIBLE_DEVICES": true,
		"SERVICE_PORT": true, "PROXY_PORT": true, "DP_RPC_PORT": true,
		"SHM_SIZE": true, "DEDICATED_NVME_DEVICE": true, "IMAGE_URI": true,
		"PREFILL_IMAGE": true, "DECODE_IMAGE": true, "PROXY_IMAGE": true,
		"PREFILL_WEIGHT_URI": true, "DECODE_WEIGHT_URI": true, "WEIGHT_URI": true,
		"HDK_VERSION": true, "HDK_ARCHIVE_URI": true,
		"PREFLIGHT_SCRIPT_URL": true, "VERIFY_SCRIPT_URL": true, "MANUAL_DOC_URL": true,
	}
	var filteredExtras []string
	for _, kv := range extraEnvs {
		k := kv[:strings.Index(kv, "=")]
		if !coreKeys[k] {
			filteredExtras = append(filteredExtras, kv)
		}
	}
	extraBlock := ""
	if len(filteredExtras) > 0 {
		extraBlock = "\n# Baseline-Specific Ascend / Engine Environment Variables\n" + strings.Join(filteredExtras, "\n") + "\n"
	} else {
		extraBlock = "\n# Default Ascend / Engine Environment Variables\nVLLM_USE_V2_MODEL_RUNNER=1\nVLLM_USE_FASTOKENS=1\nHCCL_OP_EXPANSION_MODE=CCU_SCHED\nHCCL_BUFFSIZE=1600\nPYTORCH_NPU_ALLOC_CONF=expandable_segments:True\nOMP_PROC_BIND=false\n"
	}

	prefillStart := findRoleScript(recipe.Sections, "prefill")
	decodeStart := findRoleScript(recipe.Sections, "decode")
	proxyStart := findRoleScript(recipe.Sections, "proxy")
	colocatedStart := findRoleScript(recipe.Sections, "colocated")

	localWeightDir := strings.TrimSpace(ctx.WeightDir)
	isRemoteURI := func(u string) bool {
		lu := strings.ToLower(strings.TrimSpace(u))
		return strings.HasPrefix(lu, "obs://") || strings.HasPrefix(lu, "http://") || strings.HasPrefix(lu, "https://") || strings.HasPrefix(lu, "s3://")
	}
	if localWeightDir == "" || isRemoteURI(localWeightDir) {
		localWeightDir = "${BUNDLE_ROOT}/weights"
	}
	weightDirLine := shellSingleQuote(localWeightDir)
	if localWeightDir == "${BUNDLE_ROOT}/weights" {
		weightDirLine = `"${BUNDLE_ROOT}/weights"`
	}
	prefillVisExpr := `"${VISIBLE_DEVICES}"`
	if pv := strings.TrimSpace(ctx.PrefillVisibleDevices); pv != "" && pv != ctx.VisibleDevices {
		prefillVisExpr = shellSingleQuote(pv)
	}
	decodeVisExpr := `"${VISIBLE_DEVICES}"`
	if dv := strings.TrimSpace(ctx.DecodeVisibleDevices); dv != "" && dv != ctx.VisibleDevices {
		decodeVisExpr = shellSingleQuote(dv)
	}

	clusterEnv = fmt.Sprintf(`# ==============================================================================
# AscendRecipe Global Cluster Configuration (config/cluster.env)
# Generated for: %s (%s)
# ==============================================================================
BASELINE_CODE=%s
MODEL_NAME=%s
SERVED_MODEL_NAME=%s
DEPLOY_MODE=%s
PROXY_MODE=%s

# Topology & Network
PREFILL_HOST_IP=%s
DECODE_HOST_IP=%s
DECODE_MASTER_IP=%s
PROXY_HOST_IP=%s
META_SERVICE_IP=%s
NODE_RANK='0'
NIC_NAME=%s
VISIBLE_DEVICES=%s
PREFILL_VISIBLE_DEVICES=%s
DECODE_VISIBLE_DEVICES=%s
SERVICE_PORT=%d
PROXY_PORT=%d
DP_RPC_PORT=%d
SHM_SIZE=%s
DEDICATED_NVME_DEVICE=%s

# Artifacts (Images & Weights)
WEIGHT_DIR=%s
IMAGE_URI=%s
PREFILL_IMAGE=%s
DECODE_IMAGE=%s
PROXY_IMAGE=%s
WEIGHT_URI=%s
PREFILL_WEIGHT_URI=%s
DECODE_WEIGHT_URI=%s

# Host Base Package (Ascend HDK)
HDK_VERSION=%s
HDK_ARCHIVE_URI=%s

# External Script & Documentation URLs
PREFLIGHT_SCRIPT_URL=%s
VERIFY_SCRIPT_URL=%s
MANUAL_DOC_URL=%s

# Startup Script Bindings
PREFILL_START_SCRIPT=%s
DECODE_START_SCRIPT=%s
PROXY_START_SCRIPT=%s
COLOCATED_START_SCRIPT=%s
%s`,
		recipe.SourceBaselineCode, recipe.GeneratedAt,
		shellSingleQuote(recipe.SourceBaselineCode),
		shellSingleQuote(recipe.ModelName),
		shellSingleQuote(ctx.ServedModelName),
		shellSingleQuote(recipe.DeployMode),
		shellSingleQuote(proxyMode),
		shellSingleQuote(ctx.PrefillHostIP),
		shellSingleQuote(ctx.DecodeHostIP),
		shellSingleQuote(ctx.DecodeHostIP),
		shellSingleQuote(ctx.ProxyHostIP),
		shellSingleQuote(ctx.MetaServiceIP),
		shellSingleQuote(ctx.NICName),
		shellSingleQuote(ctx.VisibleDevices),
		prefillVisExpr,
		decodeVisExpr,
		ctx.ServicePort, ctx.ProxyPort, ctx.DPRPCPort,
		shellSingleQuote(ctx.ShmSize),
		shellSingleQuote(ctx.DedicatedNVMeDevice),
		weightDirLine,
		shellSingleQuote(recipe.ImageURI),
		shellSingleQuote(prefillImg),
		shellSingleQuote(decodeImg),
		shellSingleQuote(proxyImg),
		shellSingleQuote(weightURI),
		shellSingleQuote(prefillW),
		shellSingleQuote(decodeW),
		shellSingleQuote(hdkVer),
		shellSingleQuote(hdkURI),
		shellSingleQuote(strings.TrimSpace(recipe.PreflightScriptURL)),
		shellSingleQuote(strings.TrimSpace(recipe.VerifyScriptURL)),
		shellSingleQuote(strings.TrimSpace(recipe.ManualDocURL)),
		shellSingleQuote(prefillStart),
		shellSingleQuote(decodeStart),
		shellSingleQuote(proxyStart),
		shellSingleQuote(colocatedStart),
		extraBlock,
	)

	deployAll = `#!/usr/bin/env bash
# ==============================================================================
# AscendRecipe One-Click Deployment & Lifecycle Orchestrator (deploy.sh)
# Pipeline: 00_preflight -> 01_pull_artifacts -> 02_run_containers -> 03_start_services -> 04_health_check
# ==============================================================================
set -euo pipefail

BUNDLE_ROOT="$(cd "$(dirname "$0")" && pwd)"
export BUNDLE_ROOT
ACTION="up"
FROM_STEP=0
ONLY_STEP=""
export DEPLOY_ROLE="all"
export DRY_RUN=0
export SKIP_PULL=0
export SKIP_INTEGRITY=0
export OFFLINE_DIR=""

usage() {
  cat <<'EOF'
Usage: ./deploy.sh [action] [options]

Actions:
  up (default)         Run full pipeline (00 -> 04)
  preflight            Run Step 00 (placeholder + SHA256 gates + host checks)
  prepare              Run Step 01 (image pull/load & weight preparation)
  verify               Run Step 04 (L1->L3 health & smoke -> verify_report.json)
  status               Show managed container runtime status
  logs                 Tail service logs inside managed containers
  down                 Stop & remove managed containers

Options:
  --from-step <0..4>   Resume pipeline starting from the specified step
  --only-step <0..4>   Execute only a single step
  --role <role>        all | prefill | decode | proxy | colocated (default: all)
  --offline-dir <dir>  Use local offline images/ & weights/ instead of online pull
  --dry-run            Print commands without modifying containers or pulling artifacts
  --skip-pull          Skip docker pull & weight downloads in Step 1
  --skip-integrity     Skip manifest.json SHA256 verification in Step 0
  -h, --help           Show this help message
EOF
}

if [ $# -gt 0 ]; then
  case "$1" in
    up|preflight|prepare|verify|status|logs|down) ACTION="$1"; shift ;;
  esac
fi

while [ $# -gt 0 ]; do
  case "$1" in
    --from-step) FROM_STEP="$2"; shift 2 ;;
    --only-step) ONLY_STEP="$2"; shift 2 ;;
    --role) DEPLOY_ROLE="$2"; shift 2 ;;
    --offline-dir) OFFLINE_DIR="$2"; shift 2 ;;
    --dry-run) DRY_RUN=1; shift ;;
    --skip-pull) SKIP_PULL=1; shift ;;
    --skip-integrity) SKIP_INTEGRITY=1; shift ;;
    -h|--help) usage; exit 0 ;;
    *) echo "[ERROR] Unknown option: $1"; usage; exit 1 ;;
  esac
done

ENV_FILE="${BUNDLE_ROOT}/config/cluster.env"
if [ -f "${ENV_FILE}" ]; then
  set -a
  # shellcheck disable=SC1090
  source "${ENV_FILE}"
  set +a
fi

managed_containers() {
  if [[ "${DEPLOY_MODE:-}" == *PD* || "${DEPLOY_MODE:-}" == *pd* ]] && [[ "${DEPLOY_MODE:-}" != *Colocated* && "${DEPLOY_MODE:-}" != *colocated* && "${DEPLOY_MODE:-}" != *混合* ]]; then
    if [ "${DEPLOY_ROLE}" = "all" ] || [ "${DEPLOY_ROLE}" = "prefill" ]; then echo "prefill:ascend_prefill"; fi
    if [ "${DEPLOY_ROLE}" = "all" ] || [ "${DEPLOY_ROLE}" = "decode" ]; then echo "decode:ascend_decode"; fi
    if [ "${PROXY_MODE:-bundled}" != "custom" ] && { [ "${DEPLOY_ROLE}" = "all" ] || [ "${DEPLOY_ROLE}" = "proxy" ]; }; then echo "proxy:ascend_proxy"; fi
  else
    echo "colocated:ascend_colocated"
  fi
}

case "${ACTION}" in
  preflight) ONLY_STEP="0" ;;
  prepare) ONLY_STEP="1" ;;
  verify) ONLY_STEP="4" ;;
  status)
    echo "[STATUS] Baseline=${BASELINE_CODE:-unknown} Mode=${DEPLOY_MODE:-unknown} Role=${DEPLOY_ROLE} DryRun=${DRY_RUN}"
    for item in $(managed_containers); do
      role="${item%%:*}"
      cname="${item#*:}"
      if [ "${DRY_RUN}" = "1" ]; then
        echo "[DRY-RUN] Would inspect container ${cname} (role=${role})"
      elif command -v docker >/dev/null 2>&1; then
        state="$(docker inspect -f '{{.State.Status}}' "${cname}" 2>/dev/null || echo missing)"
        echo "  - role=${role} container=${cname} state=${state}"
      else
        echo "  - role=${role} container=${cname} state=docker-unavailable"
      fi
    done
    exit 0
    ;;
  logs)
    for item in $(managed_containers); do
      role="${item%%:*}"
      cname="${item#*:}"
      log_file="/tmp/${role}_service.log"
      echo "=== [LOGS] role=${role} container=${cname} file=${log_file} ==="
      if [ "${DRY_RUN}" = "1" ]; then
        echo "[DRY-RUN] Would run: docker exec ${cname} tail -n 80 ${log_file}"
      else
        docker exec "${cname}" tail -n 80 "${log_file}" || echo "[WARN] Unable to read ${log_file} in ${cname}"
      fi
    done
    exit 0
    ;;
  down)
    echo "[DOWN] Stopping managed containers (role=${DEPLOY_ROLE}, DryRun=${DRY_RUN})..."
    for item in $(managed_containers); do
      cname="${item#*:}"
      if [ "${DRY_RUN}" = "1" ]; then
        echo "[DRY-RUN] Would run: docker rm -f ${cname}"
      else
        docker rm -f "${cname}" >/dev/null 2>&1 && echo "  - removed ${cname}" || echo "  - ${cname} not present"
      fi
    done
    echo "[DONE] Down action completed."
    exit 0
    ;;
esac

STEPS=(
  "0:scripts/00_preflight.sh:Host Preflight Check"
  "1:scripts/01_pull_artifacts.sh:Pull Images & Download Weights"
  "2:scripts/02_run_containers.sh:Launch Service Containers"
  "3:scripts/03_start_services.sh:Start Inference Services"
  "4:scripts/04_health_check.sh:Health & Smoke Verification"
)

echo "================================================================"
echo "[DEPLOY] Action=${ACTION} Baseline=${BASELINE_CODE:-unknown} Mode=${DEPLOY_MODE:-unknown} Role=${DEPLOY_ROLE} DryRun=${DRY_RUN}"
echo "================================================================"

for entry in "${STEPS[@]}"; do
  num="${entry%%:*}"
  rest="${entry#*:}"
  script="${rest%%:*}"
  label="${rest#*:}"
  if [ -n "${ONLY_STEP}" ] && [ "${num}" != "${ONLY_STEP}" ]; then
    continue
  fi
  if [ -z "${ONLY_STEP}" ] && [ "${num}" -lt "${FROM_STEP}" ]; then
    continue
  fi
  echo ""
  echo ">>> [STEP 0${num}] ${label} (${script})"
  bash "${BUNDLE_ROOT}/${script}"
done

echo ""
echo "[DONE] One-click deployment pipeline completed successfully."
`

	// Step 0: Preflight (always run Fail-Fast contract gates first)
	contractGates := `BUNDLE_ROOT="${BUNDLE_ROOT:-$(cd "$(dirname "$0")/.." && pwd)}"
DRY_RUN="${DRY_RUN:-0}"
SKIP_INTEGRITY="${SKIP_INTEGRITY:-0}"
ENV_FILE="${BUNDLE_ROOT}/config/cluster.env"
if [ -f "${ENV_FILE}" ]; then
  set -a; source "${ENV_FILE}"; set +a
fi

# Gate 1: Fail-Fast unreplaced placeholder check on config/cluster.env
if [ -f "${ENV_FILE}" ]; then
  if grep -nE '[{][{][A-Z0-9_]+[}][}]' "${ENV_FILE}" >/dev/null 2>&1; then
    echo "[FAIL] Unreplaced placeholders detected in config/cluster.env:"
    grep -nE '[{][{][A-Z0-9_]+[}][}]' "${ENV_FILE}" || true
    echo "[REMEDIATION] Fill in all placeholder values in config/cluster.env before deploying."
    exit 1
  fi
  echo "[GATE OK] No unreplaced placeholders in config/cluster.env."
fi

# Gate 2: Fail-Fast manifest.json SHA256 integrity verification (skips operator-editable config/cluster.env)
MANIFEST_FILE="${BUNDLE_ROOT}/manifest.json"
if [ "${SKIP_INTEGRITY}" != "1" ] && [ -f "${MANIFEST_FILE}" ]; then
  if command -v python3 >/dev/null 2>&1; then
    python3 - "${BUNDLE_ROOT}" "${MANIFEST_FILE}" <<'PYEOF'
import hashlib, json, os, sys
root, mpath = sys.argv[1], sys.argv[2]
with open(mpath, "r", encoding="utf-8") as f:
    m = json.load(f)
editable = set(m.get("editable_files") or ["config/cluster.env"])
bad = []
checked = 0
for item in m.get("files") or []:
    rel = item["path"]
    if rel in editable:
        continue
    fpath = os.path.join(root, rel)
    if not os.path.exists(fpath):
        bad.append(f"MISSING {rel}")
        continue
    h = hashlib.sha256()
    with open(fpath, "rb") as rf:
        h.update(rf.read())
    digest = h.hexdigest()
    if digest != item["sha256"]:
        bad.append(f"SHA256_MISMATCH {rel} (expected {item['sha256'][:12]}..., got {digest[:12]}...)")
    checked += 1
if bad:
    print("[FAIL] Bundle integrity verification failed:")
    for line in bad:
        print("  - " + line)
    print("[REMEDIATION] Re-export the bundle or pass --skip-integrity only if you intentionally modified scripts.")
    sys.exit(1)
print(f"[GATE OK] Manifest SHA256 integrity verified ({checked} immutable files).")
PYEOF
  else
    echo "[WARN] python3 not found; skipping manifest.json SHA256 verification."
  fi
fi

if [ "${DRY_RUN}" = "1" ]; then
  echo "[DRY-RUN] Contract gates passed; skipping live host hardware checks."
  exit 0
fi
`

	if strings.TrimSpace(ctx.PreflightScript) != "" {
		s00 = fmt.Sprintf(`#!/usr/bin/env bash
set -euo pipefail
%s
echo "[00_PREFLIGHT] Running baseline-provided host preflight script..."
# --- Begin baseline preflight script ---
%s
# --- End baseline preflight script ---
`, contractGates, ctx.PreflightScript)
	} else {
		s00 = "#!/usr/bin/env bash\nset -euo pipefail\n" + contractGates + `
FAIL=0
echo "[00_PREFLIGHT] Running default Ascend NPU host preflight checks..."
if ! command -v npu-smi >/dev/null 2>&1; then
  echo "[FAIL] npu-smi not found on host."
  FAIL=1
else
  npu-smi info || { echo "[FAIL] npu-smi info failed."; FAIL=1; }
fi

if ! command -v docker >/dev/null 2>&1; then
  echo "[FAIL] docker command not found."
  FAIL=1
else
  if ! docker info >/dev/null 2>&1; then
    echo "[FAIL] docker daemon is not running or inaccessible."
    FAIL=1
  elif ! docker info 2>/dev/null | grep -qi 'ascend'; then
    echo "[INFO] Ascend Docker Runtime not detected (default runc); 02_run_containers.sh will auto-fallback to manual /dev/davinci* device mapping."
  fi
fi

echo "[00_PREFLIGHT] Host DDR & locked memory limit:"
free -g || true
MEMLOCK_VAL="$(ulimit -l || echo 0)"
echo "ulimit -l: ${MEMLOCK_VAL}"
if [ "${MEMLOCK_VAL}" != "unlimited" ]; then
  echo "[WARN] Host ulimit -l is ${MEMLOCK_VAL} (recommended: unlimited); 02_run_containers.sh will inject --ulimit memlock=-1:-1."
fi

if command -v ip >/dev/null 2>&1 && [ -n "${NIC_NAME:-}" ]; then
  ip link show "${NIC_NAME}" >/dev/null 2>&1 || echo "[WARN] NIC ${NIC_NAME} not found on host (update NIC_NAME in config/cluster.env)."
fi

WEIGHT_PARENT="$(dirname "${WEIGHT_DIR:-/data/weights}")"
df -h "${WEIGHT_PARENT}" 2>/dev/null || df -h / || true

if [ "${FAIL}" -ne 0 ]; then
  echo "================================================================"
  echo "[REMEDIATION] Host preflight failed. Please fix before retrying:"
  if [ -n "${HDK_VERSION:-}" ]; then
    echo "  1) Install ${HDK_VERSION}"
  else
    echo "  1) Install matching Ascend HDK (NPU driver & firmware)"
  fi
  if [ -n "${HDK_ARCHIVE_URI:-}" ]; then
    echo "     Archive URI: ${HDK_ARCHIVE_URI}"
  fi
  echo "  2) Install & start Docker Engine with Ascend Docker Runtime."
  echo "  3) Set ulimit -l unlimited and verify free disk space under WEIGHT_DIR."
  echo "================================================================"
  exit 1
fi
echo "[PASS] Default host preflight passed."
`
	}

	// Step 1: Pull artifacts (supports --offline-dir for air-gapped sites)
	s01 = `#!/usr/bin/env bash
set -euo pipefail
BUNDLE_ROOT="${BUNDLE_ROOT:-$(cd "$(dirname "$0")/.." && pwd)}"
DRY_RUN="${DRY_RUN:-0}"
SKIP_PULL="${SKIP_PULL:-0}"
DEPLOY_ROLE="${DEPLOY_ROLE:-all}"
OFFLINE_DIR="${OFFLINE_DIR:-}"
if [ -f "${BUNDLE_ROOT}/config/cluster.env" ]; then
  set -a; source "${BUNDLE_ROOT}/config/cluster.env"; set +a
fi

if [ "${SKIP_PULL}" = "1" ]; then
  echo "[01_PULL] SKIP_PULL=1, skipping image pull and weight download."
  exit 0
fi

run_cmd() {
  echo "[CMD] $*"
  if [ "${DRY_RUN}" != "1" ]; then
    "$@"
  fi
}

if [ -n "${OFFLINE_DIR}" ]; then
  echo "[01_PULL] Offline mode enabled: OFFLINE_DIR=${OFFLINE_DIR}"
  IMG_SEARCH="${OFFLINE_DIR}/images"
  [ -d "${IMG_SEARCH}" ] || IMG_SEARCH="${OFFLINE_DIR}"
  for tarf in "${IMG_SEARCH}"/*.tar "${IMG_SEARCH}"/*.tar.gz; do
    [ -f "${tarf}" ] || continue
    echo "[01_PULL] Loading offline image archive: ${tarf}"
    run_cmd docker load -i "${tarf}"
  done
  if [ -d "${OFFLINE_DIR}/weights" ]; then
    echo "[01_PULL] Offline weights directory detected: ${OFFLINE_DIR}/weights -> ${WEIGHT_DIR:-${BUNDLE_ROOT}/weights}"
    if [ "${DRY_RUN}" = "1" ]; then
      echo "[DRY-RUN] Would sync ${OFFLINE_DIR}/weights into ${WEIGHT_DIR:-${BUNDLE_ROOT}/weights}"
    else
      mkdir -p "${WEIGHT_DIR:-${BUNDLE_ROOT}/weights}"
      cp -rn "${OFFLINE_DIR}/weights/." "${WEIGHT_DIR:-${BUNDLE_ROOT}/weights}/"
    fi
  fi
  echo "[PASS] Offline artifact preparation complete."
  exit 0
fi

pull_image() {
  local img="$1"
  local label="$2"
  [ -z "${img}" ] && return 0
  if [ "${DRY_RUN}" != "1" ] && docker image inspect "${img}" >/dev/null 2>&1; then
    echo "[01_PULL] Local ${label} image already exists, skipping docker pull: ${img}"
    return 0
  fi
  echo "[01_PULL] Pulling ${label} image: ${img}"
  run_cmd docker pull "${img}"
}

download_weight() {
  local uri="$1"
  local dest="$2"
  [ -z "${uri}" ] && return 0
  echo "[01_PULL] Preparing model weights: ${uri} -> ${dest}"
  if [ -f "${dest}/config.json" ] || [ -f "${uri}/config.json" ]; then
    echo "[01_PULL] Weights already present locally, skipping download."
    return 0
  fi
  if [ "${DRY_RUN}" = "1" ]; then
    echo "[DRY-RUN] Would ensure directory ${dest} and download from ${uri}"
    return 0
  fi
  mkdir -p "${dest}"
  case "${uri}" in
    obs://*)
      if command -v obsutil >/dev/null 2>&1; then
        run_cmd obsutil cp -r -f "${uri}" "${dest}"
      else
        echo "[WARN] obsutil not installed; please download ${uri} to ${dest} manually."
      fi
      ;;
    https://www.modelscope.cn/*|http://www.modelscope.cn/*)
      local repo="${uri%%\?*}"
      repo="${repo%%#*}"
      repo="${repo#https://www.modelscope.cn/}"
      repo="${repo#http://www.modelscope.cn/}"
      repo="${repo#models/}"
      repo="${repo%/}"
      repo="${repo%/files}"
      repo="${repo%/summary}"
      if command -v modelscope >/dev/null 2>&1; then
        run_cmd modelscope download --model "${repo}" --local_dir "${dest}"
      elif command -v python3 >/dev/null 2>&1; then
        echo "[01_PULL] modelscope CLI not found; falling back to Python ModelScope API downloader for ${repo}..."
        python3 - "${repo}" "${dest}" <<'PYEOF'
import json
import os
import sys
import urllib.parse
import urllib.request

repo = sys.argv[1].strip("/")
dest = sys.argv[2]
ua = "AscendRecipe/2.0"

api_url = f"https://www.modelscope.cn/api/v1/models/{repo}/repo/files?Recursive=True"
req = urllib.request.Request(api_url, headers={"User-Agent": ua})
try:
    with urllib.request.urlopen(req, timeout=30) as resp:
        payload = json.loads(resp.read().decode("utf-8"))
except Exception as exc:
    print(f"[ERROR] Failed to list ModelScope repo files from {api_url}: {exc}", file=sys.stderr)
    sys.exit(1)

files = (payload.get("Data") or {}).get("Files") or []
blobs = [f for f in files if f.get("Type") == "blob" and f.get("Path")]
if not blobs:
    print(f"[ERROR] No downloadable files returned by ModelScope API for {repo}.", file=sys.stderr)
    sys.exit(1)

os.makedirs(dest, exist_ok=True)
total = len(blobs)
for idx, f in enumerate(blobs, 1):
    rel_path = str(f.get("Path")).lstrip("/")
    norm_parts = os.path.normpath(rel_path).split(os.sep)
    if rel_path.startswith("/") or ".." in norm_parts or not rel_path:
        print(f"[ERROR] Refusing unsafe repo path: {rel_path!r}", file=sys.stderr)
        sys.exit(1)
    expected_size = int(f.get("Size") or 0)
    target = os.path.join(dest, rel_path)
    if os.path.isfile(target) and (expected_size == 0 or os.path.getsize(target) == expected_size):
        print(f"[01_PULL] [{idx}/{total}] Skipping existing {rel_path} ({os.path.getsize(target)} bytes)")
        continue
    os.makedirs(os.path.dirname(target), exist_ok=True)
    quoted_path = urllib.parse.quote(rel_path, safe="/")
    dl_url = f"https://www.modelscope.cn/models/{repo}/resolve/master/{quoted_path}"
    print(f"[01_PULL] [{idx}/{total}] Downloading {rel_path} ({expected_size} bytes)...")
    part = target + ".part"
    dl_req = urllib.request.Request(dl_url, headers={"User-Agent": ua})
    try:
        with urllib.request.urlopen(dl_req, timeout=120) as resp, open(part, "wb") as out:
            while True:
                chunk = resp.read(1024 * 1024)
                if not chunk:
                    break
                out.write(chunk)
        os.replace(part, target)
    except Exception as exc:
        if os.path.exists(part):
            try:
                os.remove(part)
            except OSError:
                pass
        print(f"[ERROR] Failed to download {dl_url}: {exc}", file=sys.stderr)
        sys.exit(1)

if not os.path.isfile(os.path.join(dest, "config.json")):
    print(f"[ERROR] ModelScope download finished but config.json is missing in {dest}.", file=sys.stderr)
    sys.exit(1)
print(f"[01_PULL] ModelScope download complete ({total} files) -> {dest}")
PYEOF
      else
        echo "[ERROR] Neither modelscope CLI nor python3 is installed; cannot download ${uri} to ${dest}." >&2
        return 1
      fi
      ;;
    https://huggingface.co/*|http://huggingface.co/*)
      if command -v huggingface-cli >/dev/null 2>&1; then
        local repo="${uri#*huggingface.co/}"
        run_cmd huggingface-cli download "${repo}" --local-dir "${dest}"
      else
        echo "[WARN] huggingface-cli not installed; please download ${uri} to ${dest} manually."
      fi
      ;;
    /*)
      if [ -d "${uri}" ]; then
        echo "[01_PULL] Local weight path exists: ${uri}"
      else
        echo "[WARN] Local weight directory ${uri} does not exist yet."
      fi
      ;;
    *)
      echo "[WARN] Unsupported weight URI scheme: ${uri} (ensure weights exist in ${dest})"
      ;;
  esac
}

PULLED=""
pull_once() {
  local img="$1" label="$2"
  [ -z "${img}" ] && return 0
  if [[ " ${PULLED} " == *" ${img} "* ]]; then
    echo "[01_PULL] Image already pulled (${label}): ${img}"
    return 0
  fi
  pull_image "${img}" "${label}"
  PULLED="${PULLED} ${img}"
}

if [ -n "${WEIGHT_DISTRIBUTION:-}" ]; then
  echo "[01_PULL] Weight distribution strategy: ${WEIGHT_DISTRIBUTION}"
fi

if [[ "${DEPLOY_MODE:-}" == *PD* || "${DEPLOY_MODE:-}" == *pd* ]] && [[ "${DEPLOY_MODE:-}" != *Colocated* && "${DEPLOY_MODE:-}" != *colocated* && "${DEPLOY_MODE:-}" != *混合* ]]; then
  if [ "${DEPLOY_ROLE}" = "all" ] || [ "${DEPLOY_ROLE}" = "prefill" ]; then
    pull_once "${PREFILL_IMAGE:-}" "prefill"
    download_weight "${PREFILL_WEIGHT_URI:-}" "${WEIGHT_DIR:-${BUNDLE_ROOT}/weights}"
  fi
  if [ "${DEPLOY_ROLE}" = "all" ] || [ "${DEPLOY_ROLE}" = "decode" ]; then
    pull_once "${DECODE_IMAGE:-}" "decode"
    download_weight "${DECODE_WEIGHT_URI:-}" "${WEIGHT_DIR:-${BUNDLE_ROOT}/weights}"
  fi
  if [ "${PROXY_MODE:-bundled}" != "custom" ] && { [ "${DEPLOY_ROLE}" = "all" ] || [ "${DEPLOY_ROLE}" = "proxy" ]; }; then
    pull_once "${PROXY_IMAGE:-}" "proxy"
  fi
else
  pull_once "${IMAGE_URI:-}" "colocated"
  download_weight "${WEIGHT_URI:-}" "${WEIGHT_DIR:-${BUNDLE_ROOT}/weights}"
fi

download_remote_file() {
  local url="$1"
  local target_dir="$2"
  local fallback_name="$3"
  local make_exec="${4:-0}"
  [ -z "${url}" ] && return 0
  case "${url}" in
    http://*|https://*) ;;
    *)
      echo "[WARN] Unsupported remote file URL scheme (skipping): ${url}"
      return 0
      ;;
  esac
  local clean_url="${url%%\?*}"
  clean_url="${clean_url%%#*}"
  local fname
  fname="$(basename "${clean_url}")"
  if [ -z "${fname}" ] || [ "${fname}" = "/" ] || [ "${fname}" = "." ]; then
    fname="${fallback_name}"
  fi
  local rel_dir="${target_dir#${BUNDLE_ROOT}/}"
  local rel_path="${rel_dir}/${fname}"
  # Avoid overwriting immutable files tracked in manifest.json so 00_preflight.sh SHA256 check stays valid
  if [ -f "${BUNDLE_ROOT}/manifest.json" ] && grep -Fq "\"${rel_path}\"" "${BUNDLE_ROOT}/manifest.json"; then
    fname="remote_${fname}"
    rel_path="${rel_dir}/${fname}"
  fi
  local dest="${target_dir}/${fname}"
  if [ "${DRY_RUN}" = "1" ]; then
    echo "[DRY-RUN] Would download ${url} -> ${dest}"
    return 0
  fi
  if [ -s "${dest}" ]; then
    echo "[01_PULL] Remote artifact already present, skipping: ${dest}"
    [ "${make_exec}" = "1" ] && chmod +x "${dest}" 2>/dev/null || true
    return 0
  fi
  mkdir -p "${target_dir}"
  echo "[01_PULL] Downloading remote artifact: ${url} -> ${dest}"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL --retry 2 --connect-timeout 15 -o "${dest}.part" "${url}"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO "${dest}.part" "${url}"
  else
    echo "[ERROR] Neither curl nor wget found; cannot download ${url}"
    return 1
  fi
  mv -f "${dest}.part" "${dest}"
  if [ "${make_exec}" = "1" ] || [[ "${fname}" == *.sh ]]; then
    chmod +x "${dest}"
  fi
}

download_remote_file "${PREFLIGHT_SCRIPT_URL:-}" "${BUNDLE_ROOT}/scripts" "remote_preflight.sh" 1
download_remote_file "${VERIFY_SCRIPT_URL:-}" "${BUNDLE_ROOT}/tests" "remote_verify.sh" 1
download_remote_file "${MANUAL_DOC_URL:-}" "${BUNDLE_ROOT}/docs" "remote_manual.md" 0

echo "[01_PULL] Packaged test attachments: $(ls -1 "${BUNDLE_ROOT}/tests" 2>/dev/null | grep -v '^\.gitkeep$' | wc -l | tr -d ' ')"
echo "[01_PULL] Packaged docs attachments: $(find "${BUNDLE_ROOT}/docs" -type f 2>/dev/null | grep -v '\.gitkeep$' | wc -l | tr -d ' ')"
echo "[PASS] Artifact preparation complete."
`

	// Step 2: Run containers
	sanitizeDockerMount := func(cmd string) string {
		for _, rw := range []string{ctx.WeightDir, prefillW, decodeW} {
			if isRemoteURI(rw) {
				cmd = strings.ReplaceAll(cmd, rw+":"+rw, localWeightDir+":"+localWeightDir)
				cmd = strings.ReplaceAll(cmd, rw, localWeightDir)
			}
		}
		return cmd
	}
	prefillDocker := sanitizeDockerMount(strings.TrimSpace(ctx.PrefillDockerArgs))
	if prefillDocker == "" {
		prefillDocker = fmt.Sprintf(`docker run -itd --name ascend_prefill -e ASCEND_VISIBLE_DEVICES=%s --net=host --shm-size=%s -v /usr/local/Ascend/driver:/usr/local/Ascend/driver -v %s:/models:ro %s bash`, ctx.VisibleDevices, ctx.ShmSize, localWeightDir, prefillImg)
	}
	decodeDocker := sanitizeDockerMount(strings.TrimSpace(ctx.DecodeDockerArgs))
	if decodeDocker == "" {
		decodeDocker = fmt.Sprintf(`docker run -itd --name ascend_decode -e ASCEND_VISIBLE_DEVICES=%s --net=host --shm-size=%s -v /usr/local/Ascend/driver:/usr/local/Ascend/driver -v %s:/models:ro %s bash`, ctx.VisibleDevices, ctx.ShmSize, localWeightDir, decodeImg)
	}
	proxyDocker := sanitizeDockerMount(strings.TrimSpace(ctx.ProxyDockerArgs))
	if proxyDocker == "" {
		proxyDocker = fmt.Sprintf(`docker run -itd --name ascend_proxy --net=host %s bash`, proxyImg)
	}
	colocatedDocker := sanitizeDockerMount(strings.TrimSpace(ctx.ColocatedDockerArgs))
	if colocatedDocker == "" {
		colocatedDocker = fmt.Sprintf(`docker run -itd --name ascend_colocated -e ASCEND_VISIBLE_DEVICES=%s --net=host --shm-size=%s -v /usr/local/Ascend/driver:/usr/local/Ascend/driver -v %s:/models:ro %s bash`, ctx.VisibleDevices, ctx.ShmSize, localWeightDir, recipe.ImageURI)
	}

	s02 = fmt.Sprintf(`#!/usr/bin/env bash
set -euo pipefail
BUNDLE_ROOT="${BUNDLE_ROOT:-$(cd "$(dirname "$0")/.." && pwd)}"
DRY_RUN="${DRY_RUN:-0}"
DEPLOY_ROLE="${DEPLOY_ROLE:-all}"
if [ -f "${BUNDLE_ROOT}/config/cluster.env" ]; then
  set -a; source "${BUNDLE_ROOT}/config/cluster.env"; set +a
fi

launch_container() {
  local role="$1"
  local cname="$2"
  local cmd_str="$3"
  local img="$4"
  local orig_img="${5:-}"
  local orig_weight_dir="${6:-}"
  local orig_vis="${7:-}"
  local orig_shm="${8:-}"

  # Apply runtime overrides from config/cluster.env without re-exporting the bundle
  if [ -n "${orig_img}" ] && [ -n "${img}" ] && [ "${orig_img}" != "${img}" ]; then
    cmd_str="${cmd_str//${orig_img}/${img}}"
  fi
  if [ -n "${orig_weight_dir}" ] && [ -n "${WEIGHT_DIR:-}" ] && [ "${orig_weight_dir}" != "${WEIGHT_DIR}" ]; then
    cmd_str="${cmd_str//${orig_weight_dir}/${WEIGHT_DIR}}"
  fi
  local eff_vis="${VISIBLE_DEVICES:-}"
  if [ "${role}" = "prefill" ]; then
    eff_vis="${PREFILL_VISIBLE_DEVICES:-${VISIBLE_DEVICES:-}}"
  elif [ "${role}" = "decode" ]; then
    eff_vis="${DECODE_VISIBLE_DEVICES:-${VISIBLE_DEVICES:-}}"
  fi
  if [ -n "${orig_vis}" ] && [ -n "${eff_vis}" ] && [ "${orig_vis}" != "${eff_vis}" ]; then
    cmd_str="${cmd_str//ASCEND_VISIBLE_DEVICES=${orig_vis}/ASCEND_VISIBLE_DEVICES=${eff_vis}}"
    cmd_str="${cmd_str//ASCEND_RT_VISIBLE_DEVICES=${orig_vis}/ASCEND_RT_VISIBLE_DEVICES=${eff_vis}}"
  fi
  if [ "${role}" != "proxy" ] && [ -n "${eff_vis}" ]; then
    if ! printf '%%s' "${cmd_str}" | grep -q 'ASCEND_.*VISIBLE_DEVICES='; then
      cmd_str="${cmd_str/docker run /docker run -e ASCEND_VISIBLE_DEVICES=${eff_vis} -e ASCEND_RT_VISIBLE_DEVICES=${eff_vis} }"
    elif ! printf '%%s' "${cmd_str}" | grep -q 'ASCEND_RT_VISIBLE_DEVICES='; then
      cmd_str="${cmd_str/docker run /docker run -e ASCEND_RT_VISIBLE_DEVICES=${eff_vis} }"
    fi
  fi
  if [ -n "${orig_shm}" ] && [ -n "${SHM_SIZE:-}" ] && [ "${orig_shm}" != "${SHM_SIZE}" ]; then
    cmd_str="${cmd_str//--shm-size=${orig_shm}/--shm-size=${SHM_SIZE}}"
  fi

  # Normalize --name, and ensure --env-file, --ulimit memlock and bundle mount are attached cleanly
  if printf '%%s' "${cmd_str}" | grep -qE -- '--name[[:space:]]+[^[:space:]]+'; then
    cmd_str="$(printf '%%s' "${cmd_str}" | sed -E "s/--name[[:space:]]+[^[:space:]]+/--name ${cname}/")"
  else
    cmd_str="${cmd_str/docker run /docker run --name ${cname} }"
  fi
  local runtime_env_file="${BUNDLE_ROOT}/config/cluster.env"
  if [ "${DRY_RUN}" != "1" ] && [ -f "${BUNDLE_ROOT}/config/cluster.env" ]; then
    runtime_env_file="/tmp/ascend_docker_${cname}.env"
    : > "${runtime_env_file}"
    while IFS= read -r raw_line || [ -n "${raw_line}" ]; do
      if [[ "${raw_line}" =~ ^[[:space:]]*([A-Za-z_][A-Za-z0-9_]*)= ]]; then
        local ek="${BASH_REMATCH[1]}"
        local ev="${!ek:-}"
        if [[ -n "${ev}" && "${ev}" != *$'\n'* ]]; then
          printf '%%s=%%s\n' "${ek}" "${ev}" >> "${runtime_env_file}"
        fi
      fi
    done < "${BUNDLE_ROOT}/config/cluster.env"
    if [ "${role}" != "proxy" ] && [ -n "${eff_vis}" ]; then
      grep -q '^ASCEND_VISIBLE_DEVICES=' "${runtime_env_file}" || printf 'ASCEND_VISIBLE_DEVICES=%%s\n' "${eff_vis}" >> "${runtime_env_file}"
      grep -q '^ASCEND_RT_VISIBLE_DEVICES=' "${runtime_env_file}" || printf 'ASCEND_RT_VISIBLE_DEVICES=%%s\n' "${eff_vis}" >> "${runtime_env_file}"
    fi
  fi
  if printf '%%s' "${cmd_str}" | grep -q -- '--env-file '; then
    cmd_str="$(printf '%%s' "${cmd_str}" | sed -E "s#--env-file[[:space:]]+[^[:space:]]+#--env-file ${runtime_env_file}#g")"
  else
    cmd_str="${cmd_str/docker run /docker run --env-file ${runtime_env_file} }"
  fi
  if ! printf '%%s' "${cmd_str}" | grep -q -- 'memlock='; then
    cmd_str="${cmd_str/docker run /docker run --ulimit memlock=-1:-1 }"
  fi
  if ! printf '%%s' "${cmd_str}" | grep -q '/opt/ascend-bundle'; then
    cmd_str="${cmd_str/docker run /docker run -v ${BUNDLE_ROOT}:/opt/ascend-bundle:ro }"
  fi
  # Guard host WEIGHT_DIR points directly to the model weight directory containing config.json
  if [ "${DRY_RUN}" != "1" ] && [ "${role}" != "proxy" ] && [ "${role}" != "kv_pool" ] && [ -n "${WEIGHT_DIR:-}" ]; then
    if [ ! -f "${WEIGHT_DIR}/config.json" ]; then
      echo "[ERROR] Host WEIGHT_DIR (${WEIGHT_DIR}) does not contain config.json. Please point WEIGHT_DIR in config/cluster.env directly to the model weight directory." >&2
      exit 1
    fi
  fi
  # Ensure standardized read-only /models mount inside inference containers
  if [ "${role}" != "proxy" ] && [ "${role}" != "kv_pool" ] && [ -n "${WEIGHT_DIR:-}" ]; then
    if ! printf '%%s' "${cmd_str}" | grep -q ':/models'; then
      cmd_str="${cmd_str/docker run /docker run -v ${WEIGHT_DIR}:/models:ro }"
    fi
  fi
  # Guard /lib/route.conf mount (may be absent or a directory on some hosts such as openEuler 24.03)
  if printf '%%s' "${cmd_str}" | grep -q '/lib/route.conf' && [ ! -f /lib/route.conf ]; then
    echo "[WARN] /lib/route.conf is missing or not a regular file on host; skipping /lib/route.conf mount."
    cmd_str="$(printf '%%s' "${cmd_str}" | sed -E 's#-v[[:space:]]+/lib/route\.conf:/lib/route\.conf(:ro)?##g')"
  fi
  # Fallback to manual /dev/davinci* device mapping when Ascend Docker Runtime is absent (runc)
  if [ "${role}" != "proxy" ] && ! printf '%%s' "${cmd_str}" | grep -q '/dev/davinci'; then
    if ! (docker info 2>/dev/null | grep -qi 'ascend'); then
      echo "[INFO] Ascend Docker Runtime not found; injecting manual Ascend device/host mappings for ${cname}."
      local dev_flags=""
      local vspec="${eff_vis:-0-7}"
      local ids=""
      local part
      for part in ${vspec//,/ }; do
        if [[ "${part}" == *-* ]]; then
          local s="${part%%-*}" e="${part#*-}"
          local idx
          for ((idx=s; idx<=e; idx++)); do ids="${ids} ${idx}"; done
        else
          ids="${ids} ${part}"
        fi
      done
      for idx in ${ids}; do
        if [ -e "/dev/davinci${idx}" ]; then
          dev_flags="${dev_flags} --device=/dev/davinci${idx}"
        fi
      done
      local cand_dev
      for cand_dev in /dev/davinci_manager /dev/devmm_svm /dev/hisi_hdc /dev/hisi_soc_cache_mgmt /dev/ubcore /dev/uburma /dev/ubagg /dev/ummu /dev/ubmempfd; do
        if [ -e "${cand_dev}" ]; then
          dev_flags="${dev_flags} --device=${cand_dev}"
        fi
      done
      local host_path
      for host_path in /usr/local/bin/npu-smi /usr/local/sbin/npu-smi /usr/local/dcmi /etc/ascend_install.info /etc/hccn.conf /etc/hixlep /etc/atlas_topo_galaxy.json; do
        if [ -e "${host_path}" ] && ! printf '%%s' "${cmd_str}" | grep -q -- "${host_path}"; then
          dev_flags="${dev_flags} -v ${host_path}:${host_path}:ro"
        fi
      done
      cmd_str="${cmd_str/docker run /docker run ${dev_flags} }"
    fi
  fi
  if ! printf '%%s' "${cmd_str}" | grep -q -- "${img}"; then
    cmd_str="${cmd_str} ${img} bash"
  fi

  echo "[02_CONTAINERS] Starting ${role} container (${cname}):"
  echo "[CMD] ${cmd_str}"
  if [ "${DRY_RUN}" = "1" ]; then
    return 0
  fi
  docker rm -f "${cname}" >/dev/null 2>&1 || true
  eval "${cmd_str}"
}

if %t; then
  if [ "${DEPLOY_ROLE}" = "all" ] || [ "${DEPLOY_ROLE}" = "prefill" ]; then
    launch_container "prefill" "ascend_prefill" %s "${PREFILL_IMAGE:-}" %s %s %s %s
  fi
  if [ "${DEPLOY_ROLE}" = "all" ] || [ "${DEPLOY_ROLE}" = "decode" ]; then
    launch_container "decode" "ascend_decode" %s "${DECODE_IMAGE:-}" %s %s %s %s
  fi
  if [ "${PROXY_MODE:-bundled}" != "custom" ] && { [ "${DEPLOY_ROLE}" = "all" ] || [ "${DEPLOY_ROLE}" = "proxy" ]; }; then
    launch_container "proxy" "ascend_proxy" %s "${PROXY_IMAGE:-}" %s %s %s %s
  fi
else
  launch_container "colocated" "ascend_colocated" %s "${IMAGE_URI:-}" %s %s %s %s
fi
echo "[PASS] Container launch step complete."
`, pdMode,
		shellSingleQuote(prefillDocker), shellSingleQuote(prefillImg), shellSingleQuote(localWeightDir), shellSingleQuote(ctx.VisibleDevices), shellSingleQuote(ctx.ShmSize),
		shellSingleQuote(decodeDocker), shellSingleQuote(decodeImg), shellSingleQuote(localWeightDir), shellSingleQuote(ctx.VisibleDevices), shellSingleQuote(ctx.ShmSize),
		shellSingleQuote(proxyDocker), shellSingleQuote(proxyImg), shellSingleQuote(localWeightDir), shellSingleQuote(ctx.VisibleDevices), shellSingleQuote(ctx.ShmSize),
		shellSingleQuote(colocatedDocker), shellSingleQuote(recipe.ImageURI), shellSingleQuote(localWeightDir), shellSingleQuote(ctx.VisibleDevices), shellSingleQuote(ctx.ShmSize),
	)

	// Step 3: Start services
	s03 = fmt.Sprintf(`#!/usr/bin/env bash
set -euo pipefail
BUNDLE_ROOT="${BUNDLE_ROOT:-$(cd "$(dirname "$0")/.." && pwd)}"
DRY_RUN="${DRY_RUN:-0}"
DEPLOY_ROLE="${DEPLOY_ROLE:-all}"
if [ -f "${BUNDLE_ROOT}/config/cluster.env" ]; then
  set -a; source "${BUNDLE_ROOT}/config/cluster.env"; set +a
fi

start_role_service() {
  local role="$1"
  local cname="$2"
  local script_name="$3"
  if [ -z "${script_name}" ]; then
    echo "[WARN] No startup script mapped for role=${role}, skipping."
    return 0
  fi
  local log_file="/tmp/${role}_service.log"
  echo "[03_SERVICES] Starting ${role} service inside ${cname}: /opt/ascend-bundle/${script_name}"
  if [ "${DRY_RUN}" = "1" ]; then
    echo "[CMD] docker exec -d ${cname} bash -lc 'export BUNDLE_ROOT=/opt/ascend-bundle MODEL_PATH=/models; set -a; source /opt/ascend-bundle/config/cluster.env; set +a; bash /opt/ascend-bundle/${script_name} > ${log_file} 2>&1'"
    return 0
  fi
  docker exec -d "${cname}" bash -lc "export BUNDLE_ROOT=/opt/ascend-bundle MODEL_PATH=/models; set -a; source /opt/ascend-bundle/config/cluster.env; set +a; bash /opt/ascend-bundle/${script_name} > ${log_file} 2>&1"
}

if %t; then
  if [ "${DEPLOY_ROLE}" = "all" ] || [ "${DEPLOY_ROLE}" = "prefill" ]; then
    start_role_service "prefill" "ascend_prefill" "${PREFILL_START_SCRIPT:-}"
  fi
  if [ "${DEPLOY_ROLE}" = "all" ] || [ "${DEPLOY_ROLE}" = "decode" ]; then
    start_role_service "decode" "ascend_decode" "${DECODE_START_SCRIPT:-}"
  fi
  if [ "${PROXY_MODE:-bundled}" != "custom" ] && { [ "${DEPLOY_ROLE}" = "all" ] || [ "${DEPLOY_ROLE}" = "proxy" ]; }; then
    start_role_service "proxy" "ascend_proxy" "${PROXY_START_SCRIPT:-}"
  fi
else
  start_role_service "colocated" "ascend_colocated" "${COLOCATED_START_SCRIPT:-}"
fi
echo "[PASS] Service start commands dispatched."
`, pdMode)

	// Step 4: Health & Smoke check + structured verify_report.json
	s04 = fmt.Sprintf(`#!/usr/bin/env bash
set -euo pipefail
BUNDLE_ROOT="${BUNDLE_ROOT:-$(cd "$(dirname "$0")/.." && pwd)}"
DRY_RUN="${DRY_RUN:-0}"
DEPLOY_ROLE="${DEPLOY_ROLE:-all}"
HEALTH_TIMEOUT_SEC="${HEALTH_TIMEOUT_SEC:-600}"
HEALTH_INTERVAL_SEC="${HEALTH_INTERVAL_SEC:-5}"
VERIFY_REPORT_PATH="${VERIFY_REPORT_PATH:-${BUNDLE_ROOT}/verify_report.json}"
if [ -f "${BUNDLE_ROOT}/config/cluster.env" ]; then
  set -a; source "${BUNDLE_ROOT}/config/cluster.env"; set +a
fi

REPORT_STATUS="FAIL"
REPORT_ENDPOINT=""
REPORT_CHECKS=""

append_check() {
  local line="$1"
  if [ -z "${REPORT_CHECKS}" ]; then
    REPORT_CHECKS="${line}"
  else
    REPORT_CHECKS="${REPORT_CHECKS}"$'\n'"${line}"
  fi
}

write_report() {
  local status="$1"
  local ts
  ts="$(date -u +"%%Y-%%m-%%dT%%H:%%M:%%SZ")"
  if command -v python3 >/dev/null 2>&1; then
    python3 - "${VERIFY_REPORT_PATH}" "${status}" "${ts}" "${REPORT_ENDPOINT}" "${REPORT_CHECKS}" <<'PYEOF'
import json, os, sys
out_path, status, ts, endpoint, checks_raw = sys.argv[1:6]
checks = []
for line in checks_raw.splitlines():
    if not line.strip():
        continue
    parts = line.split("|", 2)
    checks.append({
        "name": parts[0],
        "status": parts[1] if len(parts) > 1 else status,
        "detail": parts[2] if len(parts) > 2 else "",
    })
report = {
    "schema_version": "1.0",
    "timestamp": ts,
    "baseline_code": os.environ.get("BASELINE_CODE", ""),
    "model_name": os.environ.get("MODEL_NAME", ""),
    "deploy_mode": os.environ.get("DEPLOY_MODE", ""),
    "role": os.environ.get("DEPLOY_ROLE", "all"),
    "dry_run": os.environ.get("DRY_RUN", "0") == "1",
    "overall_status": status,
    "endpoint": endpoint,
    "checks": checks,
}
with open(out_path, "w", encoding="utf-8") as f:
    json.dump(report, f, ensure_ascii=False, indent=2)
PYEOF
  else
    printf '{"schema_version":"1.0","timestamp":"%%s","baseline_code":"%%s","deploy_mode":"%%s","role":"%%s","dry_run":%%s,"overall_status":"%%s","endpoint":"%%s"}\n' \
      "${ts}" "${BASELINE_CODE:-}" "${DEPLOY_MODE:-}" "${DEPLOY_ROLE}" "$( [ "${DRY_RUN}" = "1" ] && echo true || echo false )" "${status}" "${REPORT_ENDPOINT}" > "${VERIFY_REPORT_PATH}"
  fi
  echo "[REPORT] Wrote verification report to ${VERIFY_REPORT_PATH} (overall_status=${status})"
}

trap 'rc=$?; if [ "${rc}" -ne 0 ]; then write_report "FAIL"; fi' EXIT

if [ "${DRY_RUN}" = "1" ]; then
  echo "[DRY-RUN] Would run L1 container checks, L2 /health polling, and L3 smoke inference (or custom tests/*smoke*.sh)."
  append_check "L1_containers|DRY_RUN|Skipped in dry-run"
  append_check "L2_health|DRY_RUN|Skipped in dry-run"
  append_check "L3_smoke|DRY_RUN|Skipped in dry-run"
  REPORT_STATUS="DRY_RUN"
  write_report "${REPORT_STATUS}"
  exit 0
fi

check_container() {
  local cname="$1"
  local running
  running="$(docker inspect -f '{{.State.Running}}' "${cname}" 2>/dev/null || echo false)"
  if [ "${running}" != "true" ]; then
    append_check "container:${cname}|FAIL|state=${running}"
    echo "[FAIL] Container ${cname} is not running (state=${running})."
    exit 1
  fi
  append_check "container:${cname}|PASS|running"
  echo "[L1 OK] Container ${cname} is running."
}

poll_url() {
  local url="$1"
  local cname="${2:-}"
  local role="${3:-}"
  local deadline=$(( $(date +%%s) + HEALTH_TIMEOUT_SEC ))
  echo "[L2] Polling ${url} (timeout=${HEALTH_TIMEOUT_SEC}s)..."
  while [ "$(date +%%s)" -le "${deadline}" ]; do
    if [ -n "${cname}" ]; then
      local running
      running="$(docker inspect -f '{{.State.Running}}' "${cname}" 2>/dev/null || echo false)"
      if [ "${running}" != "true" ]; then
        echo "[FAIL] Container ${cname} stopped while waiting for ${url}."
        if [ -n "${role}" ]; then
          echo "--- last 40 lines of ${cname}:/tmp/${role}_service.log ---"
          docker cp "${cname}:/tmp/${role}_service.log" - 2>/dev/null | tar -xOf - 2>/dev/null | tail -n 40 || true
        fi
        docker logs --tail 40 "${cname}" 2>&1 || true
        append_check "health:${url}|FAIL|container_exited"
        exit 1
      fi
    fi
    local code
    code="$(curl --noproxy '*' -sS -o /dev/null -w '%%{http_code}' "${url}" 2>/dev/null || echo 000)"
    if [ "${code}" = "200" ]; then
      append_check "health:${url}|PASS|HTTP 200"
      echo "[L2 OK] ${url} -> HTTP 200"
      return 0
    fi
    sleep "${HEALTH_INTERVAL_SEC}"
  done
  append_check "health:${url}|FAIL|timeout"
  echo "[FAIL] Timed out waiting for HTTP 200 from ${url}"
  if [ -n "${cname}" ] && [ -n "${role}" ]; then
    echo "--- last 40 lines of ${cname}:/tmp/${role}_service.log ---"
    docker exec "${cname}" tail -n 40 "/tmp/${role}_service.log" 2>&1 || true
  fi
  exit 1
}

if %t; then
  if [ "${DEPLOY_ROLE}" = "all" ] || [ "${DEPLOY_ROLE}" = "prefill" ]; then
    check_container "ascend_prefill"
    poll_url "http://${PREFILL_HOST_IP:-127.0.0.1}:${SERVICE_PORT:-8000}/health" "ascend_prefill" "prefill"
  fi
  if [ "${DEPLOY_ROLE}" = "all" ] || [ "${DEPLOY_ROLE}" = "decode" ]; then
    check_container "ascend_decode"
    poll_url "http://${DECODE_HOST_IP:-127.0.0.1}:${SERVICE_PORT:-8000}/health" "ascend_decode" "decode"
  fi
  if [ "${PROXY_MODE:-bundled}" = "custom" ]; then
    append_check "proxy_smoke|SKIP|PROXY_MODE=custom"
    echo "[INFO] PROXY_MODE=custom: skipping Proxy E2E smoke check. Refer to docs/proxy/ to wire your customer Proxy."
    REPORT_STATUS="PASS"
    write_report "${REPORT_STATUS}"
    exit 0
  fi
  if [ "${DEPLOY_ROLE}" = "all" ] || [ "${DEPLOY_ROLE}" = "proxy" ]; then
    check_container "ascend_proxy"
    REPORT_ENDPOINT="http://${PROXY_HOST_IP:-127.0.0.1}:${PROXY_PORT:-1999}"
    poll_url "${REPORT_ENDPOINT}/healthcheck" "ascend_proxy" "proxy"
    CUSTOM_SMOKE="$(find "${BUNDLE_ROOT}/tests" -maxdepth 1 -type f -name '*smoke*.sh' 2>/dev/null | head -n 1 || true)"
    if [ -n "${CUSTOM_SMOKE}" ]; then
      echo "[L3] Running custom smoke script: ${CUSTOM_SMOKE} against ${REPORT_ENDPOINT}"
      SERVICE_URL="${REPORT_ENDPOINT}" ENDPOINT="${REPORT_ENDPOINT}" MODEL_NAME="${SERVED_MODEL_NAME:-}" bash "${CUSTOM_SMOKE}"
      append_check "custom_smoke|PASS|${CUSTOM_SMOKE}"
    else
      echo "[L3] Sending minimal chat completion smoke request to ${REPORT_ENDPOINT} ..."
      RESP="$(curl --noproxy '*' -sfS "${REPORT_ENDPOINT}/v1/chat/completions" -H 'Content-Type: application/json' -d "{\"model\":\"${SERVED_MODEL_NAME:-dsv41}\",\"messages\":[{\"role\":\"user\",\"content\":\"What is 1+1?\"}],\"max_tokens\":16,\"temperature\":0}")"
      append_check "smoke:${REPORT_ENDPOINT}|PASS|chat completion succeeded"
      echo "[L3 OK] Smoke response: ${RESP}"
    fi
  fi
else
  check_container "ascend_colocated"
  REPORT_ENDPOINT="http://${PREFILL_HOST_IP:-127.0.0.1}:${SERVICE_PORT:-8000}"
  poll_url "${REPORT_ENDPOINT}/health" "ascend_colocated" "colocated"
  CUSTOM_SMOKE="$(find "${BUNDLE_ROOT}/tests" -maxdepth 1 -type f -name '*smoke*.sh' 2>/dev/null | head -n 1 || true)"
  if [ -n "${CUSTOM_SMOKE}" ]; then
    echo "[L3] Running custom smoke script: ${CUSTOM_SMOKE} against ${REPORT_ENDPOINT}"
    SERVICE_URL="${REPORT_ENDPOINT}" ENDPOINT="${REPORT_ENDPOINT}" MODEL_NAME="${SERVED_MODEL_NAME:-}" bash "${CUSTOM_SMOKE}"
    append_check "custom_smoke|PASS|${CUSTOM_SMOKE}"
  else
    curl --noproxy '*' -sfS "${REPORT_ENDPOINT}/v1/models" >/dev/null
    echo "[L3] Sending minimal chat completion smoke request to ${REPORT_ENDPOINT} ..."
    RESP="$(curl --noproxy '*' -sfS "${REPORT_ENDPOINT}/v1/chat/completions" -H 'Content-Type: application/json' -d "{\"model\":\"${SERVED_MODEL_NAME:-dsv41}\",\"messages\":[{\"role\":\"user\",\"content\":\"What is 1+1?\"}],\"max_tokens\":16,\"temperature\":0}")"
    append_check "smoke:${REPORT_ENDPOINT}|PASS|chat completion succeeded"
    echo "[L3 OK] Smoke response: ${RESP}"
  fi
fi
REPORT_STATUS="PASS"
write_report "${REPORT_STATUS}"
echo "[PASS] Health & smoke verification completed."
`, pdMode)

	return
}

func addTarFile(tw *tar.Writer, name string, data []byte, mode int64) error {
	hdr := &tar.Header{
		Name:    name,
		Mode:    mode,
		Size:    int64(len(data)),
		ModTime: time.Now(),
	}
	if err := tw.WriteHeader(hdr); err != nil {
		return err
	}
	_, err := tw.Write(data)
	return err
}
