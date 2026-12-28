package engine

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"modbaselib/internal/model"
)

const (
	msmodelingEngineName = "msmodeling-throughput-optimizer"
	msmodelingMetricKind = "analytic_average"
)

var (
	reANSI           = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)
	reBestThroughput = regexp.MustCompile(`Best Throughput:\s*([0-9.]+)\s*tokens/s`)
	reAggTTFT        = regexp.MustCompile(`(?m)^\s*TTFT:\s*([0-9.]+)\s*ms`)
	reAggTPOT        = regexp.MustCompile(`(?m)^\s*TPOT:\s*([0-9.]+)\s*ms`)
	reParallel       = regexp.MustCompile(`TP=(\d+)\s*\|\s*PP=(\d+)\s*\|\s*DP=(\d+)`)
	reAggTableRow    = regexp.MustCompile(`\|\s*1\s*\|\s*([0-9.]+)\s*\|\s*([0-9.]+)\s*\|\s*([0-9.]+)\s*\|\s*(\d+)\s*\|\s*(\d+)\s*\|\s*(TP=\d+\s*\|\s*PP=\d+\s*\|\s*DP=\d+)\s*\|\s*(\d+)\s*\|`)
	rePDRatio        = regexp.MustCompile(`PD Ratio:\s*([0-9.]+)`)
	rePrefillQPS     = regexp.MustCompile(`Prefill QPS:\s*([0-9.]+)\s*req/s\s*\(TTFT:\s*([0-9.]+)\s*ms,\s*Parallel:\s*(TP=\d+\s*\|\s*PP=\d+\s*\|\s*DP=\d+),\s*Batch:\s*(\d+),\s*Concurrency:\s*(\d+)\)`)
	reDecodeQPS      = regexp.MustCompile(`Decode QPS:\s*([0-9.]+)\s*req/s\s*\(TPOT:\s*([0-9.]+)\s*ms,\s*Parallel:\s*(TP=\d+\s*\|\s*PP=\d+\s*\|\s*DP=\d+),\s*Batch:\s*(\d+),\s*Concurrency:\s*(\d+)\)`)
	rePInstances     = regexp.MustCompile(`P Instances:\s*(\d+)\s*\((\d+)\s*devices\)`)
	reDInstances     = regexp.MustCompile(`D Instances:\s*(\d+)\s*\((\d+)\s*devices\)`)
	reBalancedQPS    = regexp.MustCompile(`Balanced QPS:\s*([0-9.]+)`)
	reElapsed        = regexp.MustCompile(`All experiments completed in\s*([0-9.]+)\s*seconds`)
	reNoConfig       = regexp.MustCompile(`No configurations satisfy the current TTFT/TPOT filters`)
)

var officialMSModelingDevices = map[string]bool{
	"TEST_DEVICE":                     true,
	"ATLAS_800_A2_376T_64G":           true,
	"ATLAS_800_A2_313T_64G":           true,
	"ATLAS_800_A2_280T_64G":           true,
	"ATLAS_800_A2_280T_64G_PCIE":      true,
	"ATLAS_800_A2_280T_32G_PCIE":      true,
	"ATLAS_800_A3_752T_128G_DIE":      true,
	"ATLAS_800_A3_560T_128G_DIE":      true,
	"ATLAS_800_A3_560T_128G_DIE_ROCE": true,
	"ATLAS_350_425T_112G":             true,
	"ATLAS_350_425T_84G":              true,
	"ATLAS_850_486T_112G":             true,
	"ATLAS_850_486T_128G":             true,
	"ATLAS_850E_486T_96G":             true,
	"ATLAS_850E_425T_96G":             true,
	"ATLAS_950_486T_128G":             true,
	"ATLAS_950_486T_96G":              true,
	"ATLAS_950_486T_144G":             true,
}

// MSModelingAvailable reports whether the throughput-optimizer CLI can be invoked.
func MSModelingAvailable() (string, bool) {
	bin := resolveMSModelingBin()
	if bin == "" {
		return "", false
	}
	return bin, true
}

