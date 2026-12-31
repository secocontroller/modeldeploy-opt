package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"modbaselib/internal/model"
)

const (
	msmodelingEngineName     = "msmodeling-throughput-optimizer"
	msmodelingMetricKind     = "analytic_average"
	defaultMSModelingBaseURL = "http://127.0.0.1:8000"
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
	reNoConfig       = regexp.MustCompile(`No configurations satisfy the current TTFT/TPOT filters|No results found with ttft`)
	reInfoMetrics    = regexp.MustCompile(`TTFT:\s*([0-9.]+)\s*ms,\s*TPOT:\s*([0-9.]+)\s*ms,\s*Output Throughput:\s*([0-9.]+)\s*token/s,\s*Concurrency:\s*(\d+),\s*parallel:\s*(TP=\d+\s*\|\s*PP=\d+\s*\|\s*DP=\d+)`)
	reDumpAggRow     = regexp.MustCompile(`(?m)^\S+\s+(\d+)\s+\S+\s+\S+\s+\S+\s+\d+\s+\d+\s+\d+\s+\d+\s+\d+\s+(\d+)\s+([0-9.]+)\s+([0-9.]+)\s+([0-9.]+)\s+[0-9.]+\s+(TP=\d+\s*\|\s*PP=\d+\s*\|\s*DP=\d+)\s+(\d+)\s+`)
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
	"ATLAS_850_486T_112G_ROCE":        true,
	"ATLAS_850_486T_128G_ROCE":        true,
	"ATLAS_850E_486T_96G_ROCE":        true,
	"ATLAS_850E_425T_96G_ROCE":        true,
	"ATLAS_850_486T_112G_FM16":        true,
	"ATLAS_850_486T_128G_FM16":        true,
	"ATLAS_850E_486T_96G_FM16":        true,
	"ATLAS_850E_425T_96G_FM16":        true,
	"ATLAS_950_486T_128G":             true,
	"ATLAS_950_486T_96G":              true,
	"ATLAS_950_486T_144G":             true,
}

// MSModelingBackendInfo describes the currently detected msModeling backend mode.
type MSModelingBackendInfo struct {
	Available bool   `json:"available"`
	Mode      string `json:"mode"` // http | cli | unavailable
	Endpoint  string `json:"endpoint,omitempty"`
	BinPath   string `json:"bin_path,omitempty"`
	Error     string `json:"error,omitempty"`
}

// ThroughputOptimizerSpec is the normalized simulation spec shared by HTTP and CLI backends.
type ThroughputOptimizerSpec struct {
	ModelID          string
	Device           string
	Mode             string // aggregation | pd_ratio | disagg_prefill | disagg_decode
	NumDevices       int
	InputLen         int
	OutputLen        int
	MaxConcurrency   int
	MaxBatchedTokens int
	TTFTLimit        float64
	TPOTLimit        float64
	TargetQPS        float64
	PrefixCacheRate  float64
	QuantLinear      string
	QuantAttention   string
	Compile          bool
	SpecMethod       string
	NumSpecTokens    int
	PrefillDevices   int
	DecodeDevices    int
	EnableDecodeKVO  bool
	EnablePrefillKVO bool
	Notes            []string
}

// SimProgressFunc receives live progress notifications from HTTP/CLI execution.
type SimProgressFunc func(progress float64, text string, remoteJobID string)

// MSModelingBaseURL returns the configured msModeling FastAPI base URL, or "" if explicitly disabled.
func MSModelingBaseURL() string {
	raw := strings.TrimSpace(os.Getenv("MODBASELIB_MSMODELING_URL"))
	switch strings.ToLower(raw) {
	case "disabled", "off", "none":
		return ""
	case "":
		return defaultMSModelingBaseURL
	default:
		return strings.TrimRight(raw, "/")
	}
}

// MSModelingMockMode reports whether server-wide fast mock simulation mode is enabled via env.
func MSModelingMockMode() bool {
	return strings.EqualFold(strings.TrimSpace(os.Getenv("MODBASELIB_MSMODELING_MODE")), "mock")
}

// CheckMSModelingStatus probes the msModeling HTTP backend first, then falls back to local CLI detection.
func CheckMSModelingStatus(ctx context.Context) MSModelingBackendInfo {
	if MSModelingMockMode() {
		return MSModelingBackendInfo{
			Available: true,
			Mode:      "mock",
			Endpoint:  "mock://local-fast-sim",
		}
	}
	baseURL := MSModelingBaseURL()
	httpErr := ""
	if baseURL != "" {
		if ctx == nil {
			ctx = context.Background()
		}
		probeCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
		req, err := http.NewRequestWithContext(probeCtx, http.MethodGet, baseURL+"/api/modules", nil)
		if err == nil {
			client := &http.Client{Timeout: 2 * time.Second}
			resp, err := client.Do(req)
			if err == nil {
				body, _ := io.ReadAll(io.LimitReader(resp.Body, 256*1024))
				_ = resp.Body.Close()
				cancel()
				if resp.StatusCode == http.StatusOK && (bytes.Contains(body, []byte("throughput_optimizer")) || json.Valid(body)) {
					return MSModelingBackendInfo{
						Available: true,
						Mode:      "http",
						Endpoint:  baseURL,
					}
				}
				httpErr = fmt.Sprintf("HTTP %d from %s/api/modules", resp.StatusCode, baseURL)
			} else {
				cancel()
				httpErr = err.Error()
			}
		} else {
			cancel()
			httpErr = err.Error()
		}
	}

	if bin := resolveMSModelingBin(); bin != "" {
		return MSModelingBackendInfo{
			Available: true,
			Mode:      "cli",
			BinPath:   bin,
		}
	}

	errMsg := httpErr
	if baseURL == "" {
		errMsg = "HTTP backend disabled and local msmodeling CLI not found"
	} else if errMsg == "" {
		errMsg = fmt.Sprintf("msModeling HTTP %s unreachable and local CLI not found", baseURL)
	}
	return MSModelingBackendInfo{
		Available: false,
		Mode:      "unavailable",
		Endpoint:  baseURL,
		Error:     errMsg,
	}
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
	return 30 * time.Minute
}

func msmodelingJobs() string {
	if v := strings.TrimSpace(os.Getenv("MODBASELIB_MSMODELING_JOBS")); v != "" {
		return v
	}
	return "8"
}

