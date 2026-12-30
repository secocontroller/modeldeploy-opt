package engine

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"modbaselib/internal/model"
)

func extractBundleToDir(t *testing.T, tarGz []byte, dest string) string {
	t.Helper()
	gr, err := gzip.NewReader(bytes.NewReader(tarGz))
	if err != nil {
		t.Fatalf("gzip open: %v", err)
	}
	defer gr.Close()
	tr := tar.NewReader(gr)
	var rootName string
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("tar next: %v", err)
		}
		parts := strings.SplitN(hdr.Name, "/", 2)
		if rootName == "" && len(parts) > 0 {
			rootName = parts[0]
		}
		target := filepath.Join(dest, hdr.Name)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatalf("mkdir %s: %v", target, err)
		}
		data, err := io.ReadAll(tr)
		if err != nil {
			t.Fatalf("read %s: %v", hdr.Name, err)
		}
		mode := os.FileMode(hdr.Mode)
		if mode == 0 {
			mode = 0o644
		}
		if err := os.WriteFile(target, data, mode); err != nil {
			t.Fatalf("write %s: %v", target, err)
		}
	}
	return filepath.Join(dest, rootName)
}

func runBashCmd(t *testing.T, dir string, args ...string) (string, error) {
	t.Helper()
	cmd := exec.Command("bash", args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}

func TestBundleContractAndLifecycle(t *testing.T) {
	cards := []model.AICardProfile{{
		ID:                  1,
		CardName:            "Ascend 950PR · Atlas 950 (32C/128G)",
		ChipModel:           "Ascend 950PR",
		ArchGeneration:      "A5",
		HBMCapacityGB:       128,
		HBMBandwidthGBs:     1600,
		FP8TFLOPS:           f64p(865),
		SupportedPrecisions: []string{"BF16", "FP8"},
		HasOperatorProfile:  true,
	}}
	b := model.ScenarioBaseline{
		ID:                 1,
		Code:               "BL-CONTRACT-950PR-PD",
		Title:              "Contract Test PD Baseline",
		ModelID:            1,
		ModelName:          "DeepSeek-V4.1-Flash",
		ModelVariant:       "DeepSeek-V4.1-Flash-FP8",
		CardID:             func() *int64 { id := int64(1); return &id }(),
		ChipModel:          "Ascend 950PR",
		NodeCount:          2,
		NPUsPerNode:        8,
		TotalNPUs:          16,
		EngineName:         "vLLM",
		EngineVersion:      "v0.35.0",
		DeployMode:         "PD-Disaggregated",
		Quantization:       "FP8",
		TopologySummary:    "1P+1D",
		InputLenAvg:        16384,
		OutputLenAvg:       1024,
		TTFTP90MS:          128,
		TPOTP90MS:          8.6,
		TotalThroughputTPS: 4200,
		ImageURI:           "quay.io/ascend/vllm-ascend:v0.35.0-a5",
		WeightURI:          "https://www.modelscope.cn/models/deepseek-ai/DeepSeek-V4.1-Flash",
		ReuseScope:         "general",
		Maturity:           "Verified-Prod",
		PublishStatus:      "published",
	}
	req := model.RecommendRequest{
		BaselineID:     b.ID,
		CardID:         1,
		ChipModel:      "Ascend 950PR",
		NodeCount:      2,
		TotalNPUs:      16,
		InputLen:       16384,
		OutputLen:      1024,
		TargetTTFTMS:   150,
		TargetTPOTMS:   10,
		PrefillHostIP:  "10.10.1.11",
		DecodeHostIP:   "10.10.1.12",
		WeightDir:      "/data/models/dsv41",
		VisibleDevices: "0-7",
		ShmSize:        "512g",
	}
	cand := model.MatchCandidate{Baseline: b, TotalScore: 100, MatchTier: "T0", MatchGrade: "Exact", SLAFeasibility: "LIKELY_PASS"}
	recipe := GenerateRecipe(req, cand, nil, cards)

	tarGz, err := BuildBundleTarGz(recipe)
	if err != nil {
		t.Fatalf("BuildBundleTarGz: %v", err)
	}
	root := extractBundleToDir(t, tarGz, t.TempDir())

	// 1. Required standardized bundle files
	required := []string{
		"manifest.json",
		"recipe.yaml",
		"README_DEPLOY.md",
		"config/cluster.env",
		"deploy.sh",
		"scripts/00_preflight.sh",
		"scripts/01_pull_artifacts.sh",
		"scripts/02_run_containers.sh",
		"scripts/03_start_services.sh",
		"scripts/04_health_check.sh",
	}
	for _, rel := range required {
		if _, err := os.Stat(filepath.Join(root, rel)); err != nil {
			t.Fatalf("missing required bundle file %s: %v", rel, err)
		}
	}
	// Root directory must only contain the 4 contract files + converged subdirectories
	allowedRootFiles := map[string]bool{
		"manifest.json":    true,
		"recipe.yaml":      true,
		"deploy.sh":        true,
		"README_DEPLOY.md": true,
	}
	rootEntries, err := os.ReadDir(root)
	if err != nil {
		t.Fatalf("read root dir: %v", err)
	}
	for _, ent := range rootEntries {
		if !ent.IsDir() && !allowedRootFiles[ent.Name()] {
			t.Fatalf("unexpected stray file at bundle root: %s", ent.Name())
		}
	}

	// 2. Zero unreplaced {{KEY}} placeholders across all extracted files
	phRe := regexp.MustCompile(`\{\{[A-Z0-9_]+\}\}`)
	err = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() {
			return err
		}
		raw, rErr := os.ReadFile(path)
		if rErr != nil {
			return rErr
		}
		if m := phRe.FindAllString(string(raw), -1); len(m) > 0 {
			rel, _ := filepath.Rel(root, path)
			t.Fatalf("unreplaced placeholder %v in %s", m, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk failed: %v", err)
	}

	// 3. Validate manifest.json SHA256 and byte sizes
	mBytes, err := os.ReadFile(filepath.Join(root, "manifest.json"))
	if err != nil {
		t.Fatalf("read manifest.json: %v", err)
	}
	var mf bundleManifest
	if err := json.Unmarshal(mBytes, &mf); err != nil {
		t.Fatalf("parse manifest.json: %v", err)
	}
	if mf.BundleSchemaVersion != "1.0" || mf.HasUnreplacedPlaceholders || len(mf.Files) < 8 {
		t.Fatalf("unexpected manifest header: %+v", mf)
	}
	for _, f := range mf.Files {
		data, err := os.ReadFile(filepath.Join(root, f.Path))
		if err != nil {
			t.Fatalf("missing manifest file %s: %v", f.Path, err)
		}
		sum := sha256.Sum256(data)
		got := hex.EncodeToString(sum[:])
		if got != f.SHA256 || len(data) != f.SizeBytes {
			t.Fatalf("integrity mismatch for %s: got %s (%d), want %s (%d)", f.Path, got, len(data), f.SHA256, f.SizeBytes)
		}
	}

	// 4. Verify recipe.yaml contains key immutable metadata (baseline lineage lives in manifest.json)
	if mf.SourceBaselineCode != "BL-CONTRACT-950PR-PD" {
		t.Fatalf("manifest.json source_baseline_code mismatch: %q", mf.SourceBaselineCode)
	}
	ryBytes, _ := os.ReadFile(filepath.Join(root, "recipe.yaml"))
	ry := string(ryBytes)
	for _, want := range []string{`api_version: ascendrecipe.io/v2`, "DeepSeek-V4.1-Flash", "pd_disaggregated"} {
		if !strings.Contains(ry, want) {
			t.Fatalf("recipe.yaml missing %q:\n%s", want, ry)
		}
	}
	if strings.Contains(ry, "source_baseline_code:") {
		t.Fatalf("recipe.yaml should omit source_baseline_code:\n%s", ry)
	}

	// 5. bash -n syntax check on every .sh script
	err = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".sh") {
			return err
		}
		out, bErr := runBashCmd(t, root, "-n", path)
		if bErr != nil {
			t.Fatalf("bash -n failed for %s: %v\n%s", path, bErr, out)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk scripts failed: %v", err)
	}

	// 6. Full dry-run pipeline succeeds and generates verify_report.json
	out, err := runBashCmd(t, root, "./deploy.sh", "--dry-run")
	if err != nil {
		t.Fatalf("deploy.sh --dry-run failed: %v\n%s", err, out)
	}
	reportPath := filepath.Join(root, "verify_report.json")
	rb, err := os.ReadFile(reportPath)
	if err != nil {
		t.Fatalf("missing verify_report.json: %v\n%s", err, out)
	}
	var rep map[string]any
	if err := json.Unmarshal(rb, &rep); err != nil {
		t.Fatalf("invalid verify_report.json: %v\n%s", err, string(rb))
	}
	if rep["overall_status"] != "DRY_RUN" {
		t.Fatalf("expected DRY_RUN report status, got %+v", rep)
	}

	// 7. Lifecycle actions: status, down, and offline prepare dry-run
	if out, err := runBashCmd(t, root, "./deploy.sh", "status", "--dry-run"); err != nil {
		t.Fatalf("status --dry-run failed: %v\n%s", err, out)
	}
	if out, err := runBashCmd(t, root, "./deploy.sh", "down", "--dry-run"); err != nil {
		t.Fatalf("down --dry-run failed: %v\n%s", err, out)
	}
	offlineDir := t.TempDir()
	_ = os.MkdirAll(filepath.Join(offlineDir, "images"), 0o755)
	_ = os.MkdirAll(filepath.Join(offlineDir, "weights"), 0o755)
	_ = os.WriteFile(filepath.Join(offlineDir, "images", "vllm.tar"), []byte("dummy"), 0o644)
	if out, err := runBashCmd(t, root, "./deploy.sh", "prepare", "--offline-dir", offlineDir, "--dry-run"); err != nil || !strings.Contains(out, "docker load -i") {
		t.Fatalf("prepare --offline-dir --dry-run failed: err=%v\n%s", err, out)
	}

	// 8. Editing ONLY config/cluster.env passes integrity check AND propagates into docker run
	envPath := filepath.Join(root, "config/cluster.env")
	origEnv, _ := os.ReadFile(envPath)
	editedEnv := strings.ReplaceAll(string(origEnv), "PREFILL_IMAGE='quay.io/ascend/vllm-ascend:v0.35.0-a5'", "PREFILL_IMAGE='registry.internal/custom/vllm:prod-v2'")
	editedEnv = strings.ReplaceAll(editedEnv, "WEIGHT_DIR='/data/models/dsv41'", "WEIGHT_DIR='/mnt/nvme/weights-v2'")
	editedEnv = strings.ReplaceAll(editedEnv, "VISIBLE_DEVICES='0-7'", "VISIBLE_DEVICES='4-7'")
	editedEnv = strings.ReplaceAll(editedEnv, "SHM_SIZE='512g'", "SHM_SIZE='128g'")
	if err := os.WriteFile(envPath, []byte(editedEnv), 0o644); err != nil {
		t.Fatalf("write edited cluster.env: %v", err)
	}
	if out, err := runBashCmd(t, root, "./deploy.sh", "preflight", "--dry-run"); err != nil {
		t.Fatalf("preflight should allow editing cluster.env, err=%v\n%s", err, out)
	}
	step2Out, err := runBashCmd(t, root, "./deploy.sh", "--only-step", "2", "--dry-run")
	if err != nil {
		t.Fatalf("step 2 dry-run failed: %v\n%s", err, step2Out)
	}
	for _, want := range []string{"registry.internal/custom/vllm:prod-v2", "/mnt/nvme/weights-v2", "ASCEND_VISIBLE_DEVICES=4-7", "--shm-size=128g"} {
		if !strings.Contains(step2Out, want) {
			t.Fatalf("expected runtime override %q in step 2 output:\n%s", want, step2Out)
		}
	}

	// 9. Placeholder fail-fast gate in config/cluster.env must exit non-zero
	badEnv := editedEnv + "\nEXTRA_TOKEN='{{REPLACE_ME}}'\n"
	if err := os.WriteFile(envPath, []byte(badEnv), 0o644); err != nil {
		t.Fatalf("write bad cluster.env: %v", err)
	}
	if out, err := runBashCmd(t, root, "./deploy.sh", "preflight", "--dry-run"); err == nil || !strings.Contains(out, "Unreplaced placeholders") {
		t.Fatalf("expected placeholder gate failure, err=%v\n%s", err, out)
	}
	_ = os.WriteFile(envPath, []byte(editedEnv), 0o644)

	// 10. Tampering with recipe.yaml OR an immutable script must fail manifest SHA256 gate
	rPath := filepath.Join(root, "recipe.yaml")
	origR, _ := os.ReadFile(rPath)
	for _, want := range []string{`api_version: ascendrecipe.io/v2`, "metadata:", "target:", "artifacts:", "topology:", "env:", "roles:", "parallelism:", "engine:"} {
		if !strings.Contains(string(origR), want) {
			t.Fatalf("expected recipe.yaml v2 to contain %q, got:\n%s", want, string(origR))
		}
	}
	_ = os.WriteFile(rPath, append(origR, []byte("\n# tampered recipe\n")...), 0o644)
	if out, err := runBashCmd(t, root, "./deploy.sh", "preflight", "--dry-run"); err == nil || !strings.Contains(out, "SHA256_MISMATCH") {
		t.Fatalf("expected SHA256 integrity failure on tampered recipe.yaml, err=%v\n%s", err, out)
	}
	_ = os.WriteFile(rPath, origR, 0o644)

	s03Path := filepath.Join(root, "scripts/03_start_services.sh")
	origS03, _ := os.ReadFile(s03Path)
	_ = os.WriteFile(s03Path, append(origS03, []byte("\n# tampered\n")...), 0o755)
	if out, err := runBashCmd(t, root, "./deploy.sh", "preflight", "--dry-run"); err == nil || !strings.Contains(out, "SHA256_MISMATCH") {
		t.Fatalf("expected SHA256 integrity failure on tampered script, err=%v\n%s", err, out)
	}
}

func TestRenderCanonicalDockerRun(t *testing.T) {
	// 1. Pure convention (empty extra_items)
	pure := renderCanonicalDockerRun("prefill", &containerConfigSpec{}, "")
	for _, want := range []string{"docker run -itd", "--net=host", "--shm-size={{SHM_SIZE}}", "--ulimit memlock=-1:-1", "-v {{WEIGHT_DIR}}:/models:ro", "{{IMAGE_URI}} bash"} {
		if !strings.Contains(pure, want) {
			t.Fatalf("pure convention missing %q: %s", want, pure)
		}
	}

	// 2. Proxy excludes shm-size, ulimit, driver and weight mounts
	pxy := renderCanonicalDockerRun("proxy", &containerConfigSpec{}, "")
	for _, forbid := range []string{"--shm-size", "memlock", "Ascend/driver", "/models:ro"} {
		if strings.Contains(pxy, forbid) {
			t.Fatalf("proxy convention should omit %q: %s", forbid, pxy)
		}
	}

	// 3. Multi-value mounts/devices + single-value override replaces convention without duplication
	delta := renderCanonicalDockerRun("prefill", &containerConfigSpec{
		ExtraItems: []containerConfigItem{
			{Key: "--shm-size", Value: "256g"},
			{Key: "-v", Value: "/mnt/nvme0:/data/kv_cache"},
			{Key: "-v", Value: "/var/log/vllm:/logs"},
			{Key: "--device", Value: "/dev/infiniband"},
			{Key: "--privileged", Value: ""},
		},
	}, "")
	if strings.Count(delta, "--shm-size") != 1 || !strings.Contains(delta, "--shm-size=256g") {
		t.Fatalf("expected single overridden --shm-size=256g, got: %s", delta)
	}
	for _, want := range []string{"-v /mnt/nvme0:/data/kv_cache", "-v /var/log/vllm:/logs", "--device /dev/infiniband", "--privileged"} {
		if !strings.Contains(delta, want) {
			t.Fatalf("delta missing %q: %s", want, delta)
		}
	}

	// 4. Custom override takes precedence verbatim
	custom := renderCanonicalDockerRun("decode", &containerConfigSpec{
		CustomOverride: true,
		CustomScript:   "docker run -d --network=bridge custom-img:v1 serve",
		ExtraItems:     []containerConfigItem{{Key: "-v", Value: "/ignored:/ignored"}},
	}, "docker run legacy")
	if custom != "docker run -d --network=bridge custom-img:v1 serve" {
		t.Fatalf("expected custom override verbatim, got: %s", custom)
	}

	// 5. Legacy fallback when container_configs entry is nil
	leg := renderCanonicalDockerRun("colocated", nil, "docker run -itd --net=host legacy:v1 bash")
	if leg != "docker run -itd --net=host legacy:v1 bash" {
		t.Fatalf("expected legacy fallback, got: %s", leg)
	}
}

func TestPerRoleVisibleDevicesAndDefaultWeightDir(t *testing.T) {
	bl := model.ScenarioBaseline{
		Code:          "BL-PD-SPLIT-VIS",
		ModelName:     "DeepSeek-V4.1-Flash",
		ChipModel:     "Ascend 950PR",
		DeployMode:    "PD-Disaggregated",
		EngineName:    "vLLM",
		EngineVersion: "v0.35.0",
		ImageURI:      "quay.io/ascend/vllm-ascend:v0.35.0-a5",
		WeightURI:     "obs://bucket/dsv41",
		NodeCount:     1,
		NPUsPerNode:   8,
		TotalNPUs:     8,
	}
	req := model.RecommendRequest{
		ChipModel:             "Ascend 950PR",
		NodeCount:             1,
		TotalNPUs:             8,
		PrefillVisibleDevices: "0-3",
		DecodeVisibleDevices:  "4-7",
	}
	rec := GenerateRecipe(req, model.MatchCandidate{Baseline: bl}, nil, nil)
	tarGz, err := BuildBundleTarGz(rec)
	if err != nil {
		t.Fatalf("BuildBundleTarGz failed: %v", err)
	}
	root := extractBundleToDir(t, tarGz, t.TempDir())
	envBytes, err := os.ReadFile(filepath.Join(root, "config/cluster.env"))
	if err != nil {
		t.Fatalf("read cluster.env: %v", err)
	}
	envText := string(envBytes)
	for _, want := range []string{
		`WEIGHT_DIR="${BUNDLE_ROOT}/weights"`,
		"PREFILL_VISIBLE_DEVICES='0-3'",
		"DECODE_VISIBLE_DEVICES='4-7'",
	} {
		if !strings.Contains(envText, want) {
			t.Fatalf("cluster.env missing %q:\n%s", want, envText)
		}
	}
	out, err := runBashCmd(t, root, "./deploy.sh", "--only-step", "2", "--dry-run")
	if err != nil {
		t.Fatalf("step 2 dry-run failed: %v\n%s", err, out)
	}
	pIdx := strings.Index(out, "ascend_prefill")
	dIdx := strings.Index(out, "ascend_decode")
	if pIdx < 0 || dIdx < 0 {
		t.Fatalf("expected prefill and decode containers in output:\n%s", out)
	}
	if !strings.Contains(out[pIdx:dIdx], "ASCEND_VISIBLE_DEVICES=0-3") {
		t.Fatalf("prefill container missing ASCEND_VISIBLE_DEVICES=0-3:\n%s", out)
	}
	if !strings.Contains(out[dIdx:], "ASCEND_VISIBLE_DEVICES=4-7") {
		t.Fatalf("decode container missing ASCEND_VISIBLE_DEVICES=4-7:\n%s", out)
	}
}

func TestBundleRuntimeHardening(t *testing.T) {
	bl := model.ScenarioBaseline{
		Code:          "BL-HARDEN-COL",
		ModelName:     "DeepSeek-V4.1-Flash",
		ModelCode:     "deepseek-v4.1-flash",
		ChipModel:     "Ascend 950DT",
		DeployMode:    "Colocated",
		EngineName:    "vLLM",
		EngineVersion: "v0.35.0",
		ImageURI:      "quay.io/ascend/vllm-ascend:nightly-main-a5",
		WeightURI:     "https://www.modelscope.cn/models/deepseek-ai/DeepSeek-V4.1-Flash",
		NodeCount:     1,
		NPUsPerNode:   2,
		TotalNPUs:     2,
	}
	req := model.RecommendRequest{
		ChipModel:      "Ascend 950DT",
		NodeCount:      1,
		TotalNPUs:      2,
		PrefillHostIP:  "177.28.25.1",
		VisibleDevices: "4-5",
		ServicePort:    18091,
		ShmSize:        "64g",
	}
	rec := GenerateRecipe(req, model.MatchCandidate{Baseline: bl}, nil, nil)
	tarGz, err := BuildBundleTarGz(rec)
	if err != nil {
		t.Fatalf("BuildBundleTarGz failed: %v", err)
	}
	root := extractBundleToDir(t, tarGz, t.TempDir())

	s02, _ := os.ReadFile(filepath.Join(root, "scripts/02_run_containers.sh"))
	if !strings.Contains(string(s02), `[ -e "${cand_dev}" ]`) || !strings.Contains(string(s02), "ascend_docker_${cname}.env") {
		t.Fatalf("02_run_containers.sh missing device probe or runtime env file generation:\n%s", string(s02))
	}
	if !strings.Contains(string(s02), "ASCEND_RT_VISIBLE_DEVICES") {
		t.Fatalf("02_run_containers.sh missing ASCEND_RT_VISIBLE_DEVICES injection")
	}

	s03, _ := os.ReadFile(filepath.Join(root, "scripts/03_start_services.sh"))
	if !strings.Contains(string(s03), "set -a; source /opt/ascend-bundle/config/cluster.env; set +a") {
		t.Fatalf("03_start_services.sh missing set -a source export:\n%s", string(s03))
	}

	s04, _ := os.ReadFile(filepath.Join(root, "scripts/04_health_check.sh"))
	s04Text := string(s04)
	if !strings.Contains(s04Text, "--noproxy '*'") {
		t.Fatalf("04_health_check.sh missing --noproxy '*':\n%s", s04Text)
	}
	colIdx := strings.Index(s04Text, `check_container "ascend_colocated"`)
	if colIdx < 0 {
		t.Fatalf("04_health_check.sh missing colocated branch")
	}
	colSection := s04Text[colIdx:]
	l2Idx := strings.Index(colSection, `poll_url "${REPORT_ENDPOINT}/health"`)
	smokeIdx := strings.Index(colSection, `CUSTOM_SMOKE="$(find`)
	if l2Idx < 0 || smokeIdx < 0 || smokeIdx < l2Idx {
		t.Fatalf("04_health_check.sh must poll /health BEFORE running CUSTOM_SMOKE (l2=%d, smoke=%d)", l2Idx, smokeIdx)
	}
}

func TestBundleEntrypointsAndLegacyDeduplication(t *testing.T) {
	bl := model.ScenarioBaseline{
		Code:          "BL-ENTRY-DEDUP",
		ModelName:     "DeepSeek-V4.1-Flash",
		ModelCode:     "deepseek-v4.1-flash",
		ChipModel:     "Ascend 950PR",
		DeployMode:    "PD-Disaggregated",
		EngineName:    "vLLM",
		EngineVersion: "v0.35.0",
		ImageURI:      "quay.io/ascend/vllm-ascend:v0.35.0-a5",
		WeightURI:     "https://www.modelscope.cn/models/deepseek-ai/DeepSeek-V4.1-Flash",
		NodeCount:     2,
		NPUsPerNode:   8,
		TotalNPUs:     16,
	}
	legacyDels := []model.Deliverable{
		{Category: "env_config", Title: "Preflight", Filename: "00_preflight_and_patch.sh", Format: "bash", Content: "#!/usr/bin/env bash\necho CUSTOM_PREFLIGHT_MARKER\n"},
		{Category: "env_config", Title: "Legacy Env", Filename: "01_cluster_env.sh", Format: "bash", Content: "export LEGACY_CUSTOM_ENV='hello'\n"},
		{Category: "startup_prefill", Title: "Prefill", Filename: "02_start_prefill.sh", Format: "bash", Content: "#!/usr/bin/env bash\nsource \"$(dirname \"$0\")/01_cluster_env.sh\"\nvllm serve /models\n"},
		{Category: "startup_decode", Title: "Decode", Filename: "03_start_decode.sh", Format: "bash", Content: "#!/usr/bin/env bash\nsource \"$(dirname \"$0\")/01_cluster_env.sh\"\nvllm serve /models\n"},
		{Category: "proxy_router", Title: "Proxy", Filename: "04_start_proxy.sh", Format: "bash", Content: "#!/usr/bin/env bash\npython3 proxy.py\n"},
	}
	rec := GenerateRecipe(model.RecommendRequest{
		ChipModel: "Ascend 950PR", NodeCount: 2, TotalNPUs: 16,
		PrefillHostIP: "10.10.1.11", DecodeHostIP: "10.10.1.12",
		WeightDir: "/data/models/dsv41",
	}, model.MatchCandidate{Baseline: bl}, legacyDels, nil)
	tarGz, err := BuildBundleTarGz(rec)
	if err != nil {
		t.Fatalf("BuildBundleTarGz: %v", err)
	}
	root := extractBundleToDir(t, tarGz, t.TempDir())

	for _, want := range []string{"entrypoints/prefill.sh", "entrypoints/decode.sh", "entrypoints/proxy.sh", "config/cluster.env", "scripts/00_preflight.sh", "scripts/03_start_services.sh"} {
		if _, err := os.Stat(filepath.Join(root, want)); err != nil {
			t.Fatalf("expected %s in bundle: %v", want, err)
		}
	}
	for _, forbid := range []string{"scripts/roles", "config/01_cluster_env.sh", "entrypoints/00_preflight_and_patch.sh", "entrypoints/02_start_prefill.sh"} {
		if _, err := os.Stat(filepath.Join(root, forbid)); err == nil {
			t.Fatalf("legacy duplicate %s must NOT exist in bundle", forbid)
		}
	}
	pf, _ := os.ReadFile(filepath.Join(root, "scripts/00_preflight.sh"))
	if !strings.Contains(string(pf), "CUSTOM_PREFLIGHT_MARKER") {
		t.Fatalf("expected legacy preflight content embedded in 00_preflight.sh:\n%s", string(pf))
	}
	envBytes, _ := os.ReadFile(filepath.Join(root, "config/cluster.env"))
	envText := string(envBytes)
	for _, want := range []string{"LEGACY_CUSTOM_ENV='hello'", "PREFILL_START_SCRIPT='entrypoints/prefill.sh'", "DECODE_START_SCRIPT='entrypoints/decode.sh'", "PROXY_START_SCRIPT='entrypoints/proxy.sh'"} {
		if !strings.Contains(envText, want) {
			t.Fatalf("cluster.env missing %q:\n%s", want, envText)
		}
	}
	prefillBytes, _ := os.ReadFile(filepath.Join(root, "entrypoints/prefill.sh"))
	if strings.Contains(string(prefillBytes), "01_cluster_env.sh") {
		t.Fatalf("entrypoints/prefill.sh should strip legacy source 01_cluster_env.sh:\n%s", string(prefillBytes))
	}
	if out, err := runBashCmd(t, root, "./deploy.sh", "--dry-run"); err != nil {
		t.Fatalf("deploy.sh --dry-run failed: %v\n%s", err, out)
	}
}

func TestPullArtifactsModelScopeFallbackAndRemoteURLs(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/preflight_check.sh":
			_, _ = w.Write([]byte("#!/usr/bin/env bash\necho preflight-ok\n"))
		case "/05_smoke_test.sh":
			_, _ = w.Write([]byte("#!/usr/bin/env bash\necho collision-safe-verify\n"))
		case "/deploy_guide.md":
			_, _ = w.Write([]byte("# Deploy Guide\n"))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	bl := model.ScenarioBaseline{
		Code:          "BL-PULL-TEST",
		ModelName:     "DeepSeek-R1-Distill-Qwen-1.5B",
		ModelCode:     "deepseek-r1-distill-qwen-1.5b",
		ChipModel:     "Ascend 950DT",
		DeployMode:    "Colocated",
		EngineName:    "vLLM",
		EngineVersion: "v0.34.0",
		ImageURI:      "quay.io/ascend/vllm-ascend:nightly-releases-v0.34.0-a5",
		WeightURI:     "https://www.modelscope.cn/models/deepseek-ai/DeepSeek-R1-Distill-Qwen-1.5B",
		NodeCount:     1,
		NPUsPerNode:   1,
		TotalNPUs:     1,
	}
	rec := GenerateRecipe(model.RecommendRequest{
		ChipModel:     "Ascend 950DT",
		NodeCount:     1,
		TotalNPUs:     1,
		PrefillHostIP: "127.0.0.1",
		ServicePort:   18091,
	}, model.MatchCandidate{Baseline: bl}, nil, nil)
	rec.PreflightScriptURL = srv.URL + "/preflight_check.sh"
	rec.VerifyScriptURL = srv.URL + "/05_smoke_test.sh"
	rec.ManualDocURL = srv.URL + "/deploy_guide.md"

	tarGz, err := BuildBundleTarGz(rec)
	if err != nil {
		t.Fatalf("BuildBundleTarGz failed: %v", err)
	}
	root := extractBundleToDir(t, tarGz, t.TempDir())

	// 1. cluster.env exports remote script/doc URLs and preserves WEIGHT_URI
	envBytes, err := os.ReadFile(filepath.Join(root, "config/cluster.env"))
	if err != nil {
		t.Fatalf("read cluster.env: %v", err)
	}
	envText := string(envBytes)
	for _, want := range []string{
		"PREFLIGHT_SCRIPT_URL='" + srv.URL + "/preflight_check.sh'",
		"VERIFY_SCRIPT_URL='" + srv.URL + "/05_smoke_test.sh'",
		"MANUAL_DOC_URL='" + srv.URL + "/deploy_guide.md'",
		"WEIGHT_URI='https://www.modelscope.cn/models/deepseek-ai/DeepSeek-R1-Distill-Qwen-1.5B'",
		`WEIGHT_DIR="${BUNDLE_ROOT}/weights"`,
	} {
		if !strings.Contains(envText, want) {
			t.Fatalf("cluster.env missing %q:\n%s", want, envText)
		}
	}

	// 2. Shell syntax check and embedded Python fallback presence & syntax check
	s01Path := filepath.Join(root, "scripts/01_pull_artifacts.sh")
	if out, err := runBashCmd(t, root, "-n", s01Path); err != nil {
		t.Fatalf("bash -n 01_pull_artifacts.sh failed: %v\n%s", err, out)
	}
	s01Bytes, err := os.ReadFile(s01Path)
	if err != nil {
		t.Fatalf("read 01_pull_artifacts.sh: %v", err)
	}
	s01Text := string(s01Bytes)
	for _, want := range []string{"api/v1/models/", "download_remote_file"} {
		if !strings.Contains(s01Text, want) {
			t.Fatalf("01_pull_artifacts.sh missing %q", want)
		}
	}
	pyRe := regexp.MustCompile("(?s)<<'PYEOF'\n(.*?)\nPYEOF")
	pyMatch := pyRe.FindStringSubmatch(s01Text)
	if len(pyMatch) < 2 {
		t.Fatalf("01_pull_artifacts.sh missing embedded Python ModelScope downloader heredoc")
	}
	pyTmp := filepath.Join(t.TempDir(), "ms_dl.py")
	if err := os.WriteFile(pyTmp, []byte(pyMatch[1]), 0o644); err != nil {
		t.Fatalf("write ms_dl.py: %v", err)
	}
	if out, err := exec.Command("python3", "-m", "py_compile", pyTmp).CombinedOutput(); err != nil {
		t.Fatalf("python3 py_compile failed: %v\n%s", err, string(out))
	}

	// 3. Dry-run reports all 3 remote URL downloads and weight preparation
	dryOut, err := runBashCmd(t, root, "./deploy.sh", "prepare", "--dry-run")
	if err != nil {
		t.Fatalf("deploy.sh prepare --dry-run failed: %v\n%s", err, dryOut)
	}
	for _, want := range []string{
		"[DRY-RUN] Would download " + srv.URL + "/preflight_check.sh",
		"[DRY-RUN] Would download " + srv.URL + "/05_smoke_test.sh",
		"[DRY-RUN] Would download " + srv.URL + "/deploy_guide.md",
		"deepseek-ai/DeepSeek-R1-Distill-Qwen-1.5B",
	} {
		if !strings.Contains(dryOut, want) {
			t.Fatalf("dry-run missing %q:\n%s", want, dryOut)
		}
	}

	// 4. Real local HTTP execution with stub docker + seeded weights/config.json
	stubBin := t.TempDir()
	stubDocker := filepath.Join(stubBin, "docker")
	if err := os.WriteFile(stubDocker, []byte("#!/usr/bin/env bash\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("write stub docker: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(root, "weights"), 0o755); err != nil {
		t.Fatalf("mkdir weights: %v", err)
	}
	if err := os.WriteFile(filepath.Join(root, "weights/config.json"), []byte("{}"), 0o644); err != nil {
		t.Fatalf("seed weights/config.json: %v", err)
	}
	origSmoke, err := os.ReadFile(filepath.Join(root, "tests/05_smoke_test.sh"))
	if err != nil {
		t.Fatalf("read original 05_smoke_test.sh: %v", err)
	}

	cmd := exec.Command("bash", s01Path)
	cmd.Dir = root
	cmd.Env = append(os.Environ(), "PATH="+stubBin+":"+os.Getenv("PATH"), "BUNDLE_ROOT="+root)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("01_pull_artifacts.sh execution failed: %v\n%s", err, string(out))
	}

	// Verify downloaded files and executable bits
	pfInfo, err := os.Stat(filepath.Join(root, "scripts/preflight_check.sh"))
	if err != nil {
		t.Fatalf("expected scripts/preflight_check.sh: %v", err)
	}
	if pfInfo.Mode()&0o111 == 0 {
		t.Fatalf("expected scripts/preflight_check.sh to be executable, mode=%v", pfInfo.Mode())
	}

	remoteSmokePath := filepath.Join(root, "tests/remote_05_smoke_test.sh")
	rsInfo, err := os.Stat(remoteSmokePath)
	if err != nil {
		t.Fatalf("expected collision-safe tests/remote_05_smoke_test.sh: %v", err)
	}
	if rsInfo.Mode()&0o111 == 0 {
		t.Fatalf("expected tests/remote_05_smoke_test.sh to be executable, mode=%v", rsInfo.Mode())
	}
	rsBytes, _ := os.ReadFile(remoteSmokePath)
	if !strings.Contains(string(rsBytes), "collision-safe-verify") {
		t.Fatalf("unexpected remote_05_smoke_test.sh content: %s", string(rsBytes))
	}
	afterSmoke, _ := os.ReadFile(filepath.Join(root, "tests/05_smoke_test.sh"))
	if !bytes.Equal(origSmoke, afterSmoke) {
		t.Fatalf("immutable tests/05_smoke_test.sh must not be overwritten")
	}

	docBytes, err := os.ReadFile(filepath.Join(root, "docs/deploy_guide.md"))
	if err != nil {
		t.Fatalf("expected docs/deploy_guide.md: %v", err)
	}
	if string(docBytes) != "# Deploy Guide\n" {
		t.Fatalf("unexpected deploy_guide.md content: %q", string(docBytes))
	}

	// 5. Preflight integrity gate MUST still pass after downloading remote files
	if out, err := runBashCmd(t, root, "./deploy.sh", "preflight", "--dry-run"); err != nil || !strings.Contains(out, "[GATE OK]") {
		t.Fatalf("preflight --dry-run failed after remote downloads: err=%v\n%s", err, out)
	}
}

func TestRecipeWeightURINeverOverwrittenByLocalWeightDir(t *testing.T) {
	publicURI := "https://www.modelscope.cn/models/deepseek-ai/DeepSeek-V4.1-Flash"
	bl := model.ScenarioBaseline{
		Code:          "BL-NO-LOCAL-ARCHIVE",
		ModelName:     "DeepSeek-V4.1-Flash",
		ModelCode:     "deepseek-v4.1-flash",
		ChipModel:     "Ascend 950DT",
		DeployMode:    "Colocated",
		EngineName:    "vLLM",
		EngineVersion: "v0.35.0",
		ImageURI:      "quay.io/ascend/vllm-ascend:nightly-main-a5",
		WeightURI:     publicURI,
		NodeCount:     1,
		NPUsPerNode:   4,
		TotalNPUs:     4,
	}
	req := model.RecommendRequest{
		ChipModel:   "Ascend 950DT",
		NodeCount:   1,
		TotalNPUs:   4,
		WeightDir:   "/mnt/weight/local-cache",
		ServicePort: 18091,
	}
	rec := GenerateRecipe(req, model.MatchCandidate{Baseline: bl}, nil, nil)
	if rec.WeightURI != publicURI {
		t.Fatalf("expected recipe.WeightURI=%q, got %q", publicURI, rec.WeightURI)
	}
	if rec.DeployContext == nil || rec.DeployContext.WeightDir != "/mnt/weight/local-cache" {
		t.Fatalf("expected deployCtx.WeightDir=/mnt/weight/local-cache, got %+v", rec.DeployContext)
	}
	tarGz, err := BuildBundleTarGz(rec)
	if err != nil {
		t.Fatalf("BuildBundleTarGz failed: %v", err)
	}
	root := extractBundleToDir(t, tarGz, t.TempDir())
	recipeYAML, err := os.ReadFile(filepath.Join(root, "recipe.yaml"))
	if err != nil {
		t.Fatalf("read recipe.yaml: %v", err)
	}
	if !strings.Contains(string(recipeYAML), "default: "+publicURI) {
		t.Fatalf("recipe.yaml weights.default should stay public URI:\n%s", string(recipeYAML))
	}
	if strings.Contains(string(recipeYAML), "/mnt/weight/local-cache") {
		t.Fatalf("recipe.yaml must NOT contain local runtime weight path:\n%s", string(recipeYAML))
	}
	envBytes, err := os.ReadFile(filepath.Join(root, "config/cluster.env"))
	if err != nil {
		t.Fatalf("read cluster.env: %v", err)
	}
	envText := string(envBytes)
	for _, want := range []string{
		"WEIGHT_DIR='/mnt/weight/local-cache'",
		"WEIGHT_URI='" + publicURI + "'",
	} {
		if !strings.Contains(envText, want) {
			t.Fatalf("cluster.env missing %q:\n%s", want, envText)
		}
	}

	// Empty req.WeightDir with remote b.WeightURI must mount ${BUNDLE_ROOT}/weights in docker run preview
	recDefault := GenerateRecipe(model.RecommendRequest{
		ChipModel:   "Ascend 950DT",
		NodeCount:   1,
		TotalNPUs:   4,
		ServicePort: 18091,
	}, model.MatchCandidate{Baseline: bl}, nil, nil)
	if recDefault.DeployContext == nil || !strings.Contains(recDefault.DeployContext.ColocatedDockerArgs, "${BUNDLE_ROOT}/weights:/models:ro") || strings.Contains(recDefault.DeployContext.ColocatedDockerArgs, "https://") {
		t.Fatalf("expected docker run preview to mount ${BUNDLE_ROOT}/weights:/models:ro without remote URL, got: %+v", recDefault.DeployContext)
	}
}