func resolveMSModelingBin() string {
	if p := strings.TrimSpace(os.Getenv("MODBASELIB_MSMODELING_BIN")); p != "" {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	if p, err := exec.LookPath("msmodeling"); err == nil {
		return p
	}
	fallback := "/home/vllm/.local/bin/msmodeling"
	if st, err := os.Stat(fallback); err == nil && !st.IsDir() {
		return fallback
	}
	return ""
}

func msmodelingTimeout() time.Duration {
	if v := strings.TrimSpace(os.Getenv("MODBASELIB_MSMODELING_TIMEOUT_SEC")); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return time.Duration(n) * time.Second
		}
	}
	return 10 * time.Minute
}

func msmodelingJobs() string {
	if v := strings.TrimSpace(os.Getenv("MODBASELIB_MSMODELING_JOBS")); v != "" {
		return v
	}
	return "8"
}

// MapModelToMSModeling converts a ModBaseLib model archive into a throughput-optimizer model id.
func MapModelToMSModeling(m *model.ModelSpec, baseline model.ScenarioBaseline) (string, string, error) {
	name := strings.ToLower(strings.TrimSpace(baseline.ModelName + " " + baseline.ModelCode))
	repo := ""
	simOK := true
	if m != nil {
		name = strings.ToLower(strings.TrimSpace(m.Name + " " + m.Code + " " + m.RepoID))
		repo = strings.TrimSpace(m.RepoID)
		simOK = m.SimulationSupported
	}
	if !simOK {
		return "", "", fmt.Errorf("model %s is not marked simulation_supported", baseline.ModelName)
	}
	switch {
	case strings.Contains(name, "v4.1-flash") || strings.Contains(name, "v4.1 flash"):
		return preferLocalModelPath("deepseek-ai/DeepSeek-V4-Flash"),
			"DeepSeek-V4.1-Flash 尚未进入当前 msModeling 官方支持矩阵，寻优时映射到最接近的 deepseek-ai/DeepSeek-V4-Flash",
			nil
	case strings.Contains(name, "v4-flash"):
		return preferLocalModelPath("deepseek-ai/DeepSeek-V4-Flash"), "", nil
	case strings.Contains(name, "v4-pro") || strings.Contains(name, "v4 pro"):
		return preferLocalModelPath("deepseek-ai/DeepSeek-V4-Pro"), "", nil
	case strings.Contains(name, "glm-5.3") || strings.Contains(name, "glm 5.3"):
		return preferLocalModelPath("zai-org/GLM-5.2"),
			"GLM-5.3-Flash 尚未进入当前 msModeling 官方支持矩阵，寻优时映射到最接近的 zai-org/GLM-5.2",
			nil
	case strings.Contains(name, "hy4.1") || strings.Contains(name, "hy 4.1"):
		return "", "", fmt.Errorf("Hy4.1-Flash is not supported by msModeling throughput-optimizer")
	}
	if repo != "" {
		return preferLocalModelPath(repo), "", nil
	}
	return "", "", fmt.Errorf("cannot map model %q to an msModeling model id", baseline.ModelName)
}

func preferLocalModelPath(modelID string) string {
	if filepath.IsAbs(modelID) {
		return modelID
	}
	if strings.TrimSpace(os.Getenv("MODBASELIB_MSMODELING_PREFER_LOCAL")) != "1" {
		return modelID
	}
	slug := "models--" + strings.ReplaceAll(modelID, "/", "--")
	roots := []string{
		strings.TrimSpace(os.Getenv("HUGGINGFACE_HUB_CACHE")),
		strings.TrimSpace(os.Getenv("HF_HOME")),
		"/opt/vllm-omni/models/hub",
		filepath.Join(os.Getenv("HOME"), ".cache", "huggingface", "hub"),
	}
	for _, root := range roots {
		if root == "" {
			continue
		}
		if strings.HasSuffix(root, "huggingface") {
			root = filepath.Join(root, "hub")
		}
		snapRoot := filepath.Join(root, slug, "snapshots")
		entries, err := os.ReadDir(snapRoot)
		if err != nil {
			continue
		}
		for _, e := range entries {
			localPath := filepath.Join(snapRoot, e.Name())
			if localModelPathSafe(localPath) {
				return localPath
			}
		}
	}
	return modelID
}

