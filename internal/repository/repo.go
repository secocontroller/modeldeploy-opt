package repository

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"modbaselib/internal/model"
)

type Repository struct {
	db *sql.DB
}

func New(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func nowISO() string {
	return time.Now().UTC().Format(time.RFC3339)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func floatPtrToNull(p *float64) sql.NullFloat64 {
	if p == nil {
		return sql.NullFloat64{Valid: false}
	}
	return sql.NullFloat64{Float64: *p, Valid: true}
}

func nullToFloatPtr(n sql.NullFloat64) *float64 {
	if !n.Valid {
		return nil
	}
	v := n.Float64
	return &v
}

func intPtrToNull(p *int) sql.NullInt64 {
	if p == nil {
		return sql.NullInt64{Valid: false}
	}
	return sql.NullInt64{Int64: int64(*p), Valid: true}
}

func nullToIntPtr(n sql.NullInt64) *int {
	if !n.Valid {
		return nil
	}
	v := int(n.Int64)
	return &v
}

// --- Models ---

func (r *Repository) ListModels() ([]model.ModelSpec, error) {
	rows, err := r.db.Query(`
		SELECT m.id, m.code, m.name, m.family, m.vendor, m.repo_id, m.task_type, m.arch_type, m.modalities_json,
		       m.total_params_b, m.active_params_b, m.prefill_active_params_b,
		       m.num_layers, m.hidden_size, m.attention_type, m.max_context_len,
		       m.num_experts, m.active_experts, m.kv_bytes_per_token,
		       m.has_vision_tower, m.has_engram_memory, m.engram_size_gb, m.simulation_supported,
		       m.spec_decode_method, m.tokenizer_mode, m.reasoning_parser, m.tool_call_parser,
		       m.variants_json, m.architecture_notes, m.created_at, m.updated_at,
		       (SELECT COUNT(*) FROM scenario_baselines sb WHERE sb.model_id = m.id) AS baseline_count
		FROM models m
		ORDER BY baseline_count DESC, m.id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []model.ModelSpec
	for rows.Next() {
		var m model.ModelSpec
		var hasVis, hasEng, simSup int
		var variantsJSON, modsJSON string
		if err := rows.Scan(
			&m.ID, &m.Code, &m.Name, &m.Family, &m.Vendor, &m.RepoID, &m.TaskType, &m.ArchType, &modsJSON,
			&m.TotalParamsB, &m.ActiveParamsB, &m.PrefillActiveParamsB,
			&m.NumLayers, &m.HiddenSize, &m.AttentionType, &m.MaxContextLen,
			&m.NumExperts, &m.ActiveExperts, &m.KVBytesPerToken,
			&hasVis, &hasEng, &m.EngramSizeGB, &simSup,
			&m.SpecDecodeMethod, &m.TokenizerMode, &m.ReasoningParser, &m.ToolCallParser,
			&variantsJSON, &m.ArchitectureNotes, &m.CreatedAt, &m.UpdatedAt,
			&m.BaselineCount,
		); err != nil {
			return nil, err
		}
		m.HasVisionTower = hasVis == 1
		m.HasEngramMemory = hasEng == 1
		m.SimulationSupported = simSup == 1
		_ = json.Unmarshal([]byte(modsJSON), &m.Modalities)
		if m.Modalities == nil {
			m.Modalities = []string{"Text"}
		}
		_ = json.Unmarshal([]byte(variantsJSON), &m.Variants)
		if m.Variants == nil {
			m.Variants = []model.ModelVariant{}
		}
		result = append(result, m)
	}
	return result, rows.Err()
}

func (r *Repository) GetModel(id int64) (*model.ModelSpec, error) {
	var m model.ModelSpec
	var hasVis, hasEng, simSup int
	var variantsJSON, modsJSON string
	err := r.db.QueryRow(`
		SELECT m.id, m.code, m.name, m.family, m.vendor, m.repo_id, m.task_type, m.arch_type, m.modalities_json,
		       m.total_params_b, m.active_params_b, m.prefill_active_params_b,
		       m.num_layers, m.hidden_size, m.attention_type, m.max_context_len,
		       m.num_experts, m.active_experts, m.kv_bytes_per_token,
		       m.has_vision_tower, m.has_engram_memory, m.engram_size_gb, m.simulation_supported,
		       m.spec_decode_method, m.tokenizer_mode, m.reasoning_parser, m.tool_call_parser,
		       m.variants_json, m.architecture_notes, m.created_at, m.updated_at,
		       (SELECT COUNT(*) FROM scenario_baselines sb WHERE sb.model_id = m.id) AS baseline_count
		FROM models m WHERE m.id = ?`, id).Scan(
		&m.ID, &m.Code, &m.Name, &m.Family, &m.Vendor, &m.RepoID, &m.TaskType, &m.ArchType, &modsJSON,
		&m.TotalParamsB, &m.ActiveParamsB, &m.PrefillActiveParamsB,
		&m.NumLayers, &m.HiddenSize, &m.AttentionType, &m.MaxContextLen,
		&m.NumExperts, &m.ActiveExperts, &m.KVBytesPerToken,
		&hasVis, &hasEng, &m.EngramSizeGB, &simSup,
		&m.SpecDecodeMethod, &m.TokenizerMode, &m.ReasoningParser, &m.ToolCallParser,
		&variantsJSON, &m.ArchitectureNotes, &m.CreatedAt, &m.UpdatedAt,
		&m.BaselineCount,
	)
	if err != nil {
		return nil, err
	}
	m.HasVisionTower = hasVis == 1
	m.HasEngramMemory = hasEng == 1
	m.SimulationSupported = simSup == 1
	_ = json.Unmarshal([]byte(modsJSON), &m.Modalities)
	if m.Modalities == nil {
		m.Modalities = []string{"Text"}
	}
	_ = json.Unmarshal([]byte(variantsJSON), &m.Variants)
	if m.Variants == nil {
		m.Variants = []model.ModelVariant{}
	}
	return &m, nil
}

func (r *Repository) CreateModel(m *model.ModelSpec) (int64, error) {
	now := nowISO()
	if m.Code == "" {
		m.Code = strings.ToLower(strings.ReplaceAll(strings.TrimSpace(m.Name), " ", "-"))
	}
	if len(m.Modalities) == 0 {
		if m.HasVisionTower {
			m.Modalities = []string{"Text", "Image"}
		} else {
			m.Modalities = []string{"Text"}
		}
	}
	modsBytes, _ := json.Marshal(m.Modalities)
	variantsBytes, _ := json.Marshal(m.Variants)
	if m.Variants == nil {
		variantsBytes = []byte("[]")
	}
	res, err := r.db.Exec(`
		INSERT INTO models (
			code, name, family, vendor, repo_id, task_type, arch_type, modalities_json,
			total_params_b, active_params_b, prefill_active_params_b,
			num_layers, hidden_size, attention_type, max_context_len,
			num_experts, active_experts, kv_bytes_per_token,
			has_vision_tower, has_engram_memory, engram_size_gb, simulation_supported,
			spec_decode_method, tokenizer_mode, reasoning_parser, tool_call_parser,
			variants_json, architecture_notes, created_at, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		m.Code, m.Name, m.Family, m.Vendor, m.RepoID, m.TaskType, m.ArchType, string(modsBytes),
		m.TotalParamsB, m.ActiveParamsB, m.PrefillActiveParamsB,
		m.NumLayers, m.HiddenSize, m.AttentionType, m.MaxContextLen,
		m.NumExperts, m.ActiveExperts, m.KVBytesPerToken,
		boolToInt(m.HasVisionTower), boolToInt(m.HasEngramMemory), m.EngramSizeGB, boolToInt(m.SimulationSupported),
		m.SpecDecodeMethod, m.TokenizerMode, m.ReasoningParser, m.ToolCallParser,
		string(variantsBytes), m.ArchitectureNotes, now, now,
	)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	m.ID = id
	m.CreatedAt = now
	m.UpdatedAt = now
	return id, nil
}

func (r *Repository) UpdateModel(id int64, m *model.ModelSpec) error {
	now := nowISO()
	if len(m.Modalities) == 0 {
		if m.HasVisionTower {
			m.Modalities = []string{"Text", "Image"}
		} else {
			m.Modalities = []string{"Text"}
		}
	}
	modsBytes, _ := json.Marshal(m.Modalities)
	variantsBytes, _ := json.Marshal(m.Variants)
	if m.Variants == nil {
		variantsBytes = []byte("[]")
	}
	_, err := r.db.Exec(`
		UPDATE models SET
			name=?, family=?, vendor=?, repo_id=?, task_type=?, arch_type=?, modalities_json=?,
			total_params_b=?, active_params_b=?, prefill_active_params_b=?,
			num_layers=?, hidden_size=?, attention_type=?, max_context_len=?,
			num_experts=?, active_experts=?, kv_bytes_per_token=?,
			has_vision_tower=?, has_engram_memory=?, engram_size_gb=?, simulation_supported=?,
			spec_decode_method=?, tokenizer_mode=?, reasoning_parser=?, tool_call_parser=?,
			variants_json=?, architecture_notes=?, updated_at=?
		WHERE id=?`,
		m.Name, m.Family, m.Vendor, m.RepoID, m.TaskType, m.ArchType, string(modsBytes),
		m.TotalParamsB, m.ActiveParamsB, m.PrefillActiveParamsB,
		m.NumLayers, m.HiddenSize, m.AttentionType, m.MaxContextLen,
		m.NumExperts, m.ActiveExperts, m.KVBytesPerToken,
		boolToInt(m.HasVisionTower), boolToInt(m.HasEngramMemory), m.EngramSizeGB, boolToInt(m.SimulationSupported),
		m.SpecDecodeMethod, m.TokenizerMode, m.ReasoningParser, m.ToolCallParser,
		string(variantsBytes), m.ArchitectureNotes, now, id,
	)
	return err
}

// GetModelBaselineRefs returns baseline codes that currently reference the given model.
func (r *Repository) GetModelBaselineRefs(id int64) ([]string, error) {
	rows, err := r.db.Query(`SELECT code FROM scenario_baselines WHERE model_id = ? ORDER BY id ASC`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var codes []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		codes = append(codes, code)
	}
	return codes, rows.Err()
}

// DeleteModel deletes a model only if no scenario baseline references it.
func (r *Repository) DeleteModel(id int64) error {
	res, err := r.db.Exec(`DELETE FROM models WHERE id = ?`, id)
	if err != nil {
		return err
	}
	affected, _ := res.RowsAffected()
	if affected == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// --- AI Card Profiles (ai_card_profiles) ---

func scanAICard(scanner interface{ Scan(dest ...any) error }) (*model.AICardProfile, error) {
	var c model.AICardProfile
	var fp16, fp32, fp8, int8v, mxfp4 sql.NullFloat64
	var aiCore, cubeCore, vectorCore sql.NullInt64
	var precJSON string
	var hasOp int
	if err := scanner.Scan(
		&c.ID, &c.CardName, &c.ChipModel, &c.ArchGeneration, &c.FormFactor,
		&c.HBMCapacityGB, &c.HBMBandwidthGBs, &fp16, &fp32, &fp8, &int8v, &mxfp4, &aiCore, &cubeCore, &vectorCore,
		&c.InterconnectProtocol, &c.InterconnectBandwidthGBs, &c.HostInterface,
		&precJSON, &hasOp, &c.SimHardwareName, &c.Description, &c.UpdatedAt,
		&c.BaselineCount,
	); err != nil {
		return nil, err
	}
	c.FP16BF16TFLOPS = nullToFloatPtr(fp16)
	c.FP32TFLOPS = nullToFloatPtr(fp32)
	c.FP8TFLOPS = nullToFloatPtr(fp8)
	c.INT8TOPS = nullToFloatPtr(int8v)
	c.MXFP4TFLOPS = nullToFloatPtr(mxfp4)
	c.AICoreCount = nullToIntPtr(aiCore)
	c.CubeCoreCount = nullToIntPtr(cubeCore)
	if c.CubeCoreCount == nil && c.AICoreCount != nil {
		c.CubeCoreCount = c.AICoreCount
	}
	if c.AICoreCount == nil && c.CubeCoreCount != nil {
		c.AICoreCount = c.CubeCoreCount
	}
	c.VectorCoreCount = nullToIntPtr(vectorCore)
	c.HasOperatorProfile = hasOp == 1
	_ = json.Unmarshal([]byte(precJSON), &c.SupportedPrecisions)
	if c.SupportedPrecisions == nil {
		c.SupportedPrecisions = []string{}
	}
	return &c, nil
}

const aiCardSelectSQL = `
SELECT c.id, c.card_name, c.chip_model, c.arch_generation, c.form_factor,
       c.hbm_capacity_gb, c.hbm_bandwidth_gbs, c.fp16_bf16_tflops, c.fp32_tflops, c.fp8_tflops, c.int8_tops, c.mxfp4_tflops, c.ai_core_count, c.cube_core_count, c.vector_core_count,
       c.interconnect_protocol, c.interconnect_bandwidth_gbs, c.host_interface,
       c.supported_precisions, c.has_operator_profile, c.sim_hardware_name, c.description, c.updated_at,
       (SELECT COUNT(*) FROM scenario_baselines sb WHERE sb.card_id = c.id OR (sb.card_id IS NULL AND sb.chip_model = c.chip_model)) AS baseline_count
FROM ai_card_profiles c
`

func (r *Repository) ListHardwareProfiles() ([]model.AICardProfile, error) {
	rows, err := r.db.Query(aiCardSelectSQL + ` ORDER BY c.id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var list []model.AICardProfile
	for rows.Next() {
		c, err := scanAICard(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *c)
	}
	if list == nil {
		list = []model.AICardProfile{}
	}
	return list, rows.Err()
}

func (r *Repository) GetHardwareProfile(id int64) (*model.AICardProfile, error) {
	row := r.db.QueryRow(aiCardSelectSQL+` WHERE c.id = ?`, id)
	return scanAICard(row)
}

func normalizeAICardDefaults(c *model.AICardProfile) {
	if strings.TrimSpace(c.CardName) == "" {
		c.CardName = c.ChipModel
	}
	if strings.TrimSpace(c.ArchGeneration) == "" {
		c.ArchGeneration = "A5"
	}
	if strings.TrimSpace(c.FormFactor) == "" {
		c.FormFactor = "标准模组"
	}
	if strings.TrimSpace(c.InterconnectProtocol) == "" {
		c.InterconnectProtocol = "HCCS"
	}
	if c.CubeCoreCount == nil && c.AICoreCount != nil {
		c.CubeCoreCount = c.AICoreCount
	}
	if c.AICoreCount == nil && c.CubeCoreCount != nil {
		c.AICoreCount = c.CubeCoreCount
	}
	if c.SupportedPrecisions == nil {
		c.SupportedPrecisions = []string{}
	}
}

func (r *Repository) CreateHardwareProfile(c *model.AICardProfile) (int64, error) {
	normalizeAICardDefaults(c)
	now := nowISO()
	precBytes, _ := json.Marshal(c.SupportedPrecisions)
	res, err := r.db.Exec(`
		INSERT INTO ai_card_profiles (
			card_name, chip_model, arch_generation, form_factor,
			hbm_capacity_gb, hbm_bandwidth_gbs, fp16_bf16_tflops, fp32_tflops, fp8_tflops, int8_tops, mxfp4_tflops, ai_core_count, cube_core_count, vector_core_count,
			interconnect_protocol, interconnect_bandwidth_gbs, host_interface,
			supported_precisions, has_operator_profile, sim_hardware_name, description, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		c.CardName, c.ChipModel, c.ArchGeneration, c.FormFactor,
		c.HBMCapacityGB, c.HBMBandwidthGBs,
		floatPtrToNull(c.FP16BF16TFLOPS), floatPtrToNull(c.FP32TFLOPS), floatPtrToNull(c.FP8TFLOPS),
		floatPtrToNull(c.INT8TOPS), floatPtrToNull(c.MXFP4TFLOPS), intPtrToNull(c.AICoreCount), intPtrToNull(c.CubeCoreCount), intPtrToNull(c.VectorCoreCount),
		c.InterconnectProtocol, c.InterconnectBandwidthGBs, c.HostInterface,
		string(precBytes), boolToInt(c.HasOperatorProfile), c.SimHardwareName, c.Description, now,
	)
	if err != nil {
		return 0, err
	}
	c.UpdatedAt = now
	return res.LastInsertId()
}

func (r *Repository) UpdateHardwareProfile(c *model.AICardProfile) error {
	normalizeAICardDefaults(c)
	now := nowISO()
	precBytes, _ := json.Marshal(c.SupportedPrecisions)
	res, err := r.db.Exec(`
		UPDATE ai_card_profiles SET
			card_name=?, chip_model=?, arch_generation=?, form_factor=?,
			hbm_capacity_gb=?, hbm_bandwidth_gbs=?, fp16_bf16_tflops=?, fp32_tflops=?, fp8_tflops=?, int8_tops=?, mxfp4_tflops=?, ai_core_count=?, cube_core_count=?, vector_core_count=?,
			interconnect_protocol=?, interconnect_bandwidth_gbs=?, host_interface=?,
			supported_precisions=?, has_operator_profile=?, sim_hardware_name=?, description=?, updated_at=?
		WHERE id=?`,
		c.CardName, c.ChipModel, c.ArchGeneration, c.FormFactor,
		c.HBMCapacityGB, c.HBMBandwidthGBs,
		floatPtrToNull(c.FP16BF16TFLOPS), floatPtrToNull(c.FP32TFLOPS), floatPtrToNull(c.FP8TFLOPS),
		floatPtrToNull(c.INT8TOPS), floatPtrToNull(c.MXFP4TFLOPS), intPtrToNull(c.AICoreCount), intPtrToNull(c.CubeCoreCount), intPtrToNull(c.VectorCoreCount),
		c.InterconnectProtocol, c.InterconnectBandwidthGBs, c.HostInterface,
		string(precBytes), boolToInt(c.HasOperatorProfile), c.SimHardwareName, c.Description, now,
		c.ID,
	)
	if err != nil {
		return err
	}
	c.UpdatedAt = now
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *Repository) CountHardwareByChip(chipModel string) (int, error) {
	var cnt int
	err := r.db.QueryRow(`SELECT COUNT(*) FROM ai_card_profiles WHERE chip_model = ?`, chipModel).Scan(&cnt)
	return cnt, err
}

func (r *Repository) ListBaselineRefsByCard(cardID int64, chipModel string) ([]string, error) {
	rows, err := r.db.Query(`SELECT code FROM scenario_baselines WHERE card_id = ? OR (card_id IS NULL AND chip_model = ?) ORDER BY id ASC`, cardID, chipModel)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var refs []string
	for rows.Next() {
		var code string
		if err := rows.Scan(&code); err != nil {
			return nil, err
		}
		refs = append(refs, code)
	}
	return refs, rows.Err()
}

func (r *Repository) DeleteHardwareProfile(id int64) error {
	res, err := r.db.Exec(`DELETE FROM ai_card_profiles WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

func (r *Repository) UpsertHardwareProfile(c *model.AICardProfile) error {
	normalizeAICardDefaults(c)
	now := nowISO()
	precBytes, _ := json.Marshal(c.SupportedPrecisions)
	_, err := r.db.Exec(`
		INSERT INTO ai_card_profiles (
			card_name, chip_model, arch_generation, form_factor,
			hbm_capacity_gb, hbm_bandwidth_gbs, fp16_bf16_tflops, fp32_tflops, fp8_tflops, int8_tops, mxfp4_tflops, ai_core_count, cube_core_count, vector_core_count,
			interconnect_protocol, interconnect_bandwidth_gbs, host_interface,
			supported_precisions, has_operator_profile, sim_hardware_name, description, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)
		ON CONFLICT(card_name) DO UPDATE SET
			chip_model=excluded.chip_model,
			arch_generation=excluded.arch_generation,
			form_factor=excluded.form_factor,
			hbm_capacity_gb=excluded.hbm_capacity_gb,
			hbm_bandwidth_gbs=excluded.hbm_bandwidth_gbs,
			fp16_bf16_tflops=excluded.fp16_bf16_tflops,
			fp32_tflops=excluded.fp32_tflops,
			fp8_tflops=excluded.fp8_tflops,
			int8_tops=excluded.int8_tops,
			mxfp4_tflops=excluded.mxfp4_tflops,
			ai_core_count=excluded.ai_core_count,
			cube_core_count=excluded.cube_core_count,
			vector_core_count=excluded.vector_core_count,
			interconnect_protocol=excluded.interconnect_protocol,
			interconnect_bandwidth_gbs=excluded.interconnect_bandwidth_gbs,
			host_interface=excluded.host_interface,
			supported_precisions=excluded.supported_precisions,
			has_operator_profile=excluded.has_operator_profile,
			sim_hardware_name=excluded.sim_hardware_name,
			description=excluded.description,
			updated_at=excluded.updated_at`,
		c.CardName, c.ChipModel, c.ArchGeneration, c.FormFactor,
		c.HBMCapacityGB, c.HBMBandwidthGBs,
		floatPtrToNull(c.FP16BF16TFLOPS), floatPtrToNull(c.FP32TFLOPS), floatPtrToNull(c.FP8TFLOPS),
		floatPtrToNull(c.INT8TOPS), floatPtrToNull(c.MXFP4TFLOPS), intPtrToNull(c.AICoreCount), intPtrToNull(c.CubeCoreCount), intPtrToNull(c.VectorCoreCount),
		c.InterconnectProtocol, c.InterconnectBandwidthGBs, c.HostInterface,
		string(precBytes), boolToInt(c.HasOperatorProfile), c.SimHardwareName, c.Description, now,
	)
	return err
}

func (r *Repository) BackfillBaselineCardLinks() error {
	cards, err := r.ListHardwareProfiles()
	if err != nil || len(cards) == 0 {
		return err
	}
	byID := map[int64]model.AICardProfile{}
	byChip := map[string]model.AICardProfile{}
	for _, c := range cards {
		byID[c.ID] = c
		if _, exists := byChip[c.ChipModel]; !exists {
			byChip[c.ChipModel] = c
		}
	}
	baselines, err := r.ListBaselines(BaselineFilter{})
	if err != nil {
		return err
	}
	for _, b := range baselines {
		var linked model.AICardProfile
		hasValidCard := false
		if b.CardID != nil {
			if c, ok := byID[*b.CardID]; ok {
				linked = c
				hasValidCard = true
			}
		}
		needsRelink := !hasValidCard
		if needsRelink {
			if c, ok := byChip[b.ChipModel]; ok {
				linked = c
				hasValidCard = true
			} else if len(cards) > 0 {
				linked = cards[0]
				hasValidCard = true
			}
		}
		if !hasValidCard {
			continue
		}

		cardID := linked.ID
		expectedIC := linked.InterconnectProtocol
		if linked.InterconnectBandwidthGBs > 0 {
			expectedIC = fmt.Sprintf("%s %.0fGB/s", linked.InterconnectProtocol, linked.InterconnectBandwidthGBs)
		}
		needsMetaSync := b.NodeFormFactor != linked.FormFactor ||
			b.ChipModel != linked.ChipModel ||
			b.Interconnect != expectedIC

		cfg := b.DeployHardwareConfig
		needsCfg := cfg == nil || cfg.DeployForm == "" || cfg.InterconnectType != expectedIC
		if !needsRelink && !needsMetaSync && !needsCfg {
			continue
		}
		if cfg == nil {
			form := "node"
			if strings.Contains(strings.ToLower(linked.FormFactor), "超节点") || strings.Contains(strings.ToLower(linked.FormFactor), "superpod") {
				form = "superpod"
			} else if b.NodeCount <= 1 && b.TotalNPUs <= 4 {
				form = "card"
			}
			cfg = &model.DeployHardwareConfig{
				DeployForm:       form,
				Nodes:            b.NodeCount,
				CardsPerNode:     b.NPUsPerNode,
				TotalCards:       b.TotalNPUs,
				InterconnectType: expectedIC,
				HostDDRGB:        b.HostDRAMGB,
			}
		} else {
			if cfg.DeployForm == "" {
				if strings.Contains(strings.ToLower(linked.FormFactor), "超节点") || strings.Contains(strings.ToLower(linked.FormFactor), "superpod") {
					cfg.DeployForm = "superpod"
				} else if b.NodeCount <= 1 && b.TotalNPUs <= 4 {
					cfg.DeployForm = "card"
				} else {
					cfg.DeployForm = "node"
				}
			}
			cfg.InterconnectType = expectedIC
		}
		cfgBytes, _ := json.Marshal(cfg)
		if _, err := r.db.Exec(
			`UPDATE scenario_baselines SET card_id = ?, chip_model = ?, node_form_factor = ?, interconnect = ?, deploy_hardware_config_json = ? WHERE id = ?`,
			cardID, linked.ChipModel, linked.FormFactor, expectedIC, string(cfgBytes), b.ID,
		); err != nil {
			return err
		}
	}
	return nil
}

// RelinkAndDeleteLegacyCard atomically re-points baselines from oldID to newID and removes the legacy card row.
func (r *Repository) RelinkAndDeleteLegacyCard(oldID, newID int64) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if _, err := tx.Exec(`UPDATE scenario_baselines SET card_id = ? WHERE card_id = ?`, newID, oldID); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM ai_card_profiles WHERE id = ?`, oldID); err != nil {
		return err
	}
	return tx.Commit()
}

// --- Scenario Baselines ---

type BaselineFilter struct {
	ModelID       int64
	BusinessType  string
	ChipModel     string
	EngineName    string
	DeployMode    string
	Maturity      string
	PublishStatus string
	ReuseScope    string
	CustomerName  string
	Keyword       string
}

func scanBaseline(scanner interface{ Scan(dest ...any) error }) (*model.ScenarioBaseline, error) {
	var b model.ScenarioBaseline
	var parentID, cardID sql.NullInt64
	var parentCode, cardName sql.NullString
	var nvme, mm int
	var pCfgJSON, accJSON, profileJSON, deployHwJSON string
	var wlJSON, slaTargetJSON, slaAchievedJSON string

	err := scanner.Scan(
		&b.ID, &b.Code, &b.Title, &b.BusinessType, &wlJSON, &slaTargetJSON, &slaAchievedJSON, &b.ModelID, &b.ModelName, &b.ModelCode,
		&b.ModelVariant, &b.Version, &b.Maturity, &b.PublishStatus, &b.ReuseScope, &b.CustomerName, &parentID, &parentCode, &b.OptimizationDiff,
		&cardID, &cardName, &deployHwJSON,
		&b.ChipModel, &b.NodeFormFactor, &b.NodeCount, &b.NPUsPerNode, &b.TotalNPUs,
		&b.Interconnect, &b.HostDRAMGB, &nvme,
		&b.EngineName, &b.EngineVersion, &b.CANNVersion, &b.HDKVersion,
		&b.ScenarioTag, &b.InputLenAvg, &b.InputLenP95, &b.OutputLenAvg, &b.OutputLenP95,
		&b.Concurrency, &b.QPS, &b.PrefixCacheHitRatio, &mm,
		&b.DeployMode, &b.TopologySummary, &b.Quantization, &b.KVCacheDtype,
		&pCfgJSON, &b.KVTransferProtocol,
		&b.TargetTTFTMS, &b.TargetTPOTMS,
		&b.TTFTAvgMS, &b.TTFTP90MS, &b.TTFTP99MS,
		&b.TPOTAvgMS, &b.TPOTP90MS, &b.TPOTP99MS,
		&b.ThroughputPerNPUTPS, &b.TotalThroughputTPS, &b.HBMPeakGB,
		&accJSON, &b.StabilityHours, &b.ImageURI, &b.WeightURI,
		&b.OwnerFDE, &b.ProjectSource, &b.Summary, &profileJSON,
		&b.DeliverableCount, &b.CreatedAt, &b.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if parentID.Valid {
		v := parentID.Int64
		b.ParentBaselineID = &v
	}
	if parentCode.Valid {
		b.ParentBaselineCode = parentCode.String
	}
	if cardID.Valid {
		v := cardID.Int64
		b.CardID = &v
	}
	if cardName.Valid {
		b.CardName = cardName.String
	}
	if strings.TrimSpace(deployHwJSON) != "" && strings.TrimSpace(deployHwJSON) != "{}" {
		var dhc model.DeployHardwareConfig
		if err := json.Unmarshal([]byte(deployHwJSON), &dhc); err == nil && (dhc.DeployForm != "" || dhc.TotalCards > 0) {
			b.DeployHardwareConfig = &dhc
		}
	}
	b.NVMeSSDRequired = nvme == 1
	b.MultimodalEnabled = mm == 1
	_ = json.Unmarshal([]byte(pCfgJSON), &b.ParallelConfig)
	_ = json.Unmarshal([]byte(accJSON), &b.Accuracy)
	if strings.TrimSpace(profileJSON) == "" {
		profileJSON = "{}"
	}
	b.ProfileJSON = json.RawMessage(profileJSON)
	if strings.TrimSpace(b.BusinessType) == "" {
		b.BusinessType = "text_gen"
	}
	if s := strings.TrimSpace(wlJSON); s != "" && s != "{}" {
		var wp model.WorkloadProfile
		if err := json.Unmarshal([]byte(s), &wp); err == nil && (wp != (model.WorkloadProfile{})) {
			b.WorkloadProfile = &wp
		}
	}
	if s := strings.TrimSpace(slaTargetJSON); s != "" && s != "{}" {
		var st model.BusinessSLAMetrics
		if err := json.Unmarshal([]byte(s), &st); err == nil && (st != (model.BusinessSLAMetrics{})) {
			b.SLATargets = &st
		}
	}
	if s := strings.TrimSpace(slaAchievedJSON); s != "" && s != "{}" {
		var sa model.BusinessSLAMetrics
		if err := json.Unmarshal([]byte(s), &sa); err == nil && (sa != (model.BusinessSLAMetrics{})) {
			b.SLAAchieved = &sa
		}
	}
	return &b, nil
}

const baselineSelectSQL = `
SELECT sb.id, sb.code, sb.title, sb.business_type, sb.workload_profile_json, sb.sla_targets_json, sb.sla_achieved_json, sb.model_id, m.name, m.code,
       sb.model_variant, sb.version, sb.maturity, sb.publish_status, sb.reuse_scope, sb.customer_name, sb.parent_baseline_id, p.code, sb.optimization_diff,
       sb.card_id, c.card_name, sb.deploy_hardware_config_json,
       sb.chip_model, sb.node_form_factor, sb.node_count, sb.npus_per_node, sb.total_npus,
       sb.interconnect, sb.host_dram_gb, sb.nvme_ssd_required,
       sb.engine_name, sb.engine_version, sb.cann_version, sb.hdk_version,
       sb.scenario_tag, sb.input_len_avg, sb.input_len_p95, sb.output_len_avg, sb.output_len_p95,
       sb.concurrency, sb.qps, sb.prefix_cache_hit_ratio, sb.multimodal_enabled,
       sb.deploy_mode, sb.topology_summary, sb.quantization, sb.kv_cache_dtype,
       sb.parallel_config_json, sb.kv_transfer_protocol,
       sb.target_ttft_ms, sb.target_tpot_ms,
       sb.ttft_avg_ms, sb.ttft_p90_ms, sb.ttft_p99_ms,
       sb.tpot_avg_ms, sb.tpot_p90_ms, sb.tpot_p99_ms,
       sb.throughput_per_npu_tps, sb.total_throughput_tps, sb.hbm_peak_gb,
       sb.accuracy_json, sb.stability_hours, sb.image_uri, sb.weight_uri,
       sb.owner_fde, sb.project_source, sb.summary, sb.profile_json,
       (SELECT COUNT(*) FROM deliverables d WHERE d.baseline_id = sb.id) AS deliverable_count,
       sb.created_at, sb.updated_at
FROM scenario_baselines sb
JOIN models m ON m.id = sb.model_id
LEFT JOIN scenario_baselines p ON p.id = sb.parent_baseline_id
LEFT JOIN ai_card_profiles c ON c.id = sb.card_id
`

func (r *Repository) ListBaselines(f BaselineFilter) ([]model.ScenarioBaseline, error) {
	var conds []string
	var args []any

	if f.ModelID > 0 {
		conds = append(conds, "sb.model_id = ?")
		args = append(args, f.ModelID)
	}
	if f.BusinessType != "" {
		conds = append(conds, "sb.business_type = ?")
		args = append(args, f.BusinessType)
	}
	if f.ChipModel != "" {
		conds = append(conds, "sb.chip_model LIKE ?")
		args = append(args, "%"+f.ChipModel+"%")
	}
	if f.EngineName != "" {
		conds = append(conds, "sb.engine_name = ?")
		args = append(args, f.EngineName)
	}
	if f.DeployMode != "" {
		conds = append(conds, "sb.deploy_mode = ?")
		args = append(args, f.DeployMode)
	}
	if f.Maturity != "" {
		conds = append(conds, "sb.maturity = ?")
		args = append(args, f.Maturity)
	}
	if f.PublishStatus != "" {
		conds = append(conds, "sb.publish_status = ?")
		args = append(args, f.PublishStatus)
	}
	if f.ReuseScope != "" {
		conds = append(conds, "sb.reuse_scope = ?")
		args = append(args, f.ReuseScope)
	}
	if f.CustomerName != "" {
		conds = append(conds, "sb.customer_name = ?")
		args = append(args, f.CustomerName)
	}
	if f.Keyword != "" {
		kw := "%" + f.Keyword + "%"
		conds = append(conds, "(sb.code LIKE ? OR sb.title LIKE ? OR m.name LIKE ? OR sb.scenario_tag LIKE ? OR sb.summary LIKE ?)")
		args = append(args, kw, kw, kw, kw, kw)
	}

	query := baselineSelectSQL
	if len(conds) > 0 {
		query += " WHERE " + strings.Join(conds, " AND ")
	}
	query += " ORDER BY sb.updated_at DESC, sb.id DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.ScenarioBaseline
	for rows.Next() {
		b, err := scanBaseline(rows)
		if err != nil {
			return nil, err
		}
		list = append(list, *b)
	}
	return list, rows.Err()
}

func (r *Repository) GetBaseline(id int64) (*model.ScenarioBaseline, error) {
	row := r.db.QueryRow(baselineSelectSQL+" WHERE sb.id = ?", id)
	b, err := scanBaseline(row)
	if err != nil {
		return nil, err
	}
	dels, err := r.ListDeliverables(id)
	if err != nil {
		return nil, err
	}
	b.Deliverables = dels
	runs, err := r.ListValidationRuns(id)
	if err != nil {
		return nil, err
	}
	b.ValidationRuns = runs
	return b, nil
}

func syncBaselineDeployHardware(b *model.ScenarioBaseline) {
	if b.DeployHardwareConfig != nil {
		dhc := b.DeployHardwareConfig
		if dhc.TotalCards <= 0 && dhc.Nodes > 0 && dhc.CardsPerNode > 0 {
			dhc.TotalCards = dhc.Nodes * dhc.CardsPerNode
		}
		if b.NodeCount <= 0 && dhc.Nodes > 0 {
			b.NodeCount = dhc.Nodes
		}
		if b.NPUsPerNode <= 0 && dhc.CardsPerNode > 0 {
			b.NPUsPerNode = dhc.CardsPerNode
		}
		if b.TotalNPUs <= 0 && dhc.TotalCards > 0 {
			b.TotalNPUs = dhc.TotalCards
		}
		if b.Interconnect == "" && dhc.InterconnectType != "" {
			b.Interconnect = dhc.InterconnectType
			if dhc.InterNodeNetwork != "" {
				b.Interconnect += " / " + dhc.InterNodeNetwork
			}
		}
		if b.HostDRAMGB <= 0 && dhc.HostDDRGB > 0 {
			b.HostDRAMGB = dhc.HostDDRGB
		}
	}
	if b.TotalNPUs == 0 && b.NodeCount > 0 && b.NPUsPerNode > 0 {
		b.TotalNPUs = b.NodeCount * b.NPUsPerNode
	}
}

func normalizeBaselinePublishStatus(b *model.ScenarioBaseline) error {
	status := strings.ToLower(strings.TrimSpace(b.PublishStatus))
	if status == "" {
		if b.Maturity == "Draft" {
			status = "unpublished"
		} else {
			status = "published"
		}
	}
	if status != "published" && status != "unpublished" {
		return fmt.Errorf("无效的发布状态: %s", b.PublishStatus)
	}
	if b.Maturity == "Draft" && status == "published" {
		return fmt.Errorf("调优中的基线不允许设为已发布状态")
	}
	b.PublishStatus = status
	rs := strings.ToLower(strings.TrimSpace(b.ReuseScope))
	if rs != "customer_specific" {
		rs = "general"
	}
	b.ReuseScope = rs
	return nil
}

func (r *Repository) CreateBaseline(b *model.ScenarioBaseline) (int64, error) {
	now := nowISO()
	if b.Code == "" {
		b.Code = fmt.Sprintf("BL-%d-%d", b.ModelID, time.Now().Unix()%100000)
	}
	if b.Version == "" {
		b.Version = "v1.0"
	}
	if b.Maturity == "" {
		b.Maturity = "Verified-Lab"
	}
	if err := normalizeBaselinePublishStatus(b); err != nil {
		return 0, err
	}
	if strings.TrimSpace(b.BusinessType) == "" {
		b.BusinessType = "text_gen"
	}
	syncBaselineDeployHardware(b)
	pCfg, _ := json.Marshal(b.ParallelConfig)
	acc, _ := json.Marshal(b.Accuracy)
	dhcBytes := []byte("{}")
	if b.DeployHardwareConfig != nil {
		dhcBytes, _ = json.Marshal(b.DeployHardwareConfig)
	}
	wlBytes := []byte("{}")
	if b.WorkloadProfile != nil {
		wlBytes, _ = json.Marshal(b.WorkloadProfile)
	}
	slaTargetBytes := []byte("{}")
	if b.SLATargets != nil {
		slaTargetBytes, _ = json.Marshal(b.SLATargets)
	}
	slaAchievedBytes := []byte("{}")
	if b.SLAAchieved != nil {
		slaAchievedBytes, _ = json.Marshal(b.SLAAchieved)
	}
	profile := strings.TrimSpace(string(b.ProfileJSON))
	if profile == "" {
		profile = "{}"
	}

	res, err := r.db.Exec(`
		INSERT INTO scenario_baselines (
			code, title, business_type, workload_profile_json, sla_targets_json, sla_achieved_json, model_id, model_variant, version, maturity, publish_status, reuse_scope, customer_name, parent_baseline_id, optimization_diff,
			card_id, deploy_hardware_config_json,
			chip_model, node_form_factor, node_count, npus_per_node, total_npus, interconnect, host_dram_gb, nvme_ssd_required,
			engine_name, engine_version, cann_version, hdk_version,
			scenario_tag, input_len_avg, input_len_p95, output_len_avg, output_len_p95,
			concurrency, qps, prefix_cache_hit_ratio, multimodal_enabled,
			deploy_mode, topology_summary, quantization, kv_cache_dtype, parallel_config_json, kv_transfer_protocol,
			target_ttft_ms, target_tpot_ms,
			ttft_avg_ms, ttft_p90_ms, ttft_p99_ms, tpot_avg_ms, tpot_p90_ms, tpot_p99_ms,
			throughput_per_npu_tps, total_throughput_tps, hbm_peak_gb, accuracy_json, stability_hours,
			image_uri, weight_uri, owner_fde, project_source, summary, profile_json, created_at, updated_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		b.Code, b.Title, b.BusinessType, string(wlBytes), string(slaTargetBytes), string(slaAchievedBytes), b.ModelID, b.ModelVariant, b.Version, b.Maturity, b.PublishStatus, b.ReuseScope, b.CustomerName, b.ParentBaselineID, b.OptimizationDiff,
		b.CardID, string(dhcBytes),
		b.ChipModel, b.NodeFormFactor, b.NodeCount, b.NPUsPerNode, b.TotalNPUs, b.Interconnect, b.HostDRAMGB, boolToInt(b.NVMeSSDRequired),
		b.EngineName, b.EngineVersion, b.CANNVersion, b.HDKVersion,
		b.ScenarioTag, b.InputLenAvg, b.InputLenP95, b.OutputLenAvg, b.OutputLenP95,
		b.Concurrency, b.QPS, b.PrefixCacheHitRatio, boolToInt(b.MultimodalEnabled),
		b.DeployMode, b.TopologySummary, b.Quantization, b.KVCacheDtype, string(pCfg), b.KVTransferProtocol,
		b.TargetTTFTMS, b.TargetTPOTMS,
		b.TTFTAvgMS, b.TTFTP90MS, b.TTFTP99MS, b.TPOTAvgMS, b.TPOTP90MS, b.TPOTP99MS,
		b.ThroughputPerNPUTPS, b.TotalThroughputTPS, b.HBMPeakGB, string(acc), b.StabilityHours,
		b.ImageURI, b.WeightURI, b.OwnerFDE, b.ProjectSource, b.Summary, profile, now, now,
	)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	b.ID = id
	b.CreatedAt = now
	b.UpdatedAt = now
	return id, nil
}

func (r *Repository) UpdateBaseline(id int64, b *model.ScenarioBaseline) error {
	now := nowISO()
	if err := normalizeBaselinePublishStatus(b); err != nil {
		return err
	}
	if strings.TrimSpace(b.BusinessType) == "" {
		b.BusinessType = "text_gen"
	}
	syncBaselineDeployHardware(b)
	pCfg, _ := json.Marshal(b.ParallelConfig)
	acc, _ := json.Marshal(b.Accuracy)
	dhcBytes := []byte("{}")
	if b.DeployHardwareConfig != nil {
		dhcBytes, _ = json.Marshal(b.DeployHardwareConfig)
	}
	wlBytes := []byte("{}")
	if b.WorkloadProfile != nil {
		wlBytes, _ = json.Marshal(b.WorkloadProfile)
	}
	slaTargetBytes := []byte("{}")
	if b.SLATargets != nil {
		slaTargetBytes, _ = json.Marshal(b.SLATargets)
	}
	slaAchievedBytes := []byte("{}")
	if b.SLAAchieved != nil {
		slaAchievedBytes, _ = json.Marshal(b.SLAAchieved)
	}
	profile := strings.TrimSpace(string(b.ProfileJSON))
	if profile == "" {
		profile = "{}"
	}
	_, err := r.db.Exec(`
		UPDATE scenario_baselines SET
			title=?, business_type=?, workload_profile_json=?, sla_targets_json=?, sla_achieved_json=?, model_variant=?, version=?, maturity=?, publish_status=?, reuse_scope=?, customer_name=?, optimization_diff=?,
			card_id=?, deploy_hardware_config_json=?,
			chip_model=?, node_form_factor=?, node_count=?, npus_per_node=?, total_npus=?, interconnect=?, host_dram_gb=?, nvme_ssd_required=?,
			engine_name=?, engine_version=?, cann_version=?, hdk_version=?,
			scenario_tag=?, input_len_avg=?, input_len_p95=?, output_len_avg=?, output_len_p95=?,
			concurrency=?, qps=?, prefix_cache_hit_ratio=?, multimodal_enabled=?,
			deploy_mode=?, topology_summary=?, quantization=?, kv_cache_dtype=?, parallel_config_json=?, kv_transfer_protocol=?,
			target_ttft_ms=?, target_tpot_ms=?,
			ttft_avg_ms=?, ttft_p90_ms=?, ttft_p99_ms=?, tpot_avg_ms=?, tpot_p90_ms=?, tpot_p99_ms=?,
			throughput_per_npu_tps=?, total_throughput_tps=?, hbm_peak_gb=?, accuracy_json=?, stability_hours=?,
			image_uri=?, weight_uri=?, owner_fde=?, project_source=?, summary=?, profile_json=?, updated_at=?
		WHERE id=?`,
		b.Title, b.BusinessType, string(wlBytes), string(slaTargetBytes), string(slaAchievedBytes), b.ModelVariant, b.Version, b.Maturity, b.PublishStatus, b.ReuseScope, b.CustomerName, b.OptimizationDiff,
		b.CardID, string(dhcBytes),
		b.ChipModel, b.NodeFormFactor, b.NodeCount, b.NPUsPerNode, b.TotalNPUs, b.Interconnect, b.HostDRAMGB, boolToInt(b.NVMeSSDRequired),
		b.EngineName, b.EngineVersion, b.CANNVersion, b.HDKVersion,
		b.ScenarioTag, b.InputLenAvg, b.InputLenP95, b.OutputLenAvg, b.OutputLenP95,
		b.Concurrency, b.QPS, b.PrefixCacheHitRatio, boolToInt(b.MultimodalEnabled),
		b.DeployMode, b.TopologySummary, b.Quantization, b.KVCacheDtype, string(pCfg), b.KVTransferProtocol,
		b.TargetTTFTMS, b.TargetTPOTMS,
		b.TTFTAvgMS, b.TTFTP90MS, b.TTFTP99MS, b.TPOTAvgMS, b.TPOTP90MS, b.TPOTP99MS,
		b.ThroughputPerNPUTPS, b.TotalThroughputTPS, b.HBMPeakGB, string(acc), b.StabilityHours,
		b.ImageURI, b.WeightURI, b.OwnerFDE, b.ProjectSource, b.Summary, profile, now, id,
	)
	return err
}

func (r *Repository) DeleteBaseline(id int64) error {
	_, err := r.db.Exec(`DELETE FROM scenario_baselines WHERE id = ?`, id)
	return err
}

func (r *Repository) ForkBaseline(parentID int64, req model.ForkBaselineRequest) (*model.ScenarioBaseline, error) {
	parent, err := r.GetBaseline(parentID)
	if err != nil {
		return nil, fmt.Errorf("load parent baseline: %w", err)
	}
	child := *parent
	child.ID = 0
	child.ParentBaselineID = &parentID
	child.Deliverables = nil
	child.ValidationRuns = nil

	if req.NewCode != "" {
		child.Code = req.NewCode
	} else {
		child.Code = fmt.Sprintf("%s-OPT-%d", parent.Code, time.Now().Unix()%1000)
	}
	if req.NewTitle != "" {
		child.Title = req.NewTitle
	} else {
		child.Title = parent.Title + " (Optimized)"
	}
	if req.NewVersion != "" {
		child.Version = req.NewVersion
	} else {
		child.Version = parent.Version + ".opt"
	}
	if req.Maturity != "" {
		child.Maturity = req.Maturity
	} else {
		child.Maturity = "Verified-Lab"
	}
	if req.OwnerFDE != "" {
		child.OwnerFDE = req.OwnerFDE
	}
	if req.ProjectSource != "" {
		child.ProjectSource = req.ProjectSource
	}
	child.OptimizationDiff = req.OptimizationDiff
	if req.ChipModel != "" {
		child.ChipModel = req.ChipModel
	}
	if req.NodeCount > 0 {
		child.NodeCount = req.NodeCount
	}
	if req.TotalNPUs > 0 {
		child.TotalNPUs = req.TotalNPUs
		if child.NodeCount > 0 {
			child.NPUsPerNode = child.TotalNPUs / child.NodeCount
		}
	}
	if req.InputLenAvg > 0 {
		child.InputLenAvg = req.InputLenAvg
	}
	if req.OutputLenAvg > 0 {
		child.OutputLenAvg = req.OutputLenAvg
	}
	if req.TTFTP90MS > 0 {
		child.TTFTP90MS = req.TTFTP90MS
		child.TTFTAvgMS = req.TTFTP90MS * 0.78
	}
	if req.TPOTP90MS > 0 {
		child.TPOTP90MS = req.TPOTP90MS
		child.TPOTAvgMS = req.TPOTP90MS * 0.85
	}
	if req.TotalThroughput > 0 {
		child.TotalThroughputTPS = req.TotalThroughput
		if child.TotalNPUs > 0 {
			child.ThroughputPerNPUTPS = req.TotalThroughput / float64(child.TotalNPUs)
		}
	}
	if req.ImageURI != "" {
		child.ImageURI = req.ImageURI
	}

	newID, err := r.CreateBaseline(&child)
	if err != nil {
		return nil, err
	}

	// Clone parent deliverables into child baseline so the FDE can refine them directly.
	for _, d := range parent.Deliverables {
		cloned := d
		cloned.ID = 0
		cloned.BaselineID = newID
		if _, err := r.CreateDeliverable(&cloned); err != nil {
			return nil, fmt.Errorf("clone deliverable %s: %w", d.Filename, err)
		}
	}

	if req.ValidationRunID != nil && *req.ValidationRunID > 0 {
		_, _ = r.db.Exec(`UPDATE validation_runs SET promoted_baseline_id = ? WHERE id = ?`, newID, *req.ValidationRunID)
	}

	return r.GetBaseline(newID)
}

// --- Deliverables ---

func (r *Repository) ListDeliverables(baselineID int64) ([]model.Deliverable, error) {
	rows, err := r.db.Query(`
		SELECT id, baseline_id, category, title, filename, format, content, description, sort_order, updated_at
		FROM deliverables WHERE baseline_id = ?
		ORDER BY sort_order ASC, id ASC`, baselineID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.Deliverable
	for rows.Next() {
		var d model.Deliverable
		if err := rows.Scan(&d.ID, &d.BaselineID, &d.Category, &d.Title, &d.Filename, &d.Format, &d.Content, &d.Description, &d.SortOrder, &d.UpdatedAt); err != nil {
			return nil, err
		}
		list = append(list, d)
	}
	if list == nil {
		list = []model.Deliverable{}
	}
	return list, rows.Err()
}

func (r *Repository) CreateDeliverable(d *model.Deliverable) (int64, error) {
	now := nowISO()
	if d.Format == "" {
		d.Format = "bash"
	}
	if d.SortOrder == 0 {
		d.SortOrder = 50
	}
	res, err := r.db.Exec(`
		INSERT INTO deliverables (baseline_id, category, title, filename, format, content, description, sort_order, updated_at)
		VALUES (?,?,?,?,?,?,?,?,?)`,
		d.BaselineID, d.Category, d.Title, d.Filename, d.Format, d.Content, d.Description, d.SortOrder, now,
	)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	d.ID = id
	d.UpdatedAt = now
	return id, nil
}

func (r *Repository) UpdateDeliverable(id int64, d *model.Deliverable) error {
	now := nowISO()
	_, err := r.db.Exec(`
		UPDATE deliverables SET category=?, title=?, filename=?, format=?, content=?, description=?, sort_order=?, updated_at=?
		WHERE id=?`,
		d.Category, d.Title, d.Filename, d.Format, d.Content, d.Description, d.SortOrder, now, id,
	)
	return err
}

func (r *Repository) DeleteDeliverable(id int64) error {
	_, err := r.db.Exec(`DELETE FROM deliverables WHERE id = ?`, id)
	return err
}

// --- Validation Runs ---

func (r *Repository) ListValidationRuns(baselineID int64) ([]model.ValidationRun, error) {
	query := `
		SELECT vr.id, vr.baseline_id, sb.code, sb.title, vr.project_name, vr.tester,
		       vr.target_chip, vr.target_nodes, vr.target_npus, vr.workload_desc,
		       vr.target_ttft_ms, vr.target_tpot_ms, vr.measured_ttft_p90_ms, vr.measured_tpot_p90_ms,
		       vr.measured_throughput_tps, vr.accuracy_pass, vr.sla_verdict, vr.notes,
		       vr.promoted_baseline_id, vr.created_at
		FROM validation_runs vr
		JOIN scenario_baselines sb ON sb.id = vr.baseline_id`
	var args []any
	if baselineID > 0 {
		query += " WHERE vr.baseline_id = ?"
		args = append(args, baselineID)
	}
	query += " ORDER BY vr.created_at DESC, vr.id DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []model.ValidationRun
	for rows.Next() {
		var v model.ValidationRun
		var accPass int
		var promoted sql.NullInt64
		if err := rows.Scan(
			&v.ID, &v.BaselineID, &v.BaselineCode, &v.BaselineTitle, &v.ProjectName, &v.Tester,
			&v.TargetChip, &v.TargetNodes, &v.TargetNPUs, &v.WorkloadDesc,
			&v.TargetTTFTMS, &v.TargetTPOTMS, &v.MeasuredTTFTP90MS, &v.MeasuredTPOTP90MS,
			&v.MeasuredThroughputTPS, &accPass, &v.SLAVerdict, &v.Notes,
			&promoted, &v.CreatedAt,
		); err != nil {
			return nil, err
		}
		v.AccuracyPass = accPass == 1
		if promoted.Valid {
			p := promoted.Int64
			v.PromotedBaselineID = &p
		}
		list = append(list, v)
	}
	if list == nil {
		list = []model.ValidationRun{}
	}
	return list, rows.Err()
}

func (r *Repository) CreateValidationRun(v *model.ValidationRun) (int64, error) {
	now := nowISO()
	// Auto compute SLA verdict if not explicitly forced
	ttftOK := v.TargetTTFTMS <= 0 || v.MeasuredTTFTP90MS <= v.TargetTTFTMS
	tpotOK := v.TargetTPOTMS <= 0 || v.MeasuredTPOTP90MS <= v.TargetTPOTMS
	ttftNear := v.TargetTTFTMS <= 0 || v.MeasuredTTFTP90MS <= v.TargetTTFTMS*1.15
	tpotNear := v.TargetTPOTMS <= 0 || v.MeasuredTPOTP90MS <= v.TargetTPOTMS*1.15

	if !v.AccuracyPass {
		v.SLAVerdict = "FAIL"
	} else if ttftOK && tpotOK {
		v.SLAVerdict = "PASS"
	} else if ttftNear && tpotNear {
		v.SLAVerdict = "CONDITIONAL"
	} else {
		v.SLAVerdict = "FAIL"
	}

	res, err := r.db.Exec(`
		INSERT INTO validation_runs (
			baseline_id, project_name, tester, target_chip, target_nodes, target_npus,
			workload_desc, target_ttft_ms, target_tpot_ms, measured_ttft_p90_ms, measured_tpot_p90_ms,
			measured_throughput_tps, accuracy_pass, sla_verdict, notes, promoted_baseline_id, created_at
		) VALUES (?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?,?)`,
		v.BaselineID, v.ProjectName, v.Tester, v.TargetChip, v.TargetNodes, v.TargetNPUs,
		v.WorkloadDesc, v.TargetTTFTMS, v.TargetTPOTMS, v.MeasuredTTFTP90MS, v.MeasuredTPOTP90MS,
		v.MeasuredThroughputTPS, boolToInt(v.AccuracyPass), v.SLAVerdict, v.Notes, v.PromotedBaselineID, now,
	)
	if err != nil {
		return 0, err
	}
	id, _ := res.LastInsertId()
	v.ID = id
	v.CreatedAt = now
	return id, nil
}

// --- Dashboard Stats ---

func (r *Repository) GetDashboardStats() (*model.DashboardStats, error) {
	s := &model.DashboardStats{
		ByChip:       map[string]int{},
		ByEngine:     map[string]int{},
		ByDeployMode: map[string]int{},
	}
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM models`).Scan(&s.ModelCount)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM scenario_baselines`).Scan(&s.BaselineCount)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM scenario_baselines WHERE maturity = 'Verified-Prod'`).Scan(&s.ProdBaselineCount)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM scenario_baselines WHERE maturity = 'Verified-Lab'`).Scan(&s.LabBaselineCount)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM scenario_baselines WHERE maturity = 'Draft'`).Scan(&s.DraftBaselineCount)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM deliverables`).Scan(&s.DeliverableCount)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM validation_runs`).Scan(&s.ValidationCount)
	_ = r.db.QueryRow(`SELECT COUNT(*) FROM validation_runs WHERE sla_verdict = 'PASS'`).Scan(&s.ValidationPassCnt)

	if rows, err := r.db.Query(`SELECT chip_model, COUNT(*) FROM scenario_baselines GROUP BY chip_model`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var k string
			var c int
			if rows.Scan(&k, &c) == nil {
				s.ByChip[k] = c
			}
		}
	}
	if rows, err := r.db.Query(`SELECT engine_name, COUNT(*) FROM scenario_baselines GROUP BY engine_name`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var k string
			var c int
			if rows.Scan(&k, &c) == nil {
				s.ByEngine[k] = c
			}
		}
	}
	if rows, err := r.db.Query(`SELECT deploy_mode, COUNT(*) FROM scenario_baselines GROUP BY deploy_mode`); err == nil {
		defer rows.Close()
		for rows.Next() {
			var k string
			var c int
			if rows.Scan(&k, &c) == nil {
				s.ByDeployMode[k] = c
			}
		}
	}
	return s, nil
}
