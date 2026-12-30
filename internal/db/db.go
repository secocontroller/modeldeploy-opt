package db

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	_ "modernc.org/sqlite"
)

func Open(dbPath string) (*sql.DB, error) {
	dir := filepath.Dir(dbPath)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("create db directory: %w", err)
		}
	}

	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)&_pragma=busy_timeout(5000)", dbPath)
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}
	conn.SetMaxOpenConns(1) // SQLite single-writer safety

	if err := conn.Ping(); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}
	if err := migrate(conn); err != nil {
		_ = conn.Close()
		return nil, fmt.Errorf("migrate sqlite: %w", err)
	}
	return conn, nil
}

func migrate(conn *sql.DB) error {
	schema := `
CREATE TABLE IF NOT EXISTS models (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	code TEXT NOT NULL UNIQUE,
	name TEXT NOT NULL,
	family TEXT NOT NULL,
	vendor TEXT NOT NULL DEFAULT '',
	repo_id TEXT NOT NULL,
	task_type TEXT NOT NULL DEFAULT 'LLM',
	arch_type TEXT NOT NULL DEFAULT 'MoE',
	modalities_json TEXT NOT NULL DEFAULT '["Text"]',
	total_params_b REAL NOT NULL DEFAULT 0,
	active_params_b REAL NOT NULL DEFAULT 0,
	prefill_active_params_b REAL NOT NULL DEFAULT 0,
	num_layers INTEGER NOT NULL DEFAULT 0,
	hidden_size INTEGER NOT NULL DEFAULT 0,
	attention_type TEXT NOT NULL DEFAULT 'MLA',
	max_context_len INTEGER NOT NULL DEFAULT 131072,
	num_experts INTEGER NOT NULL DEFAULT 0,
	active_experts INTEGER NOT NULL DEFAULT 0,
	kv_bytes_per_token INTEGER NOT NULL DEFAULT 0,
	has_vision_tower INTEGER NOT NULL DEFAULT 0,
	has_engram_memory INTEGER NOT NULL DEFAULT 0,
	engram_size_gb REAL NOT NULL DEFAULT 0,
	simulation_supported INTEGER NOT NULL DEFAULT 0,
	spec_decode_method TEXT NOT NULL DEFAULT '',
	tokenizer_mode TEXT NOT NULL DEFAULT 'auto',
	reasoning_parser TEXT NOT NULL DEFAULT '',
	tool_call_parser TEXT NOT NULL DEFAULT '',
	variants_json TEXT NOT NULL DEFAULT '[]',
	architecture_notes TEXT NOT NULL DEFAULT '',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS ai_card_profiles (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	card_name TEXT NOT NULL UNIQUE,
	chip_model TEXT NOT NULL,
	arch_generation TEXT NOT NULL DEFAULT 'A5',
	form_factor TEXT NOT NULL DEFAULT '标准模组',
	hbm_capacity_gb REAL NOT NULL DEFAULT 64,
	hbm_bandwidth_gbs REAL NOT NULL DEFAULT 0,
	fp16_bf16_tflops REAL NULL,
	fp32_tflops REAL NULL,
	fp8_tflops REAL NULL,
	int8_tops REAL NULL,
	mxfp4_tflops REAL NULL,
	ai_core_count INTEGER NULL,
	cube_core_count INTEGER NULL,
	vector_core_count INTEGER NULL,
	interconnect_protocol TEXT NOT NULL DEFAULT 'HCCS',
	interconnect_bandwidth_gbs REAL NOT NULL DEFAULT 0,
	host_interface TEXT NOT NULL DEFAULT 'PCIe Gen5 x16 (64GB/s)',
	supported_precisions TEXT NOT NULL DEFAULT '[]',
	has_operator_profile INTEGER NOT NULL DEFAULT 1,
	sim_hardware_name TEXT NOT NULL DEFAULT '',
	description TEXT NOT NULL DEFAULT '',
	updated_at TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS scenario_baselines (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	code TEXT NOT NULL UNIQUE,
	title TEXT NOT NULL,
	business_type TEXT NOT NULL DEFAULT 'text_gen',
	workload_profile_json TEXT NOT NULL DEFAULT '{}',
	sla_targets_json TEXT NOT NULL DEFAULT '{}',
	sla_achieved_json TEXT NOT NULL DEFAULT '{}',
	model_id INTEGER NOT NULL,
	model_variant TEXT NOT NULL DEFAULT '',
	version TEXT NOT NULL DEFAULT 'v1.0',
	maturity TEXT NOT NULL DEFAULT 'Verified-Prod',
	publish_status TEXT NOT NULL DEFAULT 'published',
	reuse_scope TEXT NOT NULL DEFAULT 'general',
	customer_name TEXT NOT NULL DEFAULT '',
	parent_baseline_id INTEGER NULL,
	optimization_diff TEXT NOT NULL DEFAULT '',
	card_id INTEGER NULL,
	deploy_hardware_config_json TEXT NOT NULL DEFAULT '{}',
	chip_model TEXT NOT NULL,
	node_form_factor TEXT NOT NULL DEFAULT '',
	node_count INTEGER NOT NULL DEFAULT 1,
	npus_per_node INTEGER NOT NULL DEFAULT 8,
	total_npus INTEGER NOT NULL DEFAULT 8,
	interconnect TEXT NOT NULL DEFAULT '',
	host_dram_gb INTEGER NOT NULL DEFAULT 512,
	nvme_ssd_required INTEGER NOT NULL DEFAULT 0,
	engine_name TEXT NOT NULL DEFAULT 'vLLM',
	engine_version TEXT NOT NULL DEFAULT '',
	cann_version TEXT NOT NULL DEFAULT '',
	hdk_version TEXT NOT NULL DEFAULT '',
	scenario_tag TEXT NOT NULL DEFAULT '',
	input_len_avg INTEGER NOT NULL DEFAULT 4096,
	input_len_p95 INTEGER NOT NULL DEFAULT 8192,
	output_len_avg INTEGER NOT NULL DEFAULT 1024,
	output_len_p95 INTEGER NOT NULL DEFAULT 2048,
	concurrency INTEGER NOT NULL DEFAULT 32,
	qps REAL NOT NULL DEFAULT 0,
	prefix_cache_hit_ratio REAL NOT NULL DEFAULT 0,
	multimodal_enabled INTEGER NOT NULL DEFAULT 0,
	deploy_mode TEXT NOT NULL DEFAULT 'Colocated',
	topology_summary TEXT NOT NULL DEFAULT '',
	quantization TEXT NOT NULL DEFAULT 'FP8',
	kv_cache_dtype TEXT NOT NULL DEFAULT 'fp8',
	parallel_config_json TEXT NOT NULL DEFAULT '{}',
	kv_transfer_protocol TEXT NOT NULL DEFAULT 'None',
	target_ttft_ms REAL NOT NULL DEFAULT 0,
	target_tpot_ms REAL NOT NULL DEFAULT 0,
	ttft_avg_ms REAL NOT NULL DEFAULT 0,
	ttft_p90_ms REAL NOT NULL DEFAULT 0,
	ttft_p99_ms REAL NOT NULL DEFAULT 0,
	tpot_avg_ms REAL NOT NULL DEFAULT 0,
	tpot_p90_ms REAL NOT NULL DEFAULT 0,
	tpot_p99_ms REAL NOT NULL DEFAULT 0,
	throughput_per_npu_tps REAL NOT NULL DEFAULT 0,
	total_throughput_tps REAL NOT NULL DEFAULT 0,
	hbm_peak_gb REAL NOT NULL DEFAULT 0,
	accuracy_json TEXT NOT NULL DEFAULT '{}',
	stability_hours INTEGER NOT NULL DEFAULT 24,
	image_uri TEXT NOT NULL DEFAULT '',
	weight_uri TEXT NOT NULL DEFAULT '',
	owner_fde TEXT NOT NULL DEFAULT '',
	project_source TEXT NOT NULL DEFAULT '',
	summary TEXT NOT NULL DEFAULT '',
	profile_json TEXT NOT NULL DEFAULT '{}',
	created_at TEXT NOT NULL,
	updated_at TEXT NOT NULL,
	FOREIGN KEY (model_id) REFERENCES models(id) ON DELETE RESTRICT,
	FOREIGN KEY (parent_baseline_id) REFERENCES scenario_baselines(id) ON DELETE SET NULL
);

CREATE TABLE IF NOT EXISTS deliverables (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	baseline_id INTEGER NOT NULL,
	category TEXT NOT NULL,
	title TEXT NOT NULL,
	filename TEXT NOT NULL,
	format TEXT NOT NULL DEFAULT 'bash',
	content TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	sort_order INTEGER NOT NULL DEFAULT 10,
	updated_at TEXT NOT NULL,
	FOREIGN KEY (baseline_id) REFERENCES scenario_baselines(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS validation_runs (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	baseline_id INTEGER NOT NULL,
	project_name TEXT NOT NULL,
	tester TEXT NOT NULL,
	target_chip TEXT NOT NULL,
	target_nodes INTEGER NOT NULL DEFAULT 1,
	target_npus INTEGER NOT NULL DEFAULT 8,
	workload_desc TEXT NOT NULL DEFAULT '',
	target_ttft_ms REAL NOT NULL DEFAULT 0,
	target_tpot_ms REAL NOT NULL DEFAULT 0,
	measured_ttft_p90_ms REAL NOT NULL DEFAULT 0,
	measured_tpot_p90_ms REAL NOT NULL DEFAULT 0,
	measured_throughput_tps REAL NOT NULL DEFAULT 0,
	accuracy_pass INTEGER NOT NULL DEFAULT 1,
	sla_verdict TEXT NOT NULL DEFAULT 'PASS',
	notes TEXT NOT NULL DEFAULT '',
	promoted_baseline_id INTEGER NULL,
	created_at TEXT NOT NULL,
	FOREIGN KEY (baseline_id) REFERENCES scenario_baselines(id) ON DELETE CASCADE,
	FOREIGN KEY (promoted_baseline_id) REFERENCES scenario_baselines(id) ON DELETE SET NULL
);

CREATE INDEX IF NOT EXISTS idx_baselines_model ON scenario_baselines(model_id);
CREATE INDEX IF NOT EXISTS idx_baselines_chip ON scenario_baselines(chip_model);
CREATE INDEX IF NOT EXISTS idx_deliverables_baseline ON deliverables(baseline_id);
CREATE INDEX IF NOT EXISTS idx_validations_baseline ON validation_runs(baseline_id);
`
	if _, err := conn.Exec(schema); err != nil {
		return err
	}
	if err := ensureAICardProfileV2(conn); err != nil {
		return err
	}
	if err := ensureModelColumns(conn); err != nil {
		return err
	}
	return ensureBaselineColumns(conn)
}