func localModelPathSafe(path string) bool {
	cfg := filepath.Join(path, "config.json")
	for _, p := range []string{path, cfg} {
		st, err := os.Stat(p)
		if err != nil {
			return false
		}
		if st.Mode().Perm()&0o022 != 0 {
			return false
		}
	}
	return true
}

// MapDeviceToMSModeling converts a card profile into an installed msModeling device name.
func MapDeviceToMSModeling(card *model.AICardProfile, chipModel string) (string, string) {
	if card != nil {
		name := strings.TrimSpace(card.SimHardwareName)
		if officialMSModelingDevices[name] {
			return name, ""
		}
	}
	chip := chipModel
	hbm := 0.0
	if card != nil {
		if chip == "" {
			chip = card.ChipModel
		}
		hbm = card.HBMCapacityGB
	}
	upper := strings.ToUpper(chip)
	switch {
	case strings.Contains(upper, "950"):
		dev := "ATLAS_950_486T_128G"
		if hbm >= 136 {
			dev = "ATLAS_950_486T_144G"
		} else if hbm > 0 && hbm < 112 {
			dev = "ATLAS_950_486T_96G"
		}
		note := ""
		if card != nil && card.SimHardwareName != "" && card.SimHardwareName != dev {
			note = fmt.Sprintf("硬件档案仿真名 %s 不是当前 msModeling 内置画像，已映射到 %s", card.SimHardwareName, dev)
		} else if card == nil || card.SimHardwareName == "" {
			note = fmt.Sprintf("未配置官方仿真画像，已按芯片/显存映射到 %s", dev)
		}
		return dev, note
	case strings.Contains(upper, "910C") || strings.Contains(upper, "A3"):
		return "ATLAS_800_A3_752T_128G_DIE", mappingNote(card, "ATLAS_800_A3_752T_128G_DIE")
	case strings.Contains(upper, "910B3"):
		return "ATLAS_800_A2_313T_64G", mappingNote(card, "ATLAS_800_A2_313T_64G")
	case strings.Contains(upper, "910B"):
		return "ATLAS_800_A2_376T_64G", mappingNote(card, "ATLAS_800_A2_376T_64G")
	}
	return "ATLAS_950_486T_128G", "无法识别目标芯片，已回退到 ATLAS_950_486T_128G"
}

func mappingNote(card *model.AICardProfile, dev string) string {
	if card != nil && card.SimHardwareName != "" && card.SimHardwareName != dev {
		return fmt.Sprintf("硬件档案仿真名 %s 不是当前 msModeling 内置画像，已映射到 %s", card.SimHardwareName, dev)
	}
	return ""
}

func mapLinearQuant(quant string) string {
	q := strings.ToUpper(strings.TrimSpace(quant))
	switch {
	case strings.Contains(q, "MXFP"):
		return "MXFP4"
	case strings.Contains(q, "FP8"):
		return "FP8"
	case strings.Contains(q, "W4A8"):
		return "W4A8_DYNAMIC"
	case strings.Contains(q, "W8A8"):
		return "W8A8_DYNAMIC"
	case q == "" || q == "BF16" || q == "FP16":
		return "DISABLED"
	default:
		return "W8A8_DYNAMIC"
	}
}

func mapAttentionQuant(kv string) string {
	k := strings.ToLower(strings.TrimSpace(kv))
	switch {
	case strings.Contains(k, "fp8"):
		return "FP8"
	case strings.Contains(k, "int8") || strings.Contains(k, "c8"):
		return "INT8"
	default:
		return "DISABLED"
	}
}

func isPDDeployMode(mode string) bool {
	m := strings.ToLower(mode)
	return strings.Contains(m, "pd-disagg") || strings.Contains(m, "pd-memcache") || strings.Contains(m, "pd分离")
}

func baselineRoleNPUs(role *model.RoleParallelConfig, fallback int) int {
	if role != nil && role.NPUs > 0 {
		return role.NPUs
	}
	if fallback > 0 {
		return fallback
	}
	return 1
}