func msmodelingJobsInt() int {
	n, err := strconv.Atoi(msmodelingJobs())
	if err != nil || n <= 0 {
		return 8
	}
	return n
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
		extra := ""
		if hbm >= 136 {
			dev = "ATLAS_950_486T_144G"
		} else if hbm > 0 && hbm < 112 {
			dev = "ATLAS_950_486T_96G"
		} else if hbm >= 110 && hbm <= 116 {
			dev = "ATLAS_850_486T_112G"
			extra = "（按 112GB HBM 容量匹配同显存规格画像）"
		}
		note := ""
		if card != nil && card.SimHardwareName != "" && card.SimHardwareName != dev {
			note = fmt.Sprintf("硬件档案仿真名 %s 不是当前 msModeling 内置画像，已映射到 %s%s", card.SimHardwareName, dev, extra)
		} else if card == nil || card.SimHardwareName == "" {
			note = fmt.Sprintf("未配置官方仿真画像，已按芯片/显存映射到 %s%s", dev, extra)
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

func fitPDInstanceDevices(pDev, dDev, numDevices int) (int, int, string, error) {
	if pDev < 1 {
		pDev = 1
	}
	if dDev < 1 {
		dDev = 1
	}
	if pDev+dDev <= numDevices {
		return pDev, dDev, "", nil
	}
	if numDevices < 2 {
		return 0, 0, "", fmt.Errorf("PD baseline needs %d+%d cards per P/D instance, but target quota is %d", pDev, dDev, numDevices)
	}
	origP, origD := pDev, dDev
	pDev = numDevices * origP / (origP + origD)
	if pDev < 1 {
		pDev = 1
	}
	dDev = numDevices - pDev
	if dDev < 1 {
		dDev = 1
		pDev = numDevices - 1
	}
	note := fmt.Sprintf("目标配额 %d 卡不足以放下基线单实例 Prefill %d + Decode %d 卡，已按目标卡数收缩为 Prefill %d / Decode %d 后继续 PD 配比寻优", numDevices, origP, origD, pDev, dDev)
	return pDev, dDev, note, nil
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

// BuildThroughputOptimizerSpec normalizes request + baseline into a unified simulation spec covering all scenarios.
func BuildThroughputOptimizerSpec(req model.RecommendRequest, baseline model.ScenarioBaseline, spec *model.ModelSpec, card *model.AICardProfile) (*ThroughputOptimizerSpec, error) {
	modelID, modelNote, err := MapModelToMSModeling(spec, baseline)
	if err != nil {
		return nil, err
	}
	var notes []string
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
		return nil, fmt.Errorf("input_len and output_len are required for simulation")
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

	prefixRate := req.PrefixCacheHitRatio
	if !req.PrefixCacheHitRatioSet && prefixRate <= 0 {
		prefixRate = baseline.PrefixCacheHitRatio
	}
	if prefixRate > 0.99 {
		prefixRate = 0.99
	}
	if prefixRate < 0 {
		prefixRate = 0
	}

	specMethod := strings.ToLower(strings.TrimSpace(req.SpeculativeMethod))
	numSpecTokens := req.NumSpeculativeTokens
	if specMethod == "" {
		if m, t, ok := baselineSpecDecode(baseline, spec); ok {
			specMethod = m
			numSpecTokens = t
		}
	} else if specMethod == "mtp" && numSpecTokens <= 0 {
		numSpecTokens = 1
	}

	compileEnabled := req.CompileEnabled || baselineUsesCompile(baseline)
	enableDecodeKVO := req.EnableDecodeKVOffload
	enablePrefillKVO := req.EnablePrefillKVOffload
	if strings.Contains(strings.ToLower(baseline.DeployMode), "memcache") && !enableDecodeKVO && !enablePrefillKVO {
		enableDecodeKVO = true
		notes = append(notes, "基线启用了 KV 池化（Memcache），已联动开启 Decode KV Cache Offload 参数参与仿真评估")
	}

	// Determine scenario mode: explicit SimMode overrides DeployMode / baseline.DeployMode
	mode := "aggregation"
	simMode := strings.ToLower(strings.TrimSpace(req.SimMode))
	switch simMode {
	case "aggregation", "colocated":
		mode = "aggregation"
	case "disagg_prefill", "prefill":
		mode = "disagg_prefill"
		if ttft <= 0 {
			ttft = 150
		}
	case "disagg_decode", "decode":
		mode = "disagg_decode"
		if tpot <= 0 {
			tpot = 15
		}
	case "pd_ratio":
		mode = "pd_ratio"
	default:
		if strings.EqualFold(strings.TrimSpace(req.DeployMode), "Colocated") {
			mode = "aggregation"
		} else if isPDDeployMode(req.DeployMode) || isPDDeployMode(baseline.DeployMode) {
			mode = "pd_ratio"
		}
	}

	out := &ThroughputOptimizerSpec{
		ModelID:          modelID,
		Device:           device,
		Mode:             mode,
		NumDevices:       numDevices,
		InputLen:         inLen,
		OutputLen:        outLen,
		MaxConcurrency:   req.Concurrency,
		MaxBatchedTokens: req.MaxBatchedTokens,
		TTFTLimit:        ttft,
		TPOTLimit:        tpot,
		TargetQPS:        req.TargetQPS,
		PrefixCacheRate:  prefixRate,
		QuantLinear:      mapLinearQuant(quant),
		QuantAttention:   mapAttentionQuant(baseline.KVCacheDtype),
		Compile:          compileEnabled,
		SpecMethod:       specMethod,
		NumSpecTokens:    numSpecTokens,
		EnableDecodeKVO:  enableDecodeKVO,
		EnablePrefillKVO: enablePrefillKVO,
		Notes:            notes,
	}

	if mode == "pd_ratio" {
		if numDevices < 2 && simMode == "" {
			out.Mode = "aggregation"
			out.Notes = append(out.Notes, fmt.Sprintf("目标资源仅 %d 卡，无法部署 PD 分离（至少需 2 卡），已自动切换为 PD 混合寻优", numDevices))
		} else {
			pDev := baselineRoleNPUs(baseline.ParallelConfig.Prefill, baseline.NPUsPerNode)
			dDev := baselineRoleNPUs(baseline.ParallelConfig.Decode, baseline.NPUsPerNode)
			fittedP, fittedD, shrinkNote, fitErr := fitPDInstanceDevices(pDev, dDev, numDevices)
			if fitErr != nil {
				return nil, fitErr
			}
			out.PrefillDevices = fittedP
			out.DecodeDevices = fittedD
			if shrinkNote != "" {
				out.Notes = append(out.Notes, shrinkNote)
			}
		}
	}
	if out.TargetQPS > 0 {
		out.Notes = append(out.Notes, fmt.Sprintf("已启用容量规划约束 target_qps=%.2f req/s，将基于单实例仿真吞吐换算推荐总卡数", out.TargetQPS))
	}
	return out, nil
}

// BuildThroughputOptimizerWebParams converts the normalized spec into exact kebab-case params for msModeling POST /api/jobs.
func BuildThroughputOptimizerWebParams(spec *ThroughputOptimizerSpec) map[string]any {
	params := map[string]any{
		"model-id":                  spec.ModelID,
		"device":                    spec.Device,
		"num-devices":               spec.NumDevices,
		"input-length":              spec.InputLen,
		"output-length":             spec.OutputLen,
		"quantize-linear-action":    spec.QuantLinear,
		"quantize-attention-action": spec.QuantAttention,
		"performance-model":         "analytic",
		"jobs":                      msmodelingJobsInt(),
		"log-level":                 "info",
		"dump-original-results":     true,
	}
	if spec.MaxConcurrency > 0 {
		params["max-concurrency"] = spec.MaxConcurrency
	}
	if spec.MaxBatchedTokens > 0 {
		params["max-batched-tokens"] = spec.MaxBatchedTokens
	}
	if spec.PrefixCacheRate > 0 {
		params["prefix-cache-hit-rate"] = spec.PrefixCacheRate
	}
	if spec.TargetQPS > 0 && spec.Mode != "disagg_prefill" && spec.Mode != "disagg_decode" {
		params["target-qps"] = spec.TargetQPS
	}
	if spec.Compile {
		params["compile"] = true
	}
	if spec.SpecMethod != "" {
		params["speculative-method"] = spec.SpecMethod
		if spec.NumSpecTokens > 0 {
			params["num-speculative-tokens"] = spec.NumSpecTokens
		}
	}
	if spec.EnableDecodeKVO {
		params["enable-decode-kv-offload"] = true
	}
	if spec.EnablePrefillKVO {
		params["enable-prefill-kv-offload"] = true
	}

	switch spec.Mode {
	case "pd_ratio":
		if spec.TTFTLimit > 0 {
			params["ttft-limits"] = []float64{spec.TTFTLimit}
		}
		if spec.TPOTLimit > 0 {
			params["tpot-limits"] = []float64{spec.TPOTLimit}
		}
		params["enable-optimize-prefill-decode-ratio"] = true
		params["prefill-devices-per-instance"] = spec.PrefillDevices
		params["decode-devices-per-instance"] = spec.DecodeDevices
	case "disagg_prefill":
		params["disagg"] = true
		if spec.TTFTLimit > 0 {
			params["ttft-limits"] = []float64{spec.TTFTLimit}
		}
	case "disagg_decode":
		params["disagg"] = true
		if spec.TPOTLimit > 0 {
			params["tpot-limits"] = []float64{spec.TPOTLimit}
		}
	default: // aggregation
		if spec.TTFTLimit > 0 {
			params["ttft-limits"] = []float64{spec.TTFTLimit}
		}
		if spec.TPOTLimit > 0 {
			params["tpot-limits"] = []float64{spec.TPOTLimit}
		}
	}
	return params
}

// BuildThroughputOptimizerArgs constructs CLI args from the scene request and matched baseline.
func BuildThroughputOptimizerArgs(req model.RecommendRequest, baseline model.ScenarioBaseline, spec *model.ModelSpec, card *model.AICardProfile) (modelID, device, mode string, args []string, notes []string, err error) {
	optSpec, err := BuildThroughputOptimizerSpec(req, baseline, spec, card)
	if err != nil {
		return "", "", "", nil, nil, err
	}
	args = []string{
		"inference", "throughput-optimizer", optSpec.ModelID,
		"--device", optSpec.Device,
		"--num-devices", strconv.Itoa(optSpec.NumDevices),
		"--input-length", strconv.Itoa(optSpec.InputLen),
		"--output-length", strconv.Itoa(optSpec.OutputLen),
		"--quantize-linear-action", optSpec.QuantLinear,
		"--quantize-attention-action", optSpec.QuantAttention,
		"--performance-model", "analytic",
		"--jobs", strconv.Itoa(msmodelingJobsInt()),
		"--log-level", "info",
		"--dump-original-results",
	}
	if optSpec.MaxConcurrency > 0 {
		args = append(args, "--max-concurrency", strconv.Itoa(optSpec.MaxConcurrency))
	}
	if optSpec.MaxBatchedTokens > 0 {
		args = append(args, "--max-batched-tokens", strconv.Itoa(optSpec.MaxBatchedTokens))
	}
	if optSpec.PrefixCacheRate > 0 {
		args = append(args, "--prefix-cache-hit-rate", strconv.FormatFloat(optSpec.PrefixCacheRate, 'f', -1, 64))
	}
	if optSpec.TargetQPS > 0 {
		args = append(args, "--target-qps", strconv.FormatFloat(optSpec.TargetQPS, 'f', -1, 64))
	}
	if optSpec.Compile {
		args = append(args, "--compile")
	}
	if optSpec.SpecMethod != "" {
		args = append(args, "--speculative-method", optSpec.SpecMethod)
		if optSpec.NumSpecTokens > 0 {
			args = append(args, "--num-speculative-tokens", strconv.Itoa(optSpec.NumSpecTokens))
		}
	}
	if optSpec.EnableDecodeKVO {
		args = append(args, "--enable-decode-kv-offload")
	}
	if optSpec.EnablePrefillKVO {
		args = append(args, "--enable-prefill-kv-offload")
	}
	switch optSpec.Mode {
	case "pd_ratio":
		if optSpec.TTFTLimit > 0 {
			args = append(args, "--ttft-limit", strconv.FormatFloat(optSpec.TTFTLimit, 'f', -1, 64))
		}
		if optSpec.TPOTLimit > 0 {
			args = append(args, "--tpot-limit", strconv.FormatFloat(optSpec.TPOTLimit, 'f', -1, 64))
		}
		args = append(args,
			"--enable-optimize-prefill-decode-ratio",
			"--prefill-devices-per-instance", strconv.Itoa(optSpec.PrefillDevices),
			"--decode-devices-per-instance", strconv.Itoa(optSpec.DecodeDevices),
		)
	case "disagg_prefill":
		args = append(args, "--disagg")
		if optSpec.TTFTLimit > 0 {
			args = append(args, "--ttft-limit", strconv.FormatFloat(optSpec.TTFTLimit, 'f', -1, 64))
		}
	case "disagg_decode":
		args = append(args, "--disagg")
		if optSpec.TPOTLimit > 0 {
			args = append(args, "--tpot-limit", strconv.FormatFloat(optSpec.TPOTLimit, 'f', -1, 64))
		}
	default:
		if optSpec.TTFTLimit > 0 {
			args = append(args, "--ttft-limit", strconv.FormatFloat(optSpec.TTFTLimit, 'f', -1, 64))
		}
		if optSpec.TPOTLimit > 0 {
			args = append(args, "--tpot-limit", strconv.FormatFloat(optSpec.TPOTLimit, 'f', -1, 64))
		}
	}
	return optSpec.ModelID, optSpec.Device, optSpec.Mode, args, optSpec.Notes, nil
}

// RunThroughputOptimizer invokes msModeling (auto-preferring HTTP backend, falling back to CLI).
func RunThroughputOptimizer(ctx context.Context, req model.RecommendRequest, baseline model.ScenarioBaseline, spec *model.ModelSpec, card *model.AICardProfile) (*model.SimulationOptimizeResult, error) {
	return RunThroughputOptimizerWithProgress(ctx, req, baseline, spec, card, nil)
}

// RunThroughputOptimizerWithProgress invokes msModeling with optional live progress reporting.
func RunThroughputOptimizerWithProgress(ctx context.Context, req model.RecommendRequest, baseline model.ScenarioBaseline, spec *model.ModelSpec, card *model.AICardProfile, onProgress SimProgressFunc) (*model.SimulationOptimizeResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if req.FastSimMode || MSModelingMockMode() {
		return RunThroughputOptimizerMock(ctx, req, baseline, spec, card, onProgress)
	}
	status := CheckMSModelingStatus(ctx)
	switch status.Mode {
	case "http":
		return RunThroughputOptimizerHTTP(ctx, status.Endpoint, req, baseline, spec, card, onProgress)
	case "cli":
		return runThroughputOptimizerCLI(ctx, status.BinPath, req, baseline, spec, card, onProgress)
	default:
		urlHint := MSModelingBaseURL()
		if urlHint == "" {
			urlHint = "(disabled)"
		}
		return nil, fmt.Errorf("未检测到可用的 msModeling 服务（HTTP %s 不可达且本地未找到 msmodeling CLI）。请确认 msModeling 后端已启动，或通过环境变量 MODBASELIB_MSMODELING_URL / MODBASELIB_MSMODELING_BIN 指定地址。", urlHint)
	}
}

// RunThroughputOptimizerMock runs the real input builder, synthesizes schema-identical
// msModeling result records grounded in baseline/card physics, and feeds them through
// the real output parser and recipe pipeline for fast end-to-end integration testing.
func RunThroughputOptimizerMock(ctx context.Context, req model.RecommendRequest, baseline model.ScenarioBaseline, spec *model.ModelSpec, card *model.AICardProfile, onProgress SimProgressFunc) (*model.SimulationOptimizeResult, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	start := time.Now()
	optSpec, err := BuildThroughputOptimizerSpec(req, baseline, spec, card)
	if err != nil {
		return nil, err
	}
	webParams := BuildThroughputOptimizerWebParams(optSpec)
	remoteJobID := fmt.Sprintf("mock-%d", time.Now().UnixMilli())

	stages := []struct {
		progress float64
		text     string
		delay    time.Duration
	}{
		{0.15, fmt.Sprintf("快速模拟：已校验并构造 msModeling 标准输入 (%s)...", optSpec.Mode), 150 * time.Millisecond},
		{0.45, "快速模拟：正在生成候选并行策略与 Batch 组合...", 180 * time.Millisecond},
		{0.80, "快速模拟：正在按 SLA 约束筛选最优吞吐方案...", 180 * time.Millisecond},
		{0.95, "快速模拟：正在解析标准输出并写入配方...", 120 * time.Millisecond},
	}
	for _, st := range stages {
		if onProgress != nil {
			onProgress(st.progress, st.text, remoteJobID)
		}
		if err := mockWaitStep(ctx, st.delay); err != nil {
			return nil, err
		}
	}

	records := buildMockMSModelingRecords(optSpec, req, baseline, card)
	parsed := ParseThroughputOptimizerRecords(records, optSpec.Mode, optSpec, req, baseline)
	parsed.BackendMode = "mock"
	parsed.RemoteJobID = remoteJobID
	parsed.Engine = msmodelingEngineName
	parsed.MetricKind = msmodelingMetricKind
	parsed.ModelID = optSpec.ModelID
	parsed.Device = optSpec.Device
	parsed.InputParams = webParams
	parsed.ElapsedSec = time.Since(start).Seconds()
	finalizeSimResult(parsed, optSpec, req, baseline)
	if parsed.SummaryNote != "" {
		parsed.SummaryNote = "[快速模拟模式 · 输入/输出与真实 msModeling 一致] " + parsed.SummaryNote
	} else {
		parsed.SummaryNote = "[快速模拟模式 · 输入/输出与真实 msModeling 一致]"
	}
	if onProgress != nil {
		onProgress(1.0, "快速模拟完成，已按标准结构解析并生成配方", remoteJobID)
	}
	return parsed, nil
}

func mockWaitStep(ctx context.Context, d time.Duration) error {
	if d <= 0 {
		return ctx.Err()
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func mockRound2(v float64) float64 {
	return math.Round(v*100) / 100
}

func mockParallelOptions(n int) []string {
	if n <= 1 {
		return []string{"tp1 pp1 dp1"}
	}
	if n == 2 {
		return []string{"tp1 pp1 dp2", "tp2 pp1 dp1"}
	}
	if n == 4 {
		return []string{"tp2 pp1 dp2", "tp1 pp1 dp4", "tp4 pp1 dp1"}
	}
	if n >= 8 && n%8 == 0 {
		pp := n / 8
		if pp <= 1 {
			return []string{"tp2 pp1 dp4", "tp1 pp1 dp8", "tp4 pp1 dp2"}
		}
		return []string{
			fmt.Sprintf("tp2 pp%d dp4", pp),
			fmt.Sprintf("tp1 pp%d dp8", pp),
			fmt.Sprintf("tp4 pp%d dp2", pp),
		}
	}
	if n%2 == 0 {
		return []string{
			fmt.Sprintf("tp2 pp1 dp%d", n/2),
			fmt.Sprintf("tp1 pp1 dp%d", n),
			fmt.Sprintf("tp%d pp1 dp1", n),
		}
	}
	return []string{fmt.Sprintf("tp1 pp1 dp%d", n), fmt.Sprintf("tp%d pp1 dp1", n)}
}

func buildMockMSModelingRecords(optSpec *ThroughputOptimizerSpec, req model.RecommendRequest, baseline model.ScenarioBaseline, card *model.AICardProfile) []msmodelingResultRecord {
	totalDev := maxInt(optSpec.NumDevices, 1)
	baseDev := maxInt(baseline.TotalNPUs, 1)
	inLen := maxInt(optSpec.InputLen, 4096)
	outLen := maxInt(optSpec.OutputLen, 1024)
	baseIn := maxInt(baseline.InputLenAvg, 4096)
	baseOut := maxInt(baseline.OutputLenAvg, 1024)

	baseTTFT := baseline.TTFTP90MS
	if baseTTFT <= 0 {
		baseTTFT = 140.0
	}
	baseTPOT := baseline.TPOTP90MS
	if baseTPOT <= 0 {
		baseTPOT = 10.0
	}
	baseTPS := baseline.TotalThroughputTPS
	if baseTPS <= 0 {
		baseTPS = float64(totalDev) * 180.0
	}
	cardHBM := 128.0
	if card != nil && card.HBMCapacityGB > 0 {
		cardHBM = float64(card.HBMCapacityGB)
	}
	computeScale := 1.0
	if card != nil && card.FP16BF16TFLOPS != nil && *card.FP16BF16TFLOPS > 0 {
		computeScale = math.Max(0.6, math.Min(1.6, 500.0/(*card.FP16BF16TFLOPS)))
	}

	devScale := math.Pow(float64(baseDev)/float64(totalDev), 0.72)
	inScale := math.Pow(float64(inLen)/float64(baseIn), 0.75)
	outScale := math.Pow(float64(outLen)/float64(baseOut), 0.25)

	estTTFT := baseTTFT * devScale * inScale * computeScale
	estTPOT := baseTPOT * math.Pow(float64(baseDev)/float64(totalDev), 0.35) * outScale * computeScale
	if optSpec.TTFTLimit > 0 {
		// Anchor best mock candidate cleanly inside SLA when reasonably close
		if estTTFT > optSpec.TTFTLimit*0.95 {
			estTTFT = optSpec.TTFTLimit * 0.86
		}
		if estTTFT < optSpec.TTFTLimit*0.40 {
			estTTFT = optSpec.TTFTLimit * 0.62
		}
	}
	if optSpec.TPOTLimit > 0 {
		if estTPOT > optSpec.TPOTLimit*0.95 {
			estTPOT = optSpec.TPOTLimit * 0.84
		}
		if estTPOT < optSpec.TPOTLimit*0.40 {
			estTPOT = optSpec.TPOTLimit * 0.65
		}
	}
	if estTTFT < 25 {
		estTTFT = 25
	}
	if estTPOT < 3 {
		estTPOT = 3
	}

	tpsScale := (float64(totalDev) / float64(baseDev)) / math.Max(0.5, computeScale)
	baseEstTPS := baseTPS * tpsScale
	if baseEstTPS < 200 {
		baseEstTPS = float64(totalDev) * 150.0
	}

	if optSpec.Mode == "pd_ratio" {
		pDev := maxInt(optSpec.PrefillDevices, 1)
		dDev := maxInt(optSpec.DecodeDevices, 1)
		pOpts := mockParallelOptions(pDev)
		dOpts := mockParallelOptions(dDev)
		pInst, dInst := derivePDInstanceCounts(1.0, pDev, dDev, totalDev)
		if pInst <= 0 {
			pInst = 1
		}
		if dInst <= 0 {
			dInst = 1
		}
		pRatio := mockRound2(float64(pInst) / float64(dInst))
		baseQPS := baseEstTPS / float64(maxInt(outLen, 1))
		if optSpec.TargetQPS > 0 && baseQPS < optSpec.TargetQPS*0.6 {
			baseQPS = optSpec.TargetQPS * 0.92
		}
		baseConc := maxInt(optSpec.MaxConcurrency, maxInt(baseline.Concurrency, 32))

		candidates := []struct {
			pPar     string
			dPar     string
			ttftMult float64
			tpotMult float64
			qpsMult  float64
			pBatch   int
			dBatch   int
			pConc    int
			dConc    int
			pInst    int
			dInst    int
		}{
			{
				pPar: pOpts[0], dPar: dOpts[0],
				ttftMult: 0.94, tpotMult: 0.93, qpsMult: 1.08,
				pBatch: maxInt(8, baseConc/2), dBatch: maxInt(16, baseConc),
				pConc: maxInt(16, baseConc), dConc: maxInt(24, int(math.Round(float64(baseConc)*1.25))),
				pInst: pInst, dInst: dInst,
			},
			{
				pPar: pOpts[min(1, len(pOpts)-1)], dPar: dOpts[min(1, len(dOpts)-1)],
				ttftMult: 0.85, tpotMult: 0.88, qpsMult: 0.96,
				pBatch: maxInt(8, baseConc/2), dBatch: maxInt(12, baseConc*3/4),
				pConc: maxInt(12, baseConc*3/4), dConc: maxInt(16, baseConc),
				pInst: pInst, dInst: dInst,
			},
			{
				pPar: pOpts[min(2, len(pOpts)-1)], dPar: dOpts[min(2, len(dOpts)-1)],
				ttftMult: 1.12, tpotMult: 1.09, qpsMult: 1.24,
				pBatch: maxInt(16, baseConc), dBatch: maxInt(32, baseConc*3/2),
				pConc: maxInt(24, baseConc*3/2), dConc: maxInt(48, baseConc*2),
				pInst: pInst, dInst: dInst,
			},
		}

		records := make([]msmodelingResultRecord, 0, len(candidates))
		for i, cand := range candidates {
			balQPS := mockRound2(baseQPS * cand.qpsMult)
			pQPS := mockRound2(balQPS * 1.12)
			dQPS := mockRound2(balQPS * 1.28)
			records = append(records, msmodelingResultRecord{
				Seq:  i + 1,
				Rank: i + 1,
				Config: map[string]any{
					"parallel_p":             cand.pPar,
					"parallel_d":             cand.dPar,
					"p_devices_per_instance": pDev,
					"d_devices_per_instance": dDev,
					"p_batch_size":           cand.pBatch,
					"d_batch_size":           cand.dBatch,
					"p_concurrency":          cand.pConc,
					"d_concurrency":          cand.dConc,
					"p_instances":            cand.pInst,
					"d_instances":            cand.dInst,
				},
				Summary: map[string]any{
					"balanced_qps": balQPS,
					"pd_ratio":     pRatio,
					"p_qps":        pQPS,
					"d_qps":        dQPS,
					"ttft_ms":      mockRound2(estTTFT * cand.ttftMult),
					"tpot_ms":      mockRound2(estTPOT * cand.tpotMult),
				},
				CaseLog: fmt.Sprintf("[mock] pd_ratio seq=%d p=%s d=%s balanced_qps=%.2f", i+1, cand.pPar, cand.dPar, balQPS),
			})
		}
		return records
	}

	// aggregation | disagg_prefill | disagg_decode
	parOpts := mockParallelOptions(totalDev)
	baseConc := maxInt(optSpec.MaxConcurrency, maxInt(baseline.Concurrency, 32))
	weightGB := mockRound2(math.Min(cardHBM*0.58, cardHBM*0.42*float64(8)/float64(maxInt(totalDev, 1))))
	if weightGB < 18 {
		weightGB = 18
	}
	actGB := mockRound2(math.Max(4.0, cardHBM*0.07))
	kvGB := mockRound2(math.Max(12.0, cardHBM*0.82-weightGB-actGB))
	availGB := mockRound2(math.Max(8.0, cardHBM-weightGB-kvGB-actGB))

	variants := []struct {
		par      string
		ttftMult float64
		tpotMult float64
		tpsMult  float64
		concMult float64
	}{
		{par: parOpts[0], ttftMult: 0.92, tpotMult: 0.91, tpsMult: 1.12, concMult: 1.0},
		{par: parOpts[min(1, len(parOpts)-1)], ttftMult: 0.84, tpotMult: 0.86, tpsMult: 0.98, concMult: 0.75},
		{par: parOpts[min(2, len(parOpts)-1)], ttftMult: 1.14, tpotMult: 1.11, tpsMult: 1.26, concMult: 1.5},
	}

	records := make([]msmodelingResultRecord, 0, len(variants))
	for i, v := range variants {
		tps := mockRound2(baseEstTPS * v.tpsMult)
		qps := mockRound2(tps / float64(maxInt(outLen, 1)))
		conc := maxInt(8, int(math.Round(float64(baseConc)*v.concMult)))
		batch := maxInt(4, conc/2)
		records = append(records, msmodelingResultRecord{
			Seq:  i + 1,
			Rank: i + 1,
			Config: map[string]any{
				"parallel":    v.par,
				"concurrency": conc,
				"num_devices": totalDev,
				"batch_size":  batch,
			},
			Summary: map[string]any{
				"mode":                               optSpec.Mode,
				"throughput_token_s":                 tps,
				"qps":                                qps,
				"per_card_output_throughput_token_s": mockRound2(tps / float64(totalDev)),
				"ttft_ms":                            mockRound2(estTTFT * v.ttftMult),
				"tpot_ms":                            mockRound2(estTPOT * v.tpotMult),
				"device_memory_available_gb":         availGB,
				"model_weight_size_gb":               weightGB,
				"kv_cache_size_gb":                   kvGB,
				"model_activation_size_gb":           actGB,
			},
			CaseLog: fmt.Sprintf("[mock] %s seq=%d parallel=%s tps=%.2f", optSpec.Mode, i+1, v.par, tps),
		})
	}
	return records
}

type msmodelingJobSubmitResponse struct {
	JobID  string `json:"job_id"`
	Status string `json:"status"`
}

type msmodelingJobStatusResponse struct {
	JobID          string   `json:"job_id"`
	ModuleID       string   `json:"module_id"`
	Status         string   `json:"status"`
	Progress       float64  `json:"progress"`
	ProgressText   string   `json:"progress_text"`
	Error          string   `json:"error"`
	ErrorDetail    string   `json:"error_detail"`
	ErrorFields    any      `json:"error_fields"`
	ResultReady    bool     `json:"result_ready"`
	PollIntervalMS int      `json:"poll_interval_ms"`
	Command        string   `json:"command"`
	Commands       []string `json:"commands"`
}

type msmodelingJobResultResponse struct {
	JobID    string                   `json:"job_id"`
	ModuleID string                   `json:"module_id"`
	Records  []msmodelingResultRecord `json:"records"`
	Result   map[string]any           `json:"result"`
}

type msmodelingResultRecord struct {
	Seq     int            `json:"seq"`
	Rank    int            `json:"rank"`
	Config  map[string]any `json:"config"`
	Summary map[string]any `json:"summary"`
	Tables  map[string]any `json:"tables"`
	CaseLog string         `json:"case_log"`
}

// RunThroughputOptimizerHTTP runs throughput-optimizer via msModeling's FastAPI backend.
func RunThroughputOptimizerHTTP(ctx context.Context, baseURL string, req model.RecommendRequest, baseline model.ScenarioBaseline, spec *model.ModelSpec, card *model.AICardProfile, onProgress SimProgressFunc) (*model.SimulationOptimizeResult, error) {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	if baseURL == "" {
		return nil, fmt.Errorf("msModeling HTTP baseURL is empty")
	}
	optSpec, err := BuildThroughputOptimizerSpec(req, baseline, spec, card)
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

	client := &http.Client{Timeout: 30 * time.Second}
	start := time.Now()
	if onProgress != nil {
		onProgress(0.05, "正在向 msModeling HTTP 服务提交仿真任务...", "")
	}

	params := BuildThroughputOptimizerWebParams(optSpec)
	schemaVersion := fetchMSModelingFormSchemaVersion(ctx, client, baseURL, "throughput_optimizer")
	touched := make([]string, 0, len(params))
	for k := range params {
		touched = append(touched, k)
	}
	sort.Strings(touched)

	submitBody, err := json.Marshal(map[string]any{
		"module_id":           "throughput_optimizer",
		"form_schema_version": schemaVersion,
		"params":              params,
		"explicitly_touched":  touched,
	})
	if err != nil {
		return nil, err
	}

	submitReq, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/jobs", bytes.NewReader(submitBody))
	if err != nil {
		return nil, err
	}
	submitReq.Header.Set("Content-Type", "application/json")
	submitResp, err := client.Do(submitReq)
	if err != nil {
		return nil, fmt.Errorf("提交 msModeling 仿真任务失败 (%s): %w", baseURL, err)
	}
	rawSubmit, _ := io.ReadAll(io.LimitReader(submitResp.Body, 1<<20))
	_ = submitResp.Body.Close()
	if submitResp.StatusCode != http.StatusOK && submitResp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("msModeling /api/jobs 返回 HTTP %d: %s", submitResp.StatusCode, strings.TrimSpace(string(rawSubmit)))
	}

	var submitted msmodelingJobSubmitResponse
	if err := json.Unmarshal(rawSubmit, &submitted); err != nil || strings.TrimSpace(submitted.JobID) == "" {
		return nil, fmt.Errorf("无法解析 msModeling 任务响应: %s", strings.TrimSpace(string(rawSubmit)))
	}
	remoteJobID := submitted.JobID
	if onProgress != nil {
		onProgress(0.10, fmt.Sprintf("仿真任务已受理 (%s)，等待执行...", remoteJobID), remoteJobID)
	}

	// Poll status until terminal state
	var jobStatus msmodelingJobStatusResponse
	pollInterval := 1000 * time.Millisecond
	for {
		st, err := fetchMSModelingJobStatus(ctx, client, baseURL, remoteJobID)
		if err != nil {
			if ctx.Err() != nil {
				cancelRemoteMSModelingJob(baseURL, remoteJobID)
				return nil, ctx.Err()
			}
			return nil, fmt.Errorf("查询 msModeling 任务状态失败: %w", err)
		}
		jobStatus = st
		if st.PollIntervalMS > 0 {
			pi := time.Duration(st.PollIntervalMS) * time.Millisecond
			if pi < 500*time.Millisecond {
				pi = 500 * time.Millisecond
			} else if pi > 3000*time.Millisecond {
				pi = 3000 * time.Millisecond
			}
			pollInterval = pi
		}
		if onProgress != nil {
			prog := st.Progress
			if prog > 1 {
				prog = prog / 100.0
			}
			if prog < 0.1 && st.Status == "running" {
				prog = 0.15
			}
			text := st.ProgressText
			if text == "" {
				text = fmt.Sprintf("msModeling 正在执行 (%s)...", st.Status)
			}
			onProgress(prog, text, remoteJobID)
		}

		switch strings.ToLower(st.Status) {
		case "succeeded":
			goto DONE
		case "failed":
			errText := firstNonEmpty(st.ErrorDetail, st.Error, "msModeling 任务执行失败")
			if st.ErrorFields != nil {
				if b, mErr := json.Marshal(st.ErrorFields); mErr == nil && string(b) != "null" && string(b) != "{}" {
					errText = errText + " | fields=" + string(b)
				}
			}
			return &model.SimulationOptimizeResult{
				Status:      "FAILED",
				BackendMode: "http",
				RemoteJobID: remoteJobID,
				Engine:      msmodelingEngineName,
				Mode:        optSpec.Mode,
				MetricKind:  msmodelingMetricKind,
				ModelID:     optSpec.ModelID,
				Device:      optSpec.Device,
				ElapsedSec:  time.Since(start).Seconds(),
				Error:       errText,
			}, fmt.Errorf("throughput-optimizer 仿真失败: %s", errText)
		case "cancelled":
			return nil, fmt.Errorf("msModeling 仿真任务已取消 (%s)", remoteJobID)
		}

		timer := time.NewTimer(pollInterval)
		select {
		case <-ctx.Done():
			timer.Stop()
			cancelRemoteMSModelingJob(baseURL, remoteJobID)
			return nil, ctx.Err()
		case <-timer.C:
		}
	}

DONE:
	if onProgress != nil {
		onProgress(0.92, "仿真完成，正在拉取并解析寻优结果...", remoteJobID)
	}
	resData, err := fetchMSModelingJobResult(ctx, client, baseURL, remoteJobID)
	if err != nil {
		return nil, fmt.Errorf("拉取 msModeling 仿真结果失败: %w", err)
	}

	parsed := ParseThroughputOptimizerRecords(resData.Records, optSpec.Mode, optSpec, req, baseline)
	if parsed.Status != "OK" {
		// Strict SLA filters may drop all records; fall back to worker log text parsing.
		logText, logErr := fetchMSModelingJobLog(ctx, client, baseURL, remoteJobID)
		if logErr == nil && strings.TrimSpace(logText) != "" {
			fallback := ParseThroughputOptimizerOutput(logText, optSpec.Mode)
			applySLASelection(fallback, logText, req, baseline)
			if fallback.Status == "OK" {
				parsed = fallback
				optSpec.Notes = append(optSpec.Notes, "无完全满足 SLA 阈值的记录，已从仿真日志中回退选取综合最优候选")
			}
		}
	}

	parsed.BackendMode = "http"
	parsed.RemoteJobID = remoteJobID
	parsed.InputParams = params
	parsed.Engine = msmodelingEngineName
	parsed.MetricKind = msmodelingMetricKind
	parsed.ModelID = optSpec.ModelID
	parsed.Device = optSpec.Device
	parsed.ElapsedSec = time.Since(start).Seconds()
	if jobStatus.Command != "" {
		parsed.Command = []string{jobStatus.Command}
	}
	finalizeSimResult(parsed, optSpec, req, baseline)

	if parsed.Status != "OK" {
		if parsed.Error == "" {
			parsed.Error = "throughput-optimizer returned no feasible configuration"
		}
		return parsed, fmt.Errorf("%s", parsed.Error)
	}
	if onProgress != nil {
		onProgress(1.0, "仿真寻优已完成并生成推荐配置", remoteJobID)
	}
	return parsed, nil
}

func fetchMSModelingFormSchemaVersion(ctx context.Context, client *http.Client, baseURL, moduleID string) string {
	const fallback = "1.0.0"
	probeCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(probeCtx, http.MethodGet, baseURL+"/api/modules/"+moduleID+"/form-schema", nil)
	if err != nil {
		return fallback
	}
	resp, err := client.Do(req)
	if err != nil {
		return fallback
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fallback
	}
	var payload map[string]any
	if err := json.NewDecoder(io.LimitReader(resp.Body, 2<<20)).Decode(&payload); err != nil {
		return fallback
	}
	for _, key := range []string{"version", "form_schema_version", "schema_version"} {
		if s, ok := payload[key].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return fallback
}

func fetchMSModelingJobStatus(ctx context.Context, client *http.Client, baseURL, jobID string) (msmodelingJobStatusResponse, error) {
	var out msmodelingJobStatusResponse
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/jobs/"+jobID, nil)
	if err != nil {
		return out, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return out, err
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return out, err
	}
	return out, nil
}

func fetchMSModelingJobResult(ctx context.Context, client *http.Client, baseURL, jobID string) (msmodelingJobResultResponse, error) {
	var out msmodelingJobResultResponse
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/jobs/"+jobID+"/result", nil)
	if err != nil {
		return out, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return out, err
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 16<<20))
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return out, fmt.Errorf("HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	if err := json.Unmarshal(body, &out); err != nil {
		return out, err
	}
	return out, nil
}

func fetchMSModelingJobLog(ctx context.Context, client *http.Client, baseURL, jobID string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/jobs/"+jobID+"/log", nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return string(body), nil
}

func cancelRemoteMSModelingJob(baseURL, jobID string) {
	if baseURL == "" || jobID == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/api/jobs/"+jobID+"/cancel", nil)
	if err != nil {
		return
	}
	client := &http.Client{Timeout: 3 * time.Second}
	resp, err := client.Do(req)
	if err == nil {
		_ = resp.Body.Close()
	}
}

func runThroughputOptimizerCLI(ctx context.Context, bin string, req model.RecommendRequest, baseline model.ScenarioBaseline, spec *model.ModelSpec, card *model.AICardProfile, onProgress SimProgressFunc) (*model.SimulationOptimizeResult, error) {
	optSpec, err := BuildThroughputOptimizerSpec(req, baseline, spec, card)
	if err != nil {
		return nil, err
	}
	_, _, _, args, _, err := BuildThroughputOptimizerArgs(req, baseline, spec, card)
	if err != nil {
		return nil, err
	}
	if _, hasDeadline := ctx.Deadline(); !hasDeadline {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, msmodelingTimeout())
		defer cancel()
	}
	if onProgress != nil {
		onProgress(0.10, "正在通过本地 msmodeling CLI 执行寻优...", "")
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
	parsed := ParseThroughputOptimizerOutput(raw, optSpec.Mode)
	applySLASelection(parsed, raw, req, baseline)
	parsed.BackendMode = "cli"
	parsed.Engine = msmodelingEngineName
	parsed.MetricKind = msmodelingMetricKind
	parsed.ModelID = optSpec.ModelID
	parsed.Device = optSpec.Device
	parsed.Mode = optSpec.Mode
	parsed.InputParams = BuildThroughputOptimizerWebParams(optSpec)
	parsed.Command = append([]string{bin}, args...)
	parsed.ElapsedSec = elapsed
	if parsed.ElapsedSec <= 0 {
		if m := reElapsed.FindStringSubmatch(stripANSI(raw)); len(m) == 2 {
			parsed.ElapsedSec, _ = strconv.ParseFloat(m[1], 64)
		}
	}
	finalizeSimResult(parsed, optSpec, req, baseline)

	if runErr != nil && parsed.Status != "OK" {
		parsed.Status = "FAILED"
		parsed.Error = strings.TrimSpace(runErr.Error() + " " + lastNonEmptyLines(stripANSI(raw), 8))
		return parsed, fmt.Errorf("throughput-optimizer failed: %s", parsed.Error)
	}
	if parsed.Status != "OK" {
		excerpt := lastNonEmptyLines(stripANSI(raw), 12)
		if parsed.Error == "" {
			parsed.Error = "throughput-optimizer returned no feasible configuration"
		}
		if excerpt != "" {
			parsed.Error = parsed.Error + ": " + excerpt
		}
		return parsed, fmt.Errorf("%s", parsed.Error)
	}
	if onProgress != nil {
		onProgress(1.0, "本地 CLI 仿真寻优已完成", "")
	}
	return parsed, nil
}

// ParseThroughputOptimizerRecords parses structured records returned by msModeling GET /api/jobs/{id}/result.
func ParseThroughputOptimizerRecords(records []msmodelingResultRecord, mode string, optSpec *ThroughputOptimizerSpec, req model.RecommendRequest, baseline model.ScenarioBaseline) *model.SimulationOptimizeResult {
	out := &model.SimulationOptimizeResult{
		Status:     "NO_FEASIBLE",
		Mode:       mode,
		MetricKind: msmodelingMetricKind,
		Engine:     msmodelingEngineName,
		Error:      "No configurations satisfy the current TTFT/TPOT filters",
	}
	if len(records) == 0 {
		return out
	}

	ttftLimit := req.TargetTTFTMS
	tpotLimit := req.TargetTPOTMS
	if optSpec != nil {
		if ttftLimit <= 0 {
			ttftLimit = optSpec.TTFTLimit
		}
		if tpotLimit <= 0 {
			tpotLimit = optSpec.TPOTLimit
		}
	} else {
		if ttftLimit <= 0 {
			ttftLimit = baseline.TargetTTFTMS
		}
		if tpotLimit <= 0 {
			tpotLimit = baseline.TargetTPOTMS
		}
	}

	if mode == "pd_ratio" {
		var bestRec *msmodelingResultRecord
		bestScore := -1.0
		foundSLA := false
		for i := range records {
			r := &records[i]
			s := r.Summary
			if s == nil {
				continue
			}
			balQPS := anyFloat(s["balanced_qps"])
			ttft := anyFloat(s["ttft_ms"])
			tpot := anyFloat(s["tpot_ms"])
			pass := (ttftLimit <= 0 || ttft <= ttftLimit) && (tpotLimit <= 0 || tpot <= tpotLimit)
			if pass {
				if !foundSLA || balQPS > bestScore {
					bestRec = r
					bestScore = balQPS
					foundSLA = true
				}
			} else if !foundSLA && balQPS > bestScore {
				bestRec = r
				bestScore = balQPS
			}
		}
		if bestRec == nil {
			return out
		}
		s := bestRec.Summary
		c := bestRec.Config
		out.Status = "OK"
		out.Error = ""
		out.Mode = "pd_ratio"
		out.BalancedQPS = anyFloat(s["balanced_qps"])
		out.PDRatio = anyFloat(s["pd_ratio"])
		out.PrefillQPS = anyFloat(s["p_qps"])
		out.DecodeQPS = anyFloat(s["d_qps"])
		out.TTFTMS = anyFloat(s["ttft_ms"])
		out.TPOTMS = anyFloat(s["tpot_ms"])
		out.PrefillParallel = strings.Join(strings.Fields(anyString(c["parallel_p"])), " ")
		out.DecodeParallel = strings.Join(strings.Fields(anyString(c["parallel_d"])), " ")
		out.PrefillTP, out.PrefillPP, out.PrefillDP = parseParallel(out.PrefillParallel)
		out.DecodeTP, out.DecodePP, out.DecodeDP = parseParallel(out.DecodeParallel)
		out.PrefillDevices = anyInt(c["p_devices_per_instance"])
		out.DecodeDevices = anyInt(c["d_devices_per_instance"])
		if out.PrefillDevices <= 0 && optSpec != nil {
			out.PrefillDevices = optSpec.PrefillDevices
		}
		if out.DecodeDevices <= 0 && optSpec != nil {
			out.DecodeDevices = optSpec.DecodeDevices
		}
		out.PrefillBatchSize = anyInt(c["p_batch_size"])
		out.DecodeBatchSize = anyInt(c["d_batch_size"])
		out.PrefillConcurrency = anyInt(c["p_concurrency"])
		out.DecodeConcurrency = anyInt(c["d_concurrency"])
		out.PInstances = anyInt(c["p_instances"])
		out.DInstances = anyInt(c["d_instances"])
		if out.PInstances <= 0 || out.DInstances <= 0 {
			totalDev := 0
			if optSpec != nil {
				totalDev = optSpec.NumDevices
			}
			pInst, dInst := derivePDInstanceCounts(out.PDRatio, out.PrefillDevices, out.DecodeDevices, totalDev)
			if out.PInstances <= 0 {
				out.PInstances = pInst
			}
			if out.DInstances <= 0 {
				out.DInstances = dInst
			}
		}
		out.Concurrency = maxInt(out.PrefillConcurrency, out.DecodeConcurrency)
		out.QPS = out.BalancedQPS
		out.Parallel = fmt.Sprintf("P %s + D %s", out.PrefillParallel, out.DecodeParallel)
		out.TP = out.DecodeTP
		out.PP = out.DecodePP
		out.DP = out.DecodeDP
		out.NumDevices = out.PInstances*maxInt(out.PrefillDevices, 1) + out.DInstances*maxInt(out.DecodeDevices, 1)
		return out
	}

	// aggregation | disagg_prefill | disagg_decode
	var bestRec *msmodelingResultRecord
	bestMetric := -1.0
	foundSLA := false
	for i := range records {
		r := &records[i]
		s := r.Summary
		if s == nil {
			continue
		}
		rowMode := anyString(s["mode"])
		if mode == "disagg_prefill" && rowMode != "" && rowMode != "disagg_prefill" {
			continue
		}
		if mode == "disagg_decode" && rowMode != "" && rowMode != "disagg_decode" {
			continue
		}
		tps := anyFloat(s["throughput_token_s"])
		qps := anyFloat(s["qps"])
		ttft := anyFloat(s["ttft_ms"])
		tpot := anyFloat(s["tpot_ms"])
		metric := tps
		if metric <= 0 {
			metric = qps
		}
		pass := true
		if mode != "disagg_decode" && ttftLimit > 0 && ttft > 0 && ttft > ttftLimit {
			pass = false
		}
		if mode != "disagg_prefill" && tpotLimit > 0 && tpot > 0 && tpot > tpotLimit {
			pass = false
		}
		if pass {
			if !foundSLA || metric > bestMetric {
				bestRec = r
				bestMetric = metric
				foundSLA = true
			}
		} else if !foundSLA && metric > bestMetric {
			bestRec = r
			bestMetric = metric
		}
	}
	if bestRec == nil {
		return out
	}
	s := bestRec.Summary
	c := bestRec.Config
	out.Status = "OK"
	out.Error = ""
	out.Mode = mode
	out.ThroughputTPS = anyFloat(s["throughput_token_s"])
	out.QPS = anyFloat(s["qps"])
	out.PerCardOutputTPS = anyFloat(s["per_card_output_throughput_token_s"])
	out.TTFTMS = anyFloat(s["ttft_ms"])
	out.TPOTMS = anyFloat(s["tpot_ms"])
	out.MemoryAvailableGB = anyFloat(s["device_memory_available_gb"])
	out.WeightMemoryGB = anyFloat(s["model_weight_size_gb"])
	out.KVCacheMemoryGB = anyFloat(s["kv_cache_size_gb"])
	out.ActivationMemoryGB = anyFloat(s["model_activation_size_gb"])
	out.Parallel = strings.Join(strings.Fields(anyString(c["parallel"])), " ")
	out.TP, out.PP, out.DP = parseParallel(out.Parallel)
	out.Concurrency = anyInt(c["concurrency"])
	out.NumDevices = anyInt(c["num_devices"])
	out.BatchSize = anyInt(c["batch_size"])
	if mode == "disagg_prefill" {
		out.PrefillParallel = out.Parallel
		out.PrefillTP, out.PrefillPP, out.PrefillDP = out.TP, out.PP, out.DP
		out.PrefillConcurrency = out.Concurrency
		out.PrefillBatchSize = out.BatchSize
		out.PrefillDevices = out.NumDevices
		out.PrefillQPS = out.QPS
		out.PInstances = 1
	} else if mode == "disagg_decode" {
		out.DecodeParallel = out.Parallel
		out.DecodeTP, out.DecodePP, out.DecodeDP = out.TP, out.PP, out.DP
		out.DecodeConcurrency = out.Concurrency
		out.DecodeBatchSize = out.BatchSize
		out.DecodeDevices = out.NumDevices
		out.DecodeQPS = out.QPS
		out.DInstances = 1
	}
	return out
}

func derivePDInstanceCounts(pdRatio float64, pDev, dDev, totalDev int) (int, int) {
	if pDev <= 0 {
		pDev = 1
	}
	if dDev <= 0 {
		dDev = 1
	}
	if totalDev <= 0 || totalDev <= pDev+dDev {
		return 1, 1
	}
	if pdRatio <= 0 {
		return 1, 1
	}
	bestP, bestD := 1, 1
	bestErr := math.MaxFloat64
	for p := 1; p*pDev < totalDev; p++ {
		rem := totalDev - p*pDev
		d := rem / dDev
		if d < 1 {
			continue
		}
		ratio := float64(p) / float64(d)
		err := math.Abs(ratio - pdRatio)
		if err < bestErr {
			bestErr = err
			bestP, bestD = p, d
		}
	}
	return bestP, bestD
}

func finalizeSimResult(parsed *model.SimulationOptimizeResult, optSpec *ThroughputOptimizerSpec, req model.RecommendRequest, baseline model.ScenarioBaseline) {
	if parsed == nil || optSpec == nil {
		return
	}
	notes := optSpec.Notes
	for _, n := range notes {
		if parsed.ModelMappingNote == "" && (strings.Contains(n, "模型") || strings.Contains(n, "Flash") || strings.Contains(n, "GLM") || strings.Contains(n, "支持矩阵")) {
			parsed.ModelMappingNote = n
		} else if parsed.DeviceMappingNote == "" && (strings.Contains(n, "画像") || strings.Contains(n, "芯片") || strings.Contains(n, "硬件") || strings.Contains(n, "设备")) {
			parsed.DeviceMappingNote = n
		}
	}
	if parsed.Mode == "pd_ratio" && parsed.BalancedQPS > 0 {
		outLen := optSpec.OutputLen
		if outLen <= 0 {
			outLen = baseline.OutputLenAvg
		}
		if outLen > 0 && parsed.ThroughputTPS <= parsed.BalancedQPS {
			parsed.ThroughputTPS = parsed.BalancedQPS * float64(outLen)
		}
	}
	if optSpec.EnableDecodeKVO || optSpec.EnablePrefillKVO {
		parsed.KVOffloadEnabled = true
	}
	if optSpec.TargetQPS > 0 {
		parsed.TargetQPS = optSpec.TargetQPS
		qps := parsed.BalancedQPS
		if qps <= 0 {
			qps = parsed.QPS
		}
		if qps <= 0 && parsed.ThroughputTPS > 0 && optSpec.OutputLen > 0 {
			qps = parsed.ThroughputTPS / float64(optSpec.OutputLen)
		}
		unitDev := parsed.NumDevices
		if unitDev <= 0 {
			unitDev = optSpec.NumDevices
		}
		if qps > 0 && unitDev > 0 {
			reps := int(math.Ceil(optSpec.TargetQPS / qps))
			if reps < 1 {
				reps = 1
			}
			parsed.RecommendedTotalDevices = reps * unitDev
		}
	}
	if parsed.Status == "OK" {
		parsed.SummaryNote = buildSimSummaryNote(parsed, notes)
		parsed.ConfigDiffs = buildSimDiffs(req, baseline, parsed, notes)
	}
}

func anyFloat(v any) float64 {
	switch x := v.(type) {
	case float64:
		return x
	case float32:
		return float64(x)
	case int:
		return float64(x)
	case int64:
		return float64(x)
	case json.Number:
		f, _ := x.Float64()
		return f
	case string:
		f, _ := strconv.ParseFloat(strings.TrimSpace(x), 64)
		return f
	default:
		return 0
	}
}

func anyInt(v any) int {
	switch x := v.(type) {
	case int:
		return x
	case int64:
		return int(x)
	case float64:
		return int(math.Round(x))
	case json.Number:
		i, _ := x.Int64()
		return int(i)
	case string:
		f, err := strconv.ParseFloat(strings.TrimSpace(x), 64)
		if err != nil {
			return 0
		}
		return int(math.Round(f))
	default:
		return 0
	}
}

func anyString(v any) string {
	if v == nil {
		return ""
	}
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", v)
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

var (
	reParallelTP = regexp.MustCompile(`(?i)\btp\s*=?\s*(\d+)`)
	reParallelPP = regexp.MustCompile(`(?i)\bpp\s*=?\s*(\d+)`)
	reParallelDP = regexp.MustCompile(`(?i)\bdp\s*=?\s*(\d+)`)
)

func parseParallel(label string) (tp, pp, dp int) {
	if m := reParallel.FindStringSubmatch(label); len(m) == 4 {
		tp, _ = strconv.Atoi(m[1])
		pp, _ = strconv.Atoi(m[2])
		dp, _ = strconv.Atoi(m[3])
		return tp, pp, dp
	}
	if m := reParallelTP.FindStringSubmatch(label); len(m) == 2 {
		tp, _ = strconv.Atoi(m[1])
	}
	if m := reParallelPP.FindStringSubmatch(label); len(m) == 2 {
		pp, _ = strconv.Atoi(m[1])
	}
	if m := reParallelDP.FindStringSubmatch(label); len(m) == 2 {
		dp, _ = strconv.Atoi(m[1])
	}
	return tp, pp, dp
}

// ParseThroughputOptimizerOutput extracts the best configuration from CLI stdout or worker log text.
func ParseThroughputOptimizerOutput(raw, mode string) *model.SimulationOptimizeResult {
	text := stripANSI(raw)
	out := &model.SimulationOptimizeResult{Status: "FAILED", Mode: mode, MetricKind: msmodelingMetricKind, Engine: msmodelingEngineName}
	if mode == "pd_ratio" || strings.Contains(text, "PD Ratio:") {
		out.Mode = "pd_ratio"
		if m := rePDRatio.FindStringSubmatch(text); len(m) == 2 {
			out.PDRatio, _ = strconv.ParseFloat(m[1], 64)
		}
		if m := rePrefillQPS.FindStringSubmatch(text); len(m) == 6 {
			out.PrefillQPS, _ = strconv.ParseFloat(m[1], 64)
			out.TTFTMS, _ = strconv.ParseFloat(m[2], 64)
			out.PrefillParallel = strings.Join(strings.Fields(m[3]), " ")
			out.PrefillTP, out.PrefillPP, out.PrefillDP = parseParallel(m[3])
			out.PrefillBatchSize, _ = strconv.Atoi(m[4])
			out.PrefillConcurrency, _ = strconv.Atoi(m[5])
		}
		if m := reDecodeQPS.FindStringSubmatch(text); len(m) == 6 {
			out.DecodeQPS, _ = strconv.ParseFloat(m[1], 64)
			out.TPOTMS, _ = strconv.ParseFloat(m[2], 64)
			out.DecodeParallel = strings.Join(strings.Fields(m[3]), " ")
			out.DecodeTP, out.DecodePP, out.DecodeDP = parseParallel(m[3])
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
			out.QPS = out.BalancedQPS
		}
		if out.TTFTMS > 0 && out.TPOTMS > 0 && out.PDRatio > 0 {
			out.Status = "OK"
			out.Parallel = fmt.Sprintf("P %s + D %s", out.PrefillParallel, out.DecodeParallel)
			out.TP = out.DecodeTP
			out.PP = out.DecodePP
			out.DP = out.DecodeDP
		}
		return out
	}

	if mode != "disagg_prefill" && mode != "disagg_decode" {
		out.Mode = "aggregation"
	}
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
	if out.Status != "OK" {
		if rows := parseSearchRows(text); len(rows) > 0 {
			fillAggResult(out, pickBestSearchRow(rows, 0, 0))
		}
	}
	if out.Status != "OK" && reNoConfig.MatchString(text) {
		out.Status = "NO_FEASIBLE"
		out.Error = "No configurations satisfy the current TTFT/TPOT filters"
	}
	return out
}

type searchRow struct {
	ttft, tpot, tps             float64
	concurrency, batch, devices int
	parallel                    string
	tp, pp, dp                  int
}

func parseSearchRows(text string) []searchRow {
	var rows []searchRow
	for _, m := range reDumpAggRow.FindAllStringSubmatch(text, -1) {
		row := searchRow{}
		row.devices, _ = strconv.Atoi(m[1])
		row.concurrency, _ = strconv.Atoi(m[2])
		row.ttft, _ = strconv.ParseFloat(m[3], 64)
		row.tpot, _ = strconv.ParseFloat(m[4], 64)
		row.tps, _ = strconv.ParseFloat(m[5], 64)
		row.parallel = strings.Join(strings.Fields(m[6]), " ")
		row.tp, row.pp, row.dp = parseParallel(m[6])
		row.batch, _ = strconv.Atoi(m[7])
		rows = append(rows, row)
	}
	if len(rows) > 0 {
		return rows
	}
	for _, m := range reInfoMetrics.FindAllStringSubmatch(text, -1) {
		row := searchRow{}
		row.ttft, _ = strconv.ParseFloat(m[1], 64)
		row.tpot, _ = strconv.ParseFloat(m[2], 64)
		row.tps, _ = strconv.ParseFloat(m[3], 64)
		row.concurrency, _ = strconv.Atoi(m[4])
		row.parallel = strings.Join(strings.Fields(m[5]), " ")
		row.tp, row.pp, row.dp = parseParallel(m[5])
		rows = append(rows, row)
	}
	return rows
}

func pickBestSearchRow(rows []searchRow, ttftLimit, tpotLimit float64) searchRow {
	best := searchRow{}
	foundSLA := false
	for _, row := range rows {
		pass := (ttftLimit <= 0 || row.ttft <= ttftLimit) && (tpotLimit <= 0 || row.tpot <= tpotLimit)
		if pass {
			if !foundSLA || row.tps > best.tps {
				best = row
				foundSLA = true
			}
			continue
		}
		if !foundSLA && row.tps > best.tps {
			best = row
		}
	}
	return best
}

func fillAggResult(out *model.SimulationOptimizeResult, row searchRow) {
	if row.tps <= 0 {
		return
	}
	out.Status = "OK"
	if out.Mode == "" {
		out.Mode = "aggregation"
	}
	out.Error = ""
	out.TTFTMS = row.ttft
	out.TPOTMS = row.tpot
	out.ThroughputTPS = row.tps
	out.Concurrency = row.concurrency
	out.BatchSize = row.batch
	out.NumDevices = row.devices
	out.Parallel = row.parallel
	out.TP, out.PP, out.DP = row.tp, row.pp, row.dp
}

func applySLASelection(parsed *model.SimulationOptimizeResult, raw string, req model.RecommendRequest, baseline model.ScenarioBaseline) {
	if parsed == nil || parsed.Mode == "pd_ratio" {
		return
	}
	rows := parseSearchRows(stripANSI(raw))
	if len(rows) == 0 {
		return
	}
	ttft := req.TargetTTFTMS
	if ttft <= 0 {
		ttft = baseline.TargetTTFTMS
	}
	tpot := req.TargetTPOTMS
	if tpot <= 0 {
		tpot = baseline.TargetTPOTMS
	}
	fillAggResult(parsed, pickBestSearchRow(rows, ttft, tpot))
}

func buildSimSummaryNote(sim *model.SimulationOptimizeResult, notes []string) string {
	var b strings.Builder
	modeLabel := sim.Mode
	switch sim.Mode {
	case "pd_ratio":
		modeLabel = "PD分离配比"
	case "disagg_prefill":
		modeLabel = "Prefill单阶段"
	case "disagg_decode":
		modeLabel = "Decode单阶段"
	case "aggregation":
		modeLabel = "PD混部"
	}
	via := "CLI"
	if sim.BackendMode == "http" {
		via = "HTTP 服务"
	}
	fmt.Fprintf(&b, "已通过 msModeling %s 调用 throughput-optimizer（%s）。仿真 TTFT/TPOT 为解析平均值，不是现场压测 P50/P90。", via, modeLabel)
	switch sim.Mode {
	case "pd_ratio":
		fmt.Fprintf(&b, " 最优 PD 配比 %.2f，P=%d 实例 / D=%d 实例，均衡 QPS %.2f req/s，TTFT %.2f ms，TPOT %.2f ms。",
			sim.PDRatio, sim.PInstances, sim.DInstances, sim.BalancedQPS, sim.TTFTMS, sim.TPOTMS)
	case "disagg_prefill":
		fmt.Fprintf(&b, " 最优 Prefill 并行 %s，并发 %d，batch %d，TTFT %.2f ms，QPS %.2f req/s。",
			sim.Parallel, sim.Concurrency, sim.BatchSize, sim.TTFTMS, sim.QPS)
	case "disagg_decode":
		fmt.Fprintf(&b, " 最优 Decode 并行 %s，并发 %d，batch %d，TPOT %.2f ms，吞吐 %.2f token/s。",
			sim.Parallel, sim.Concurrency, sim.BatchSize, sim.TPOTMS, sim.ThroughputTPS)
	default:
		fmt.Fprintf(&b, " 最优并行 %s，并发 %d，batch %d，吞吐 %.2f token/s，TTFT %.2f ms，TPOT %.2f ms。",
			sim.Parallel, sim.Concurrency, sim.BatchSize, sim.ThroughputTPS, sim.TTFTMS, sim.TPOTMS)
	}
	if sim.TargetQPS > 0 && sim.RecommendedTotalDevices > 0 {
		fmt.Fprintf(&b, " 容量规划（目标 %.2f req/s）：建议总卡数 %d 卡。", sim.TargetQPS, sim.RecommendedTotalDevices)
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
	if strings.TrimSpace(req.ChipModel) != "" && strings.TrimSpace(baseline.ChipModel) != "" &&
		!strings.EqualFold(strings.TrimSpace(req.ChipModel), strings.TrimSpace(baseline.ChipModel)) {
		diffs = append(diffs, model.SimConfigDiff{
			Item:        "目标芯片型号",
			BaselineVal: baseline.ChipModel,
			SimVal:      req.ChipModel,
			Reason:      firstNonEmpty(sim.DeviceMappingNote, "目标硬件与基线芯片不同，已切换目标芯片执行仿真寻优"),
		})
	}
	if targetCards != baseline.TotalNPUs || req.InputLen != baseline.InputLenAvg || req.OutputLen != baseline.OutputLenAvg || (req.Concurrency > 0 && req.Concurrency != baseline.Concurrency) {
		diffs = append(diffs, model.SimConfigDiff{
			Item:        "场景负载与规模",
			BaselineVal: fmt.Sprintf("%d卡 · 输入%d/输出%d · 并发%d", baseline.TotalNPUs, baseline.InputLenAvg, baseline.OutputLenAvg, baseline.Concurrency),
			SimVal:      fmt.Sprintf("%d卡 · 输入%d/输出%d · 并发上限%d", targetCards, firstPositive(req.InputLen, baseline.InputLenAvg), firstPositive(req.OutputLen, baseline.OutputLenAvg), firstPositive(req.Concurrency, baseline.Concurrency)),
			Reason:      "以当前推荐场景的目标规模和负载作为寻优约束，而不是沿用基线原始 workload",
		})
	}
	switch sim.Mode {
	case "pd_ratio":
		diffs = append(diffs, model.SimConfigDiff{
			Item:        "PD 配比与并行",
			BaselineVal: baseline.TopologySummary,
			SimVal:      fmt.Sprintf("%dP%dD · P %s · D %s · 均衡QPS %.2f", sim.PInstances, sim.DInstances, sim.PrefillParallel, sim.DecodeParallel, sim.BalancedQPS),
			Reason:      "保持基线 PD 分离形态与单实例卡数，由 throughput-optimizer 搜索 P/D 配比、并行和并发",
		})
	case "disagg_prefill":
		diffs = append(diffs, model.SimConfigDiff{
			Item:        "Prefill 并行与批调度",
			BaselineVal: baseline.TopologySummary,
			SimVal:      fmt.Sprintf("Prefill %s · concurrency=%d · batch=%d", sim.Parallel, sim.Concurrency, sim.BatchSize),
			Reason:      "针对 Prefill 阶段单独执行 TTFT 约束下的吞吐寻优",
		})
	case "disagg_decode":
		diffs = append(diffs, model.SimConfigDiff{
			Item:        "Decode 并行与批调度",
			BaselineVal: baseline.TopologySummary,
			SimVal:      fmt.Sprintf("Decode %s · concurrency=%d · batch=%d", sim.Parallel, sim.Concurrency, sim.BatchSize),
			Reason:      "针对 Decode 阶段单独执行 TPOT 约束下的吞吐寻优",
		})
	default:
		if sim.Parallel != "" {
			diffs = append(diffs, model.SimConfigDiff{
				Item:        "并行与批调度策略",
				BaselineVal: baseline.TopologySummary,
				SimVal:      fmt.Sprintf("PD混合 %s · concurrency=%d · batch=%d", sim.Parallel, sim.Concurrency, sim.BatchSize),
				Reason:      "保持基线 PD 混合形态，由 throughput-optimizer 在 TTFT/TPOT 约束下搜索并行、batch 与并发",
			})
		}
	}
	if sim.KVOffloadEnabled {
		diffs = append(diffs, model.SimConfigDiff{
			Item:        "KV Cache Offload",
			BaselineVal: baseline.DeployMode,
			SimVal:      "已启用 Offload 仿真建模",
			Reason:      "在仿真寻优阶段纳入 KV Cache Offload 参数约束以提升长文本/高并发显存利用率",
		})
	}
	if sim.TargetQPS > 0 && sim.RecommendedTotalDevices > 0 {
		diffs = append(diffs, model.SimConfigDiff{
			Item:        "容量规划建议",
			BaselineVal: fmt.Sprintf("%d 卡", targetCards),
			SimVal:      fmt.Sprintf("目标 %.2f req/s → 建议 %d 卡", sim.TargetQPS, sim.RecommendedTotalDevices),
			Reason:      "依据单实例仿真均衡 QPS 线性外推满足目标 QPS 所需的最小集群卡数",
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