func ensureModelColumns(conn *sql.DB) error {
	cols := []struct {
		name string
		def  string
	}{
		{"vendor", "TEXT NOT NULL DEFAULT ''"},
		{"modalities_json", `TEXT NOT NULL DEFAULT '["Text"]'`},
		{"simulation_supported", "INTEGER NOT NULL DEFAULT 0"},
	}
	existing := map[string]bool{}
	rows, err := conn.Query(`PRAGMA table_info(models)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		existing[name] = true
	}
	for _, c := range cols {
		if !existing[c.name] {
			if _, err := conn.Exec(fmt.Sprintf("ALTER TABLE models ADD COLUMN %s %s", c.name, c.def)); err != nil {
				return err
			}
		}
	}
	return nil
}

func ensureAICardProfileV2(conn *sql.DB) error {
	existing := map[string]bool{}
	rows, err := conn.Query(`PRAGMA table_info(ai_card_profiles)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		existing[name] = true
	}
	if existing["arch_generation"] && existing["supported_precisions"] && existing["interconnect_protocol"] &&
		!existing["dies_per_card"] && !existing["lifecycle_status"] && !existing["min_software_stack"] && !existing["max_tdp_w"] {
		if !existing["sim_hardware_name"] {
			if _, err := conn.Exec(`ALTER TABLE ai_card_profiles ADD COLUMN sim_hardware_name TEXT NOT NULL DEFAULT ''`); err != nil {
				return fmt.Errorf("add sim_hardware_name: %w", err)
			}
		}
		if !existing["updated_at"] {
			if _, err := conn.Exec(`ALTER TABLE ai_card_profiles ADD COLUMN updated_at TEXT NOT NULL DEFAULT ''`); err != nil {
				return fmt.Errorf("add updated_at: %w", err)
			}
		}
		if !existing["fp32_tflops"] {
			if _, err := conn.Exec(`ALTER TABLE ai_card_profiles ADD COLUMN fp32_tflops REAL NULL`); err != nil {
				return fmt.Errorf("add fp32_tflops: %w", err)
			}
		}
		if !existing["cube_core_count"] {
			if _, err := conn.Exec(`ALTER TABLE ai_card_profiles ADD COLUMN cube_core_count INTEGER NULL`); err != nil {
				return fmt.Errorf("add cube_core_count: %w", err)
			}
		}
		if !existing["vector_core_count"] {
			if _, err := conn.Exec(`ALTER TABLE ai_card_profiles ADD COLUMN vector_core_count INTEGER NULL`); err != nil {
				return fmt.Errorf("add vector_core_count: %w", err)
			}
		}
		// Normalize legacy arch_generation labels to A5/A3/A2/310.
		for _, stmt := range []string{
			`UPDATE ai_card_profiles SET cube_core_count = ai_core_count WHERE cube_core_count IS NULL AND ai_core_count IS NOT NULL`,
			`UPDATE ai_card_profiles SET arch_generation = 'A5' WHERE arch_generation = 'Ascend A5'`,
			`UPDATE ai_card_profiles SET arch_generation = 'A3' WHERE arch_generation = 'Ascend A3'`,
			`UPDATE ai_card_profiles SET arch_generation = 'A2' WHERE arch_generation = 'Ascend A2'`,
			`UPDATE ai_card_profiles SET arch_generation = '310' WHERE arch_generation = 'Ascend 310'`,
			`UPDATE ai_card_profiles SET sim_hardware_name = 'ATLAS_950_500T_96G' WHERE card_name = 'Ascend 950PR' AND sim_hardware_name = ''`,
			`UPDATE ai_card_profiles SET sim_hardware_name = 'ATLAS_950_485T_128G' WHERE card_name = 'Ascend 950DT' AND sim_hardware_name = ''`,
			`UPDATE ai_card_profiles SET sim_hardware_name = 'ATLAS_910C_376T_64G' WHERE card_name = 'Ascend 910C' AND sim_hardware_name = ''`,
			`UPDATE ai_card_profiles SET sim_hardware_name = 'ATLAS_910B2_376T_64G' WHERE card_name = 'Ascend 910B2' AND sim_hardware_name = ''`,
			`UPDATE ai_card_profiles SET sim_hardware_name = 'ATLAS_910B3_313T_64G' WHERE card_name = 'Ascend 910B3' AND sim_hardware_name = ''`,
			`UPDATE ai_card_profiles SET form_factor = '标准模组' WHERE form_factor = 'OAM模组'`,
			`UPDATE ai_card_profiles SET form_factor = '超节点模组' WHERE form_factor = '板载模组'`,
			`UPDATE ai_card_profiles SET updated_at = datetime('now') WHERE updated_at = ''`,
		} {
			if _, err := conn.Exec(stmt); err != nil {
				return fmt.Errorf("migrate ai_card_profiles sim/arch: %w", err)
			}
		}
		return nil
	}
	// Upgrade ai_card_profiles to Ascend-only v4 schema; seed.go will repopulate & relink baselines.
	stmts := []string{
		`DROP TABLE IF EXISTS ai_card_profiles`,
		`CREATE TABLE ai_card_profiles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			card_name TEXT NOT NULL UNIQUE,
			chip_model TEXT NOT NULL,
			arch_generation TEXT NOT NULL DEFAULT 'A5',
			form_factor TEXT NOT NULL DEFAULT '标准模组',
			hbm_capacity_gb REAL NOT NULL DEFAULT 64,
			hbm_bandwidth_gbs REAL NOT NULL DEFAULT 0,
			fp16_bf16_tflops REAL NULL,
			fp32_tflops REAL NULL,
			fp8_tflops REAL NULL,
			int8_tops REAL NULL,
			mxfp4_tflops REAL NULL,
			ai_core_count INTEGER NULL,
			cube_core_count INTEGER NULL,
			vector_core_count INTEGER NULL,
			interconnect_protocol TEXT NOT NULL DEFAULT 'HCCS',
			interconnect_bandwidth_gbs REAL NOT NULL DEFAULT 0,
			host_interface TEXT NOT NULL DEFAULT 'PCIe Gen5 x16 (64GB/s)',
			supported_precisions TEXT NOT NULL DEFAULT '[]',
			has_operator_profile INTEGER NOT NULL DEFAULT 1,
			sim_hardware_name TEXT NOT NULL DEFAULT '',
			description TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT ''
		)`,
		`UPDATE scenario_baselines SET card_id = NULL`,
	}
	for _, s := range stmts {
		if _, err := conn.Exec(s); err != nil {
			return fmt.Errorf("upgrade ai_card_profiles v2: %w", err)
		}
	}
	return nil
}