func baselineSpecDecode(b model.ScenarioBaseline, m *model.ModelSpec) (method string, tokens int, enabled bool) {
	role := b.ParallelConfig.Decode
	if role == nil {
		role = b.ParallelConfig.Colocated
	}
	if role != nil && role.EnableSpecDecode {
		enabled = true
		tokens = role.SpecTokens
	}
	methodName := ""
	if m != nil {
		methodName = strings.ToLower(m.SpecDecodeMethod)
	}
	switch {
	case strings.Contains(methodName, "dspark"):
		method = "dspark"
	case strings.Contains(methodName, "dflash"):
		method = "dflash"
	case strings.Contains(methodName, "mtp"):
		method = "mtp"
	}
	if enabled && method == "" {
		method = "mtp"
	}
	if method == "mtp" && tokens <= 0 {
		tokens = 1
	}
	return method, tokens, enabled && method != ""
}

func baselineUsesCompile(b model.ScenarioBaseline) bool {
	for _, role := range []*model.RoleParallelConfig{b.ParallelConfig.Colocated, b.ParallelConfig.Decode, b.ParallelConfig.Prefill} {
		if role != nil && strings.TrimSpace(role.ACLGraphMode) != "" {
			return true
		}
	}
	return false
}

// BuildThroughputOptimizerArgs constructs CLI args from the scene request and matched baseline.
func BuildThroughputOptimizerArgs(req model.RecommendRequest, baseline model.ScenarioBaseline, spec *model.ModelSpec, card *model.AICardProfile) (modelID, device, mode string, args []string, notes []string, err error) {
	modelID, modelNote, err := MapModelToMSModeling(spec, baseline)
	if err != nil {
		return "", "", "", nil, nil, err
	}
	if modelNote != "" {
		notes = append(notes, modelNote)
	}
	chip := req.ChipModel
	if chip == "" && card != nil {
		chip = card.ChipModel
	}
	if chip == "" {
		chip = baseline.ChipModel
	}
	device, deviceNote := MapDeviceToMSModeling(card, chip)
	if deviceNote != "" {
		notes = append(notes, deviceNote)
	}

	inLen := req.InputLen
	if inLen <= 0 {
		inLen = baseline.InputLenAvg
	}
	outLen := req.OutputLen
	if outLen <= 0 {
		outLen = baseline.OutputLenAvg
	}
	if inLen <= 0 || outLen <= 0 {
		return "", "", "", nil, nil, fmt.Errorf("input_len and output_len are required for simulation")
	}
	numDevices := req.TotalNPUs
	if req.DeployHardwareConfig != nil && req.DeployHardwareConfig.TotalCards > 0 {
		numDevices = req.DeployHardwareConfig.TotalCards
	}
	if numDevices <= 0 {
		numDevices = baseline.TotalNPUs
	}
	if numDevices <= 0 {
		numDevices = 1
	}
	ttft := req.TargetTTFTMS
	if ttft <= 0 {
		ttft = baseline.TargetTTFTMS
	}
	if ttft <= 0 {
		ttft = baseline.TTFTP90MS
	}
	tpot := req.TargetTPOTMS
	if tpot <= 0 {
		tpot = baseline.TargetTPOTMS
	}
	if tpot <= 0 {
		tpot = baseline.TPOTP90MS
	}

	quant := req.Quantization
	if quant == "" {
		quant = baseline.Quantization
	}
	args = []string{
		"inference", "throughput-optimizer", modelID,
		"--device", device,
		"--num-devices", strconv.Itoa(numDevices),
		"--input-length", strconv.Itoa(inLen),
		"--output-length", strconv.Itoa(outLen),
		"--quantize-linear-action", mapLinearQuant(quant),
		"--quantize-attention-action", mapAttentionQuant(baseline.KVCacheDtype),
		"--performance-model", "analytic",
		"--jobs", msmodelingJobs(),
		"--log-level", "error",
	}
	if ttft > 0 {
		args = append(args, "--ttft-limit", strconv.FormatFloat(ttft, 'f', -1, 64))
	}
	if tpot > 0 {
		args = append(args, "--tpot-limit", strconv.FormatFloat(tpot, 'f', -1, 64))
	}
	if baseline.PrefixCacheHitRatio > 0 {
		args = append(args, "--prefix-cache-hit-rate", strconv.FormatFloat(baseline.PrefixCacheHitRatio, 'f', -1, 64))
	}
	if baselineUsesCompile(baseline) {
		args = append(args, "--compile")
	}
	if method, tokens, ok := baselineSpecDecode(baseline, spec); ok {
		args = append(args, "--speculative-method", method)
		if tokens > 0 {
			args = append(args, "--num-speculative-tokens", strconv.Itoa(tokens))
		}
	}

	mode = "aggregation"
	if isPDDeployMode(baseline.DeployMode) {
		pDev := baselineRoleNPUs(baseline.ParallelConfig.Prefill, baseline.NPUsPerNode)
		dDev := baselineRoleNPUs(baseline.ParallelConfig.Decode, baseline.NPUsPerNode)
		if pDev+dDev > numDevices {
			return "", "", "", nil, nil, fmt.Errorf("PD baseline needs %d+%d cards per P/D instance, but target quota is %d", pDev, dDev, numDevices)
		}
		mode = "pd_ratio"
		args = append(args,
			"--enable-optimize-prefill-decode-ratio",
			"--prefill-devices-per-instance", strconv.Itoa(pDev),
			"--decode-devices-per-instance", strconv.Itoa(dDev),
		)
		if strings.Contains(strings.ToLower(baseline.DeployMode), "memcache") {
			notes = append(notes, "基线启用了 KV 池化；当前 throughput-optimizer 不单独建模 Memcache，配比寻优按 PD 分离路径执行")
		}
	}
	return modelID, device, mode, args, notes, nil
}

// RunThroughputOptimizer invokes msModeling and parses the best configuration.
func RunThroughputOptimizer(ctx context.Context, req model.RecommendRequest, baseline model.ScenarioBaseline, spec *model.ModelSpec, card *model.AICardProfile) (*model.SimulationOptimizeResult, error) {
	bin, ok := MSModelingAvailable()
	if !ok {
		return nil, fmt.Errorf("msmodeling CLI not found; set MODBASELIB_MSMODELING_BIN")
	}
	modelID, device, mode, args, notes, err := BuildThroughputOptimizerArgs(req, baseline, spec, card)
	if err != nil {
		return nil, err
	}
	if ctx == nil {
		ctx = context.Background()
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, msmodelingTimeout())
		defer cancel()
	}

	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Env = append(os.Environ(), "PYTHONUNBUFFERED=1")
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	start := time.Now()
	runErr := cmd.Run()
	elapsed := time.Since(start).Seconds()
	raw := stdout.String() + "\n" + stderr.String()
	parsed := ParseThroughputOptimizerOutput(raw, mode)
	parsed.Engine = msmodelingEngineName
	parsed.MetricKind = msmodelingMetricKind
	parsed.ModelID = modelID
	parsed.Device = device
	parsed.Mode = mode
	parsed.Command = append([]string{bin}, args...)
	parsed.ElapsedSec = elapsed
	if parsed.ElapsedSec <= 0 {
		if m := reElapsed.FindStringSubmatch(stripANSI(raw)); len(m) == 2 {
			parsed.ElapsedSec, _ = strconv.ParseFloat(m[1], 64)
		}
	}
	if len(notes) > 0 {
		if parsed.ModelMappingNote == "" {
			for _, n := range notes {
				if strings.Contains(n, "模型") || strings.Contains(n, "Flash") || strings.Contains(n, "GLM") {
					parsed.ModelMappingNote = n
				}
			}
		}
		if parsed.DeviceMappingNote == "" {
			for _, n := range notes {
				if strings.Contains(n, "画像") || strings.Contains(n, "映射到") || strings.Contains(n, "芯片") {
					parsed.DeviceMappingNote = n
				}
			}
		}
	}
	if runErr != nil && parsed.Status != "OK" {
		parsed.Status = "FAILED"
		parsed.Error = strings.TrimSpace(runErr.Error() + " " + lastNonEmptyLines(stripANSI(raw), 8))
		return parsed, fmt.Errorf("throughput-optimizer failed: %s", parsed.Error)
	}
	if parsed.Status != "OK" {
		if parsed.Error == "" {
			parsed.Error = "throughput-optimizer returned no feasible configuration"
		}
		return parsed, fmt.Errorf("%s", parsed.Error)
	}
	if parsed.Mode == "pd_ratio" && parsed.BalancedQPS > 0 {
		outLen := req.OutputLen
		if outLen <= 0 {
			outLen = baseline.OutputLenAvg
		}
		if outLen > 0 {
			parsed.ThroughputTPS = parsed.BalancedQPS * float64(outLen)
		}
	}
	parsed.SummaryNote = buildSimSummaryNote(parsed, notes)
	parsed.ConfigDiffs = buildSimDiffs(req, baseline, parsed, notes)
	return parsed, nil
}