func ensureBaselineColumns(conn *sql.DB) error {
	cols := []struct {
		name string
		def  string
	}{
		{"target_ttft_ms", "REAL NOT NULL DEFAULT 0"},
		{"target_tpot_ms", "REAL NOT NULL DEFAULT 0"},
		{"profile_json", "TEXT NOT NULL DEFAULT '{}'"},
		{"card_id", "INTEGER NULL"},
		{"deploy_hardware_config_json", "TEXT NOT NULL DEFAULT '{}'"},
		{"publish_status", "TEXT NOT NULL DEFAULT 'published'"},
		{"reuse_scope", "TEXT NOT NULL DEFAULT 'general'"},
		{"customer_name", "TEXT NOT NULL DEFAULT ''"},
		{"business_type", "TEXT NOT NULL DEFAULT 'text_gen'"},
		{"workload_profile_json", "TEXT NOT NULL DEFAULT '{}'"},
		{"sla_targets_json", "TEXT NOT NULL DEFAULT '{}'"},
		{"sla_achieved_json", "TEXT NOT NULL DEFAULT '{}'"},
	}
	existing := map[string]bool{}
	rows, err := conn.Query(`PRAGMA table_info(scenario_baselines)`)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err != nil {
			return err
		}
		existing[name] = true
	}
	for _, c := range cols {
		if !existing[c.name] {
			if _, err := conn.Exec(fmt.Sprintf("ALTER TABLE scenario_baselines ADD COLUMN %s %s", c.name, c.def)); err != nil {
				return err
			}
		}
	}
	// Normalize legacy plugin names in scenario_baselines to main frameworks.
	if _, err := conn.Exec(`UPDATE scenario_baselines SET engine_name = 'vLLM' WHERE engine_name IN ('vLLM-Ascend', 'vllm-ascend', 'vllm-omni')`); err != nil {
		return err
	}
	if _, err := conn.Exec(`UPDATE scenario_baselines SET engine_name = 'SGLang' WHERE engine_name IN ('SGLang-Ascend', 'sglang-ascend')`); err != nil {
		return err
	}
	// Ensure Draft ("调优中") baselines are never marked published.
	if _, err := conn.Exec(`UPDATE scenario_baselines SET publish_status = 'unpublished' WHERE maturity = 'Draft'`); err != nil {
		return err
	}
	if _, err := conn.Exec(`UPDATE scenario_baselines SET publish_status = 'published' WHERE publish_status = '' AND maturity != 'Draft'`); err != nil {
		return err
	}
	if _, err := conn.Exec(`UPDATE scenario_baselines SET reuse_scope = 'general' WHERE reuse_scope = '' OR reuse_scope IS NULL`); err != nil {
		return err
	}
	if _, err := conn.Exec(`UPDATE scenario_baselines SET reuse_scope = 'customer_specific', customer_name = '腾讯' WHERE code = 'BL-HY41F-950DT-2N16C-PD-008' AND customer_name = ''`); err != nil {
		return err
	}
	if _, err := conn.Exec(`UPDATE scenario_baselines SET business_type = 'text_gen' WHERE business_type = '' OR business_type IS NULL`); err != nil {
		return err
	}
	// Remove legacy standalone launch_online_dp.py deliverable and converge prefill startup to self-contained vllm serve.
	if _, err := conn.Exec(`DELETE FROM deliverables WHERE filename = 'launch_online_dp.py'`); err != nil {
		return err
	}
	const selfContainedPrefill = `#!/usr/bin/env bash
set -euo pipefail

# docker run --rm -it --name dsv41_prefill --net=host --shm-size={{SHM_SIZE}} \
#   -e ASCEND_VISIBLE_DEVICES={{VISIBLE_DEVICES}} \
#   -v /usr/local/Ascend/driver:/usr/local/Ascend/driver \
#   -v "${WEIGHT_DIR}:${WEIGHT_DIR}" {{PREFILL_IMAGE_URI}} bash

export VLLM_HOST_IP="{{PREFILL_HOST_IP}}"
vllm serve "{{PREFILL_WEIGHT_DIR}}" \
  --served-model-name "deepseek-v4.1-flash" \
  --host 0.0.0.0 --port {{SERVICE_PORT}} \
  --tensor-parallel-size 1 \
  --data-parallel-size 8 \
  --data-parallel-size-local 8 \
  --data-parallel-address "{{PREFILL_HOST_IP}}" \
  --data-parallel-rpc-port {{DP_RPC_PORT}} \
  --enable-expert-parallel \
  --max-num-seqs 64 \
  --max-model-len 32768 \
  --trust-remote-code
`
	if _, err := conn.Exec(`UPDATE deliverables SET content = ? WHERE filename IN ('02_start_prefill.sh', 'prefill.sh') AND content LIKE '%launch_online_dp.py%'`, selfContainedPrefill); err != nil {
		return err
	}

	// Preserve legacy 00_preflight_and_patch.sh and 01_cluster_env.sh content inside profile_json.practice before deleting redundant rows.
	type legacyRow struct {
		baselineID int64
		filename   string
		content    string
	}
	var legacyRows []legacyRow
	rows, err = conn.Query(`SELECT baseline_id, filename, content FROM deliverables WHERE filename IN ('00_preflight_and_patch.sh', '01_cluster_env.sh')`)
	if err == nil {
		for rows.Next() {
			var lr legacyRow
			if scanErr := rows.Scan(&lr.baselineID, &lr.filename, &lr.content); scanErr == nil {
				legacyRows = append(legacyRows, lr)
			}
		}
		_ = rows.Close()
	}
	for _, lr := range legacyRows {
		var rawProfile sql.NullString
		if qErr := conn.QueryRow(`SELECT profile_json FROM scenario_baselines WHERE id = ?`, lr.baselineID).Scan(&rawProfile); qErr != nil {
			continue
		}
		prof := map[string]any{}
		if rawProfile.Valid && strings.TrimSpace(rawProfile.String) != "" {
			_ = json.Unmarshal([]byte(rawProfile.String), &prof)
		}
		practice, ok := prof["practice"].(map[string]any)
		if !ok || practice == nil {
			practice = map[string]any{}
			prof["practice"] = practice
		}
		changed := false
		if lr.filename == "00_preflight_and_patch.sh" {
			cur, _ := practice["preflight_script"].(string)
			if strings.TrimSpace(cur) == "" && strings.TrimSpace(lr.content) != "" {
				practice["preflight_script"] = strings.TrimSpace(lr.content)
				changed = true
			}
		} else if lr.filename == "01_cluster_env.sh" {
			cur, _ := practice["deploy_config"].(string)
			if strings.TrimSpace(cur) == "" && strings.TrimSpace(lr.content) != "" {
				var envLines []string
				for _, line := range strings.Split(lr.content, "\n") {
					t := strings.TrimSpace(line)
					if strings.HasPrefix(t, "export ") {
						envLines = append(envLines, strings.TrimSpace(strings.TrimPrefix(t, "export ")))
					}
				}
				if len(envLines) > 0 {
					practice["deploy_config"] = strings.Join(envLines, "\n")
					changed = true
				}
			}
		}
		if changed {
			if b, mErr := json.Marshal(prof); mErr == nil {
				_, _ = conn.Exec(`UPDATE scenario_baselines SET profile_json = ? WHERE id = ?`, string(b), lr.baselineID)
			}
		}
	}

	// Converge legacy numbered role scripts to unnumbered entrypoints and drop redundant env/preflight rows.
	renames := []struct{ oldName, newName string }{
		{"02_start_prefill.sh", "prefill.sh"},
		{"03_start_decode.sh", "decode.sh"},
		{"04_start_proxy.sh", "proxy.sh"},
		{"02_start_service.sh", "colocated.sh"},
		{"01b_start_meta_service.sh", "kv_pool.sh"},
	}
	for _, r := range renames {
		if _, err := conn.Exec(`UPDATE deliverables SET filename = ? WHERE filename = ?`, r.newName, r.oldName); err != nil {
			return err
		}
	}
	if _, err := conn.Exec(`UPDATE deliverables SET content = REPLACE(content, 'source "$(dirname "$0")/01_cluster_env.sh"' || char(10), '') WHERE content LIKE '%01_cluster_env.sh%'`); err != nil {
		return err
	}
	if _, err := conn.Exec(`DELETE FROM deliverables WHERE filename IN ('01_cluster_env.sh', '00_preflight_and_patch.sh')`); err != nil {
		return err
	}
	return nil
}