func stripANSI(s string) string {
	return reANSI.ReplaceAllString(s, "")
}

func lastNonEmptyLines(s string, n int) string {
	lines := strings.Split(s, "\n")
	var keep []string
	for i := len(lines) - 1; i >= 0 && len(keep) < n; i-- {
		line := strings.TrimSpace(lines[i])
		if line != "" {
			keep = append([]string{line}, keep...)
		}
	}
	return strings.Join(keep, " | ")
}

func parseParallel(label string) (tp, pp, dp int) {
	m := reParallel.FindStringSubmatch(label)
	if len(m) != 4 {
		return 0, 0, 0
	}
	tp, _ = strconv.Atoi(m[1])
	pp, _ = strconv.Atoi(m[2])
	dp, _ = strconv.Atoi(m[3])
	return tp, pp, dp
}

// ParseThroughputOptimizerOutput extracts the best configuration from CLI stdout.
func ParseThroughputOptimizerOutput(raw, mode string) *model.SimulationOptimizeResult {
	text := stripANSI(raw)
	out := &model.SimulationOptimizeResult{Status: "FAILED", Mode: mode, MetricKind: msmodelingMetricKind, Engine: msmodelingEngineName}
	if reNoConfig.MatchString(text) {
		out.Status = "NO_FEASIBLE"
		out.Error = "No configurations satisfy the current TTFT/TPOT filters"
		return out
	}
	if mode == "pd_ratio" || strings.Contains(text, "PD Ratio:") {
		out.Mode = "pd_ratio"
		if m := rePDRatio.FindStringSubmatch(text); len(m) == 2 {
			out.PDRatio, _ = strconv.ParseFloat(m[1], 64)
		}
		if m := rePrefillQPS.FindStringSubmatch(text); len(m) == 6 {
			out.PrefillQPS, _ = strconv.ParseFloat(m[1], 64)
			out.TTFTMS, _ = strconv.ParseFloat(m[2], 64)
			out.PrefillParallel = strings.Join(strings.Fields(m[3]), " ")
			out.PrefillTP, _, out.PrefillDP = parseParallel(m[3])
			out.PrefillBatchSize, _ = strconv.Atoi(m[4])
			out.PrefillConcurrency, _ = strconv.Atoi(m[5])
		}
		if m := reDecodeQPS.FindStringSubmatch(text); len(m) == 6 {
			out.DecodeQPS, _ = strconv.ParseFloat(m[1], 64)
			out.TPOTMS, _ = strconv.ParseFloat(m[2], 64)
			out.DecodeParallel = strings.Join(strings.Fields(m[3]), " ")
			out.DecodeTP, _, out.DecodeDP = parseParallel(m[3])
			out.DecodeBatchSize, _ = strconv.Atoi(m[4])
			out.DecodeConcurrency, _ = strconv.Atoi(m[5])
		}
		if m := rePInstances.FindStringSubmatch(text); len(m) == 3 {
			out.PInstances, _ = strconv.Atoi(m[1])
			out.PrefillDevices, _ = strconv.Atoi(m[2])
			if out.PInstances > 0 {
				out.PrefillDevices = out.PrefillDevices / out.PInstances
			}
		}
		if m := reDInstances.FindStringSubmatch(text); len(m) == 3 {
			out.DInstances, _ = strconv.Atoi(m[1])
			out.DecodeDevices, _ = strconv.Atoi(m[2])
			if out.DInstances > 0 {
				out.DecodeDevices = out.DecodeDevices / out.DInstances
			}
		}
		if m := reBalancedQPS.FindStringSubmatch(text); len(m) == 2 {
			out.BalancedQPS, _ = strconv.ParseFloat(m[1], 64)
		}
		out.Concurrency = out.DecodeConcurrency
		if out.PrefillConcurrency > out.Concurrency {
			out.Concurrency = out.PrefillConcurrency
		}
		if out.BalancedQPS > 0 {
			out.ThroughputTPS = out.BalancedQPS
		}
		if out.TTFTMS > 0 && out.TPOTMS > 0 && out.PDRatio > 0 {
			out.Status = "OK"
			out.Parallel = fmt.Sprintf("P %s + D %s", out.PrefillParallel, out.DecodeParallel)
			out.TP = out.DecodeTP
			out.DP = out.DecodeDP
		}
		return out
	}

	out.Mode = "aggregation"
	if m := reBestThroughput.FindStringSubmatch(text); len(m) == 2 {
		out.ThroughputTPS, _ = strconv.ParseFloat(m[1], 64)
	}
	if m := reAggTTFT.FindStringSubmatch(text); len(m) == 2 {
		out.TTFTMS, _ = strconv.ParseFloat(m[1], 64)
	}
	if m := reAggTPOT.FindStringSubmatch(text); len(m) == 2 {
		out.TPOTMS, _ = strconv.ParseFloat(m[1], 64)
	}
	if m := reAggTableRow.FindStringSubmatch(text); len(m) == 8 {
		if out.ThroughputTPS == 0 {
			out.ThroughputTPS, _ = strconv.ParseFloat(m[1], 64)
		}
		if out.TTFTMS == 0 {
			out.TTFTMS, _ = strconv.ParseFloat(m[2], 64)
		}
		if out.TPOTMS == 0 {
			out.TPOTMS, _ = strconv.ParseFloat(m[3], 64)
		}
		out.Concurrency, _ = strconv.Atoi(m[4])
		out.NumDevices, _ = strconv.Atoi(m[5])
		out.Parallel = strings.Join(strings.Fields(m[6]), " ")
		out.TP, out.PP, out.DP = parseParallel(m[6])
		out.BatchSize, _ = strconv.Atoi(m[7])
	}
	if out.ThroughputTPS > 0 && (out.TTFTMS > 0 || out.TPOTMS > 0) {
		out.Status = "OK"
	}
	return out
}

func buildSimSummaryNote(sim *model.SimulationOptimizeResult, notes []string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "已调用 msModeling throughput-optimizer（%s）。仿真 TTFT/TPOT 为解析平均值，不是 P50/P90。", sim.Mode)
	if sim.Mode == "pd_ratio" {
		fmt.Fprintf(&b, " 最优 PD 配比 %.2f，P=%d 实例 / D=%d 实例，均衡 QPS %.2f req/s，TTFT %.2f ms，TPOT %.2f ms。",
			sim.PDRatio, sim.PInstances, sim.DInstances, sim.BalancedQPS, sim.TTFTMS, sim.TPOTMS)
	} else {
		fmt.Fprintf(&b, " 最优并行 %s，并发 %d，batch %d，吞吐 %.2f token/s，TTFT %.2f ms，TPOT %.2f ms。",
			sim.Parallel, sim.Concurrency, sim.BatchSize, sim.ThroughputTPS, sim.TTFTMS, sim.TPOTMS)
	}
	for _, n := range notes {
		b.WriteString(" ")
		b.WriteString(n)
		if !strings.HasSuffix(n, "。") {
			b.WriteString("。")
		}
	}
	return b.String()
}

func buildSimDiffs(req model.RecommendRequest, baseline model.ScenarioBaseline, sim *model.SimulationOptimizeResult, notes []string) []model.SimConfigDiff {
	var diffs []model.SimConfigDiff
	targetCards := req.TotalNPUs
	if req.DeployHardwareConfig != nil && req.DeployHardwareConfig.TotalCards > 0 {
		targetCards = req.DeployHardwareConfig.TotalCards
	}
	if targetCards <= 0 {
		targetCards = baseline.TotalNPUs
	}
	if sim.Device != "" {
		diffs = append(diffs, model.SimConfigDiff{
			Item:        "仿真设备画像",
			BaselineVal: baseline.ChipModel,
			SimVal:      sim.Device,
			Reason:      firstNonEmpty(sim.DeviceMappingNote, "按目标硬件映射到 msModeling 内置设备画像后执行寻优"),
		})
	}
	if sim.ModelID != "" {
		diffs = append(diffs, model.SimConfigDiff{
			Item:        "仿真模型",
			BaselineVal: baseline.ModelName,
			SimVal:      sim.ModelID,
			Reason:      firstNonEmpty(sim.ModelMappingNote, "使用当前场景模型配置加载 throughput-optimizer"),
		})
	}
	if targetCards != baseline.TotalNPUs || req.InputLen != baseline.InputLenAvg || req.OutputLen != baseline.OutputLenAvg {
		diffs = append(diffs, model.SimConfigDiff{
			Item:        "场景负载与规模",
			BaselineVal: fmt.Sprintf("%d卡 · 输入%d/输出%d · 并发%d", baseline.TotalNPUs, baseline.InputLenAvg, baseline.OutputLenAvg, baseline.Concurrency),
			SimVal:      fmt.Sprintf("%d卡 · 输入%d/输出%d", targetCards, firstPositive(req.InputLen, baseline.InputLenAvg), firstPositive(req.OutputLen, baseline.OutputLenAvg)),
			Reason:      "以当前推荐场景的目标规模和负载作为寻优约束，而不是沿用基线原始 workload",
		})
	}
	if sim.Mode == "pd_ratio" {
		diffs = append(diffs, model.SimConfigDiff{
			Item:        "PD 配比与并行",
			BaselineVal: baseline.TopologySummary,
			SimVal:      fmt.Sprintf("%dP%dD · P %s · D %s · 均衡QPS %.2f", sim.PInstances, sim.DInstances, sim.PrefillParallel, sim.DecodeParallel, sim.BalancedQPS),
			Reason:      "保持基线 PD 分离形态与单实例卡数，由 throughput-optimizer 搜索 P/D 配比、并行和并发",
		})
	} else if sim.Parallel != "" {
		diffs = append(diffs, model.SimConfigDiff{
			Item:        "并行与批调度策略",
			BaselineVal: baseline.TopologySummary,
			SimVal:      fmt.Sprintf("PD混合 %s · concurrency=%d · batch=%d", sim.Parallel, sim.Concurrency, sim.BatchSize),
			Reason:      "保持基线 PD 混合形态，由 throughput-optimizer 在 TTFT/TPOT 约束下搜索并行、batch 与并发",
		})
	}
	diffs = append(diffs, model.SimConfigDiff{
		Item:        "仿真 SLA 与吞吐",
		BaselineVal: fmt.Sprintf("TTFT P90 %.1fms · TPOT P90 %.1fms · %.0f tok/s", baseline.TTFTP90MS, baseline.TPOTP90MS, baseline.TotalThroughputTPS),
		SimVal:      fmt.Sprintf("仿真均值 TTFT %.2fms · TPOT %.2fms · %.2f tok/s", sim.TTFTMS, sim.TPOTMS, sim.ThroughputTPS),
		Reason:      "throughput-optimizer 输出的是固定长度 workload 下的解析平均值，现场验收仍需按 P90 压测",
	})
	_ = notes
	return diffs
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

func firstPositive(vals ...int) int {
	for _, v := range vals {
		if v > 0 {
			return v
		}
	}
	return 0
}
