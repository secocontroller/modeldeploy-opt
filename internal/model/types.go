package model

import "encoding/json"

// ModelVariant describes a quantized, weight-dated, or parameter-size variant of a model with archive links.
type ModelVariant struct {
	Name              string   `json:"name"`
	ParamSpec         string   `json:"param_spec,omitempty"`
	Checkpoint        string   `json:"checkpoint"`
	QuantFormat       string   `json:"quant_format"`
	ArchiveURL        string   `json:"archive_url,omitempty"`
	InternalMirrorURL string   `json:"internal_mirror_url,omitempty"`
	Checksum          string   `json:"checksum,omitempty"`
	DiskGB            float64  `json:"disk_gb"`
	MinVRAMGB         float64  `json:"min_vram_gb"`
	RecommendedChips  []string `json:"recommended_chips"`
	Notes             string   `json:"notes"`
}

// ModelSpec represents comprehensive commercial metadata of an LLM/VLM model.
type ModelSpec struct {
	ID                   int64          `json:"id"`
	Code                 string         `json:"code"`
	Name                 string         `json:"name"`
	Family               string         `json:"family"`
	Vendor               string         `json:"vendor,omitempty"`
	RepoID               string         `json:"repo_id"`
	TaskType             string         `json:"task_type"`
	ArchType             string         `json:"arch_type"`
	Modalities           []string       `json:"modalities"`
	TotalParamsB         float64        `json:"total_params_b"`
	ActiveParamsB        float64        `json:"active_params_b"`
	PrefillActiveParamsB float64        `json:"prefill_active_params_b"`
	NumLayers            int            `json:"num_layers"`
	HiddenSize           int            `json:"hidden_size"`
	AttentionType        string         `json:"attention_type"`
	MaxContextLen        int            `json:"max_context_len"`
	NumExperts           int            `json:"num_experts"`
	ActiveExperts        int            `json:"active_experts"`
	KVBytesPerToken      int            `json:"kv_bytes_per_token"`
	HasVisionTower       bool           `json:"has_vision_tower"`
	HasEngramMemory      bool           `json:"has_engram_memory"`
	EngramSizeGB         float64        `json:"engram_size_gb"`
	SimulationSupported  bool           `json:"simulation_supported"`
	SpecDecodeMethod     string         `json:"spec_decode_method"`
	TokenizerMode        string         `json:"tokenizer_mode"`
	ReasoningParser      string         `json:"reasoning_parser"`
	ToolCallParser       string         `json:"tool_call_parser"`
	Variants             []ModelVariant `json:"variants"`
	ArchitectureNotes    string         `json:"architecture_notes"`
	BaselineCount        int            `json:"baseline_count,omitempty"`
	CreatedAt            string         `json:"created_at"`
	UpdatedAt            string         `json:"updated_at"`
}

// AICardProfile describes a single Ascend NPU device specification.
// All compute fields use Dense theoretical peak (TFLOPS / TOPS); unsupported precisions are nil (JSON null).
type AICardProfile struct {
	ID int64 `json:"id"`
	// 1. 基本信息
	CardName       string `json:"card_name"`
	ChipModel      string `json:"chip_model"`
	ArchGeneration string `json:"arch_generation"` // Ascend A5 / Ascend A3 / Ascend A2 / Ascend 310
	FormFactor     string `json:"form_factor"`     // OAM模组 / PCIe标卡 / 板载模组

	// 2. 计算与显存（Dense 理论峰值；不支持某精度时为 nil -> JSON null）
	HBMCapacityGB   float64  `json:"hbm_capacity_gb"`
	HBMBandwidthGBs float64  `json:"hbm_bandwidth_gbs"`
	FP16BF16TFLOPS  *float64 `json:"fp16_bf16_tflops"`
	FP32TFLOPS      *float64 `json:"fp32_tflops"`
	FP8TFLOPS       *float64 `json:"fp8_tflops"`
	INT8TOPS        *float64 `json:"int8_tops"`
	MXFP4TFLOPS     *float64 `json:"mxfp4_tflops"`
	AICoreCount     *int     `json:"ai_core_count"`
	CubeCoreCount   *int     `json:"cube_core_count"`
	VectorCoreCount *int     `json:"vector_core_count"`

	// 3. 互联与接口
	InterconnectProtocol     string  `json:"interconnect_protocol"`      // UB / HCCS / 仅PCIe
	InterconnectBandwidthGBs float64 `json:"interconnect_bandwidth_gbs"` // 单卡双向互联带宽 (GB/s)
	HostInterface            string  `json:"host_interface"`             // PCIe Gen5 x16 (64GB/s) / PCIe Gen4 x16 (32GB/s) / ...

	// 4. 仿真适配
	SupportedPrecisions []string `json:"supported_precisions"`
	HasOperatorProfile  bool     `json:"has_operator_profile"`
	SimHardwareName     string   `json:"sim_hardware_name"`
	Description         string   `json:"description"`
	UpdatedAt           string   `json:"updated_at"`

	// Derived metadata
	BaselineCount int `json:"baseline_count,omitempty"`
}

// DeployHardwareConfig captures lightweight delivery-form topology attached to a card_id.
// Supports three delivery forms: card (单卡/插卡), node (标准服务器节点), superpod (超节点).
type DeployHardwareConfig struct {
	DeployForm       string `json:"deploy_form"`                  // card | node | superpod
	Nodes            int    `json:"nodes"`                        // 节点数（单卡交付为 1）
	CardsPerNode     int    `json:"cards_per_node"`               // 单节点卡数（单卡形态为卡数；超节点为域内卡数或单节点卡数）
	TotalCards       int    `json:"total_cards"`                  // 总卡数
	InterconnectType string `json:"interconnect_type,omitempty"`  // PCIe / HCCS / UB 全互联
	InterNodeNetwork string `json:"inter_node_network,omitempty"` // RoCE 200G/400G / UB 跨超节点 / 无
	HostDDRGB        int    `json:"host_ddr_gb,omitempty"`        // 单节点或总 Host DDR (GB)
}

// RoleParallelConfig holds parallelism and scheduler parameters for a serving role.
type RoleParallelConfig struct {
	Nodes                int     `json:"nodes"`
	NPUs                 int     `json:"npus"`
	TP                   int     `json:"tp"`
	DP                   int     `json:"dp"`
	EP                   int     `json:"ep"`
	PCP                  int     `json:"pcp,omitempty"`
	PP                   int     `json:"pp,omitempty"`
	MaxNumSeqs           int     `json:"max_num_seqs"`
	MaxNumBatchedTokens  int     `json:"max_num_batched_tokens"`
	MaxModelLen          int     `json:"max_model_len"`
	GPUMemoryUtilization float64 `json:"gpu_memory_utilization"`
	MoEBackend           string  `json:"moe_backend,omitempty"`
	EnableEPLB           bool    `json:"enable_eplb,omitempty"`
	EPLBRedundantExperts int     `json:"eplb_redundant_experts,omitempty"`
	EngramCPUOffload     bool    `json:"engram_cpu_offload,omitempty"`
	EnableSpecDecode     bool    `json:"enable_spec_decode,omitempty"`
	SpecTokens           int     `json:"spec_tokens,omitempty"`
	ACLGraphMode         string  `json:"acl_graph_mode,omitempty"`
}

// ParallelConfig holds structured deployment parallelism for colocated or PD disaggregated serving.
type ParallelConfig struct {
	Prefill           *RoleParallelConfig `json:"prefill,omitempty"`
	Decode            *RoleParallelConfig `json:"decode,omitempty"`
	Colocated         *RoleParallelConfig `json:"colocated,omitempty"`
	KVPoolEnabled     bool                `json:"kv_pool_enabled"`
	KVPoolTier        string              `json:"kv_pool_tier,omitempty"` // DRAM, DRAM+SSD
	KVPoolDRAMGB      int                 `json:"kv_pool_dram_gb,omitempty"`
	RouterType        string              `json:"router_type,omitempty"`
	RouterPort        int                 `json:"router_port,omitempty"`
	EnablePrefixCache bool                `json:"enable_prefix_cache"`
}

// AccuracyMetrics stores verified evaluation scores for a baseline.
type AccuracyMetrics struct {
	GSM8K        float64 `json:"gsm8k,omitempty"`
	MMLU         float64 `json:"mmlu,omitempty"`
	GPQA         float64 `json:"gpqa,omitempty"`
	LongBench    float64 `json:"longbench,omitempty"`
	BaselineDiff string  `json:"baseline_diff,omitempty"`
	EvalNotes    string  `json:"eval_notes,omitempty"`
}

// WorkloadProfile holds business-type-specific inference workload fields.
type WorkloadProfile struct {
	Resolution     string  `json:"resolution,omitempty"`
	Steps          int     `json:"steps,omitempty"`
	BatchImages    int     `json:"batch_images,omitempty"`
	InputAudioSec  float64 `json:"input_audio_sec,omitempty"`
	OutputAudioSec float64 `json:"output_audio_sec,omitempty"`
	VideoDurationS float64 `json:"video_duration_s,omitempty"`
}

// BusinessSLAMetrics holds business-type-specific SLA targets or achieved measurements.
type BusinessSLAMetrics struct {
	E2ELatencyS  float64 `json:"e2e_latency_s,omitempty"`
	ImagesPerMin float64 `json:"images_per_min,omitempty"`
	VideosPerMin float64 `json:"videos_per_min,omitempty"`
	TTFAMs       float64 `json:"ttfa_ms,omitempty"`
	RTF          float64 `json:"rtf,omitempty"`
	QPS          float64 `json:"qps,omitempty"`
}

// ScenarioBaseline represents a verified Ascend inference baseline for a model & workload.
type ScenarioBaseline struct {
	ID                   int64                 `json:"id"`
	Code                 string                `json:"code"`
	Title                string                `json:"title"`
	BusinessType         string                `json:"business_type"` // text_gen | image_gen | audio_interactive | video_gen
	WorkloadProfile      *WorkloadProfile      `json:"workload_profile,omitempty"`
	SLATargets           *BusinessSLAMetrics   `json:"sla_targets,omitempty"`
	SLAAchieved          *BusinessSLAMetrics   `json:"sla_achieved,omitempty"`
	ModelID              int64                 `json:"model_id"`
	ModelName            string                `json:"model_name,omitempty"`
	ModelCode            string                `json:"model_code,omitempty"`
	ModelVariant         string                `json:"model_variant"`
	Version              string                `json:"version"`
	Maturity             string                `json:"maturity"`       // Verified-Prod, Verified-Lab, Draft, Deprecated
	PublishStatus        string                `json:"publish_status"` // published | unpublished
	ReuseScope           string                `json:"reuse_scope"`    // general | customer_specific
	CustomerName         string                `json:"customer_name"`  // preset customer name or ""
	ParentBaselineID     *int64                `json:"parent_baseline_id,omitempty"`
	ParentBaselineCode   string                `json:"parent_baseline_code,omitempty"`
	OptimizationDiff     string                `json:"optimization_diff"`
	CardID               *int64                `json:"card_id,omitempty"`
	CardName             string                `json:"card_name,omitempty"`
	DeployHardwareConfig *DeployHardwareConfig `json:"deploy_hardware_config,omitempty"`
	ChipModel            string                `json:"chip_model"`
	NodeFormFactor       string                `json:"node_form_factor"`
	NodeCount            int                   `json:"node_count"`
	NPUsPerNode          int                   `json:"npus_per_node"`
	TotalNPUs            int                   `json:"total_npus"`
	Interconnect         string                `json:"interconnect"`
	HostDRAMGB           int                   `json:"host_dram_gb"`
	NVMeSSDRequired      bool                  `json:"nvme_ssd_required"`
	EngineName           string                `json:"engine_name"`
	EngineVersion        string                `json:"engine_version"`
	CANNVersion          string                `json:"cann_version"`
	HDKVersion           string                `json:"hdk_version"`
	ScenarioTag          string                `json:"scenario_tag"`
	InputLenAvg          int                   `json:"input_len_avg"`
	InputLenP95          int                   `json:"input_len_p95"`
	OutputLenAvg         int                   `json:"output_len_avg"`
	OutputLenP95         int                   `json:"output_len_p95"`
	Concurrency          int                   `json:"concurrency"`
	QPS                  float64               `json:"qps"`
	PrefixCacheHitRatio  float64               `json:"prefix_cache_hit_ratio"`
	MultimodalEnabled    bool                  `json:"multimodal_enabled"`
	DeployMode           string                `json:"deploy_mode"` // Colocated, PD-Disaggregated, PD-Memcache
	TopologySummary      string                `json:"topology_summary"`
	Quantization         string                `json:"quantization"`
	KVCacheDtype         string                `json:"kv_cache_dtype"`
	ParallelConfig       ParallelConfig        `json:"parallel_config"`
	KVTransferProtocol   string                `json:"kv_transfer_protocol"`
	TargetTTFTMS         float64               `json:"target_ttft_ms"`
	TargetTPOTMS         float64               `json:"target_tpot_ms"`
	TTFTAvgMS            float64               `json:"ttft_avg_ms"`
	TTFTP90MS            float64               `json:"ttft_p90_ms"`
	TTFTP99MS            float64               `json:"ttft_p99_ms"`
	TPOTAvgMS            float64               `json:"tpot_avg_ms"`
	TPOTP90MS            float64               `json:"tpot_p90_ms"`
	TPOTP99MS            float64               `json:"tpot_p99_ms"`
	ProfileJSON          json.RawMessage       `json:"profile_json,omitempty"`
	ThroughputPerNPUTPS  float64               `json:"throughput_per_npu_tps"`
	TotalThroughputTPS   float64               `json:"total_throughput_tps"`
	HBMPeakGB            float64               `json:"hbm_peak_gb"`
	Accuracy             AccuracyMetrics       `json:"accuracy"`
	StabilityHours       int                   `json:"stability_hours"`
	ImageURI             string                `json:"image_uri"`
	WeightURI            string                `json:"weight_uri"`
	OwnerFDE             string                `json:"owner_fde"`
	ProjectSource        string                `json:"project_source"`
	Summary              string                `json:"summary"`
	DeliverableCount     int                   `json:"deliverable_count,omitempty"`
	Deliverables         []Deliverable         `json:"deliverables,omitempty"`
	ValidationRuns       []ValidationRun       `json:"validation_runs,omitempty"`
	CreatedAt            string                `json:"created_at"`
	UpdatedAt            string                `json:"updated_at"`
}

// Deliverable represents an executable script, config, or runbook bound to a baseline.
type Deliverable struct {
	ID          int64  `json:"id"`
	BaselineID  int64  `json:"baseline_id"`
	Category    string `json:"category"` // prereq, env, startup_prefill, startup_decode, startup_colocated, proxy_router, kv_pool, smoke_test, sla_benchmark, accuracy_eval, runbook
	Title       string `json:"title"`
	Filename    string `json:"filename"`
	Format      string `json:"format"` // bash, yaml, json, python, markdown
	Content     string `json:"content"`
	Description string `json:"description"`
	SortOrder   int    `json:"sort_order"`
	UpdatedAt   string `json:"updated_at"`
}

// ValidationRun records a real deployment verification executed on a new environment.
type ValidationRun struct {
	ID                    int64   `json:"id"`
	BaselineID            int64   `json:"baseline_id"`
	BaselineCode          string  `json:"baseline_code,omitempty"`
	BaselineTitle         string  `json:"baseline_title,omitempty"`
	ProjectName           string  `json:"project_name"`
	Tester                string  `json:"tester"`
	TargetChip            string  `json:"target_chip"`
	TargetNodes           int     `json:"target_nodes"`
	TargetNPUs            int     `json:"target_npus"`
	WorkloadDesc          string  `json:"workload_desc"`
	TargetTTFTMS          float64 `json:"target_ttft_ms"`
	TargetTPOTMS          float64 `json:"target_tpot_ms"`
	MeasuredTTFTP90MS     float64 `json:"measured_ttft_p90_ms"`
	MeasuredTPOTP90MS     float64 `json:"measured_tpot_p90_ms"`
	MeasuredThroughputTPS float64 `json:"measured_throughput_tps"`
	AccuracyPass          bool    `json:"accuracy_pass"`
	SLAVerdict            string  `json:"sla_verdict"` // PASS, CONDITIONAL, FAIL
	Notes                 string  `json:"notes"`
	PromotedBaselineID    *int64  `json:"promoted_baseline_id,omitempty"`
	CreatedAt             string  `json:"created_at"`
}

// RecommendRequest is the input payload for the scenario recommendation & recipe generator entry.
type RecommendRequest struct {
	ModelQuery           string                `json:"model_query"`
	ModelID              int64                 `json:"model_id,omitempty"`
	BusinessType         string                `json:"business_type,omitempty"`
	WorkloadProfile      *WorkloadProfile      `json:"workload_profile,omitempty"`
	SLATargets           *BusinessSLAMetrics   `json:"sla_targets,omitempty"`
	CardID               int64                 `json:"card_id,omitempty"`
	DeployHardwareConfig *DeployHardwareConfig `json:"deploy_hardware_config,omitempty"`
	ChipModel            string                `json:"chip_model"`
	NodeCount            int                   `json:"node_count"`
	TotalNPUs            int                   `json:"total_npus"`
	InputLen             int                   `json:"input_len"`
	OutputLen            int                   `json:"output_len"`
	Concurrency            int                   `json:"concurrency,omitempty"`
	PrefixCacheHitRatio    float64               `json:"prefix_cache_hit_ratio,omitempty"`
	PrefixCacheHitRatioSet bool                  `json:"prefix_cache_hit_ratio_set,omitempty"`
	TargetTTFTMS         float64               `json:"target_ttft_ms"`
	TargetTPOTMS         float64               `json:"target_tpot_ms"`
	TargetThroughputTPS  float64               `json:"target_throughput_tps,omitempty"`
	EngineName           string                `json:"engine_name,omitempty"`
	EngineVersion        string                `json:"engine_version,omitempty"`
	DeployMode           string                `json:"deploy_mode,omitempty"`
	Quantization         string                `json:"quantization,omitempty"`
	MultimodalEnabled    bool                  `json:"multimodal_enabled,omitempty"`
	IncludeCrossModel    bool                  `json:"include_cross_model,omitempty"`
	IncludeUnpublished   bool                  `json:"include_unpublished,omitempty"`
	GeneralOnly          bool                  `json:"general_only,omitempty"`
	// Optional cluster customization for recipe rendering
	PrefillHostIP       string `json:"prefill_host_ip,omitempty"`
	DecodeHostIP        string `json:"decode_host_ip,omitempty"`
	ProxyHostIP         string `json:"proxy_host_ip,omitempty"`
	ProxyMode           string `json:"proxy_mode,omitempty"` // "" (auto from baseline) | bundled | custom
	NICName             string `json:"nic_name,omitempty"`
	WeightDir           string `json:"weight_dir,omitempty"`
	TargetImageURI      string `json:"target_image_uri,omitempty"`
	TargetWeightURI       string `json:"target_weight_uri,omitempty"`
	VisibleDevices        string `json:"visible_devices,omitempty"`
	PrefillVisibleDevices string `json:"prefill_visible_devices,omitempty"`
	DecodeVisibleDevices  string `json:"decode_visible_devices,omitempty"`
	ServicePort         int    `json:"service_port,omitempty"`
	ProxyPort           int    `json:"proxy_port,omitempty"`
	ShmSize             string `json:"shm_size,omitempty"`
	MetaServiceIP       string `json:"meta_service_ip,omitempty"`
	DedicatedNVMeDevice string `json:"dedicated_nvme_device,omitempty"`
	DPRPCPort           int    `json:"dp_rpc_port,omitempty"`
	BaselineID             int64   `json:"baseline_id,omitempty"`
	UseSimulation          bool    `json:"use_simulation,omitempty"`
	TargetQPS              float64 `json:"target_qps,omitempty"`
	MaxBatchedTokens       int     `json:"max_batched_tokens,omitempty"`
	EnableDecodeKVOffload  bool    `json:"enable_decode_kv_offload,omitempty"`
	EnablePrefillKVOffload bool    `json:"enable_prefill_kv_offload,omitempty"`
	SimMode                string  `json:"sim_mode,omitempty"` // "" (auto) | aggregation | pd_ratio | disagg_prefill | disagg_decode
	SpeculativeMethod      string  `json:"speculative_method,omitempty"`
	NumSpeculativeTokens   int     `json:"num_speculative_tokens,omitempty"`
	CompileEnabled         bool    `json:"compile_enabled,omitempty"`
	FastSimMode            bool    `json:"fast_mode,omitempty"`
}

// SimConfigDiff documents one baseline-to-optimizer configuration change.
type SimConfigDiff struct {
	Item        string `json:"item"`
	BaselineVal string `json:"baseline_val"`
	SimVal      string `json:"sim_val"`
	Reason      string `json:"reason"`
}

// SimulationOptimizeResult is the structured throughput-optimizer outcome used by recipe generation.
type SimulationOptimizeResult struct {
	Status                  string          `json:"status"` // OK | NO_FEASIBLE | FAILED
	BackendMode             string          `json:"backend_mode,omitempty"` // http | cli | mock
	RemoteJobID             string          `json:"remote_job_id,omitempty"`
	InputParams             map[string]any  `json:"input_params,omitempty"`
	Engine                  string          `json:"engine"`
	Mode                    string          `json:"mode"` // aggregation | pd_ratio | disagg_prefill | disagg_decode
	MetricKind              string          `json:"metric_kind"`
	ModelID                 string          `json:"model_id"`
	ModelMappingNote        string          `json:"model_mapping_note,omitempty"`
	Device                  string          `json:"device"`
	DeviceMappingNote       string          `json:"device_mapping_note,omitempty"`
	Command                 []string        `json:"command,omitempty"`
	TTFTMS                  float64         `json:"ttft_ms"`
	TPOTMS                  float64         `json:"tpot_ms"`
	ThroughputTPS           float64         `json:"throughput_tps"`
	QPS                     float64         `json:"qps,omitempty"`
	PerCardOutputTPS        float64         `json:"per_card_output_tps,omitempty"`
	MemoryAvailableGB       float64         `json:"memory_available_gb,omitempty"`
	WeightMemoryGB          float64         `json:"weight_memory_gb,omitempty"`
	KVCacheMemoryGB         float64         `json:"kv_cache_memory_gb,omitempty"`
	ActivationMemoryGB      float64         `json:"activation_memory_gb,omitempty"`
	KVOffloadEnabled        bool            `json:"kv_offload_enabled,omitempty"`
	TargetQPS               float64         `json:"target_qps,omitempty"`
	RecommendedTotalDevices int             `json:"recommended_total_devices,omitempty"`
	Concurrency             int             `json:"concurrency,omitempty"`
	BatchSize               int             `json:"batch_size,omitempty"`
	NumDevices              int             `json:"num_devices,omitempty"`
	Parallel                string          `json:"parallel,omitempty"`
	TP                      int             `json:"tp,omitempty"`
	PP                      int             `json:"pp,omitempty"`
	DP                      int             `json:"dp,omitempty"`
	PDRatio                 float64         `json:"pd_ratio,omitempty"`
	PrefillParallel         string          `json:"prefill_parallel,omitempty"`
	DecodeParallel          string          `json:"decode_parallel,omitempty"`
	PrefillTP               int             `json:"prefill_tp,omitempty"`
	PrefillPP               int             `json:"prefill_pp,omitempty"`
	PrefillDP               int             `json:"prefill_dp,omitempty"`
	DecodeTP                int             `json:"decode_tp,omitempty"`
	DecodePP                int             `json:"decode_pp,omitempty"`
	DecodeDP                int             `json:"decode_dp,omitempty"`
	PrefillBatchSize        int             `json:"prefill_batch_size,omitempty"`
	DecodeBatchSize         int             `json:"decode_batch_size,omitempty"`
	PrefillConcurrency      int             `json:"prefill_concurrency,omitempty"`
	DecodeConcurrency       int             `json:"decode_concurrency,omitempty"`
	PrefillDevices          int             `json:"prefill_devices_per_instance,omitempty"`
	DecodeDevices           int             `json:"decode_devices_per_instance,omitempty"`
	PInstances              int             `json:"p_instances,omitempty"`
	DInstances              int             `json:"d_instances,omitempty"`
	BalancedQPS             float64         `json:"balanced_qps,omitempty"`
	PrefillQPS              float64         `json:"prefill_qps,omitempty"`
	DecodeQPS               float64         `json:"decode_qps,omitempty"`
	ElapsedSec              float64         `json:"elapsed_sec,omitempty"`
	SummaryNote             string          `json:"summary_note,omitempty"`
	Error                   string          `json:"error,omitempty"`
	ConfigDiffs             []SimConfigDiff `json:"config_diffs,omitempty"`
}

// SimulationJobStatus tracks an asynchronous msModeling optimization job.
type SimulationJobStatus struct {
	JobID        string                    `json:"job_id"`
	RemoteJobID  string                    `json:"remote_job_id,omitempty"`
	BaselineID   int64                     `json:"baseline_id"`
	Status       string                    `json:"status"` // pending | running | succeeded | failed | cancelled
	BackendMode  string                    `json:"backend_mode,omitempty"` // http | cli | mock
	Progress     float64                   `json:"progress"`
	ProgressText string                    `json:"progress_text,omitempty"`
	ElapsedSec   float64                   `json:"elapsed_sec"`
	InputParams  map[string]any            `json:"input_params,omitempty"`
	Simulation   *SimulationOptimizeResult `json:"simulation,omitempty"`
	Recipe       *DeploymentRecipe         `json:"recipe,omitempty"`
	Error        string                    `json:"error,omitempty"`
}

// ScoreBreakdown shows per-dimension matching score.
type ScoreBreakdown struct {
	ModelScore    float64 `json:"model_score"`
	HardwareScore float64 `json:"hardware_score"`
	ScaleScore    float64 `json:"scale_score"`
	WorkloadScore float64 `json:"workload_score"`
	SLAScore      float64 `json:"sla_score"`
	PrefScore     float64 `json:"pref_score"`
}

// GapItem explains a concrete difference between requested scenario and matched baseline.
type GapItem struct {
	Dimension   string `json:"dimension"` // hardware, scale, workload, sla, engine, deploy_mode
	Severity    string `json:"severity"`  // info, warning, critical
	Requested   string `json:"requested"`
	BaselineVal string `json:"baseline_val"`
	Impact      string `json:"impact"`
	Action      string `json:"action"`
}

// MatchCandidate is one ranked historical baseline candidate.
type MatchCandidate struct {
	Baseline       ScenarioBaseline `json:"baseline"`
	TotalScore     float64          `json:"total_score"`
	MatchTier      string           `json:"match_tier,omitempty"` // T0 (直接复用) | T1 (可迁移适配) | T2 (风险参考)
	MatchGrade     string           `json:"match_grade"`          // Exact/High/Medium/Reference
	Breakdown      ScoreBreakdown   `json:"breakdown"`
	SLAFeasibility string           `json:"sla_feasibility"` // LIKELY_PASS, NEEDS_TUNING, AT_RISK
	Gaps           []GapItem        `json:"gaps"`
	TuningHints    []string         `json:"tuning_hints"`
}

// RecipeParamDiff documents an auto-adapted parameter when generating the deployment recipe.
type RecipeParamDiff struct {
	Param       string `json:"param"`
	BaselineVal string `json:"baseline_val"`
	AdaptedVal  string `json:"adapted_val"`
	Reason      string `json:"reason"`
}

// RecipeSection represents one tabbed artifact in the generated deployment recipe.
type RecipeSection struct {
	Key         string `json:"key"`
	Title       string `json:"title"`
	Filename    string `json:"filename"`
	Format      string `json:"format"`
	Description string `json:"description"`
	Content     string `json:"content"`
	Executable  bool   `json:"executable"`
}

// RoleArtifactSpec captures container image and weight artifact metadata for one serving role.
type RoleArtifactSpec struct {
	Role      string `json:"role"` // prefill | decode | proxy
	ImageURI  string `json:"image_uri,omitempty"`
	WeightURI string `json:"weight_uri,omitempty"`
	Notes     string `json:"notes,omitempty"`
}

// PDArtifactsSummary captures heterogeneous P/D/Proxy containers, weights, and Proxy delivery mode.
type PDArtifactsSummary struct {
	ProxyMode             string           `json:"proxy_mode"` // bundled | custom
	PrefillImage          string           `json:"prefill_image,omitempty"`
	DecodeImage           string           `json:"decode_image,omitempty"`
	ProxyImage            string           `json:"proxy_image,omitempty"`
	PrefillWeight         string           `json:"prefill_weight_uri,omitempty"`
	DecodeWeight          string           `json:"decode_weight_uri,omitempty"`
	ProxyOrchestrationAPI string           `json:"proxy_orchestration_api,omitempty"`
	ProxyInterfaceDocURL  string           `json:"proxy_interface_doc_url,omitempty"`
	ProxyInterfaceDocs    []AttachmentFile `json:"proxy_interface_docs,omitempty"`
	ProxyDemoNote         string           `json:"proxy_demo_note,omitempty"`
}

// HostEnvRequirements captures structured Ascend NPU host environment requirements.
type HostEnvRequirements struct {
	NPUDriverHDK        string `json:"npu_driver_hdk,omitempty"`
	NPUDriverHDKURI     string `json:"npu_driver_hdk_uri,omitempty"`
	OSKernel            string `json:"os_kernel,omitempty"`
	HostMemory          string `json:"host_memory,omitempty"`
	NetworkInterconnect string `json:"network_interconnect,omitempty"`
	StorageNVMe         string `json:"storage_nvme,omitempty"`
	ExtraNotes          string `json:"extra_notes,omitempty"`
}

// AttachmentFile represents an uploaded verification script, testcase, or deployment manual.
type AttachmentFile struct {
	Filename   string `json:"filename"`
	Category   string `json:"category,omitempty"`
	SizeBytes  int64  `json:"size_bytes,omitempty"`
	Encoding   string `json:"encoding,omitempty"` // "text" | "base64"
	Content    string `json:"content"`
	UploadedAt string `json:"uploaded_at,omitempty"`
}

// BundleDeployContext stores rendered deployment context for 1-click bundle scripts.
type BundleDeployContext struct {
	PrefillHostIP       string `json:"prefill_host_ip,omitempty"`
	DecodeHostIP        string `json:"decode_host_ip,omitempty"`
	ProxyHostIP         string `json:"proxy_host_ip,omitempty"`
	MetaServiceIP       string `json:"meta_service_ip,omitempty"`
	NICName             string `json:"nic_name,omitempty"`
	WeightDir             string `json:"weight_dir,omitempty"`
	VisibleDevices        string `json:"visible_devices,omitempty"`
	PrefillVisibleDevices string `json:"prefill_visible_devices,omitempty"`
	DecodeVisibleDevices  string `json:"decode_visible_devices,omitempty"`
	ServicePort         int    `json:"service_port,omitempty"`
	ProxyPort           int    `json:"proxy_port,omitempty"`
	DPRPCPort           int    `json:"dp_rpc_port,omitempty"`
	ShmSize             string `json:"shm_size,omitempty"`
	DedicatedNVMeDevice string `json:"dedicated_nvme_device,omitempty"`
	ServedModelName     string `json:"served_model_name,omitempty"`
	PrefillDockerArgs   string `json:"prefill_docker_args,omitempty"`
	DecodeDockerArgs    string `json:"decode_docker_args,omitempty"`
	ProxyDockerArgs     string `json:"proxy_docker_args,omitempty"`
	ColocatedDockerArgs string `json:"colocated_docker_args,omitempty"`
	PreflightScript     string `json:"preflight_script,omitempty"`
	DeployConfig        string `json:"deploy_config,omitempty"`
}

// DeploymentRecipe is the complete, actionable Ascend inference deployment recipe.
type DeploymentRecipe struct {
	RecipeID           string                    `json:"recipe_id"`
	GeneratedAt        string                    `json:"generated_at"`
	SourceBaselineCode string                    `json:"source_baseline_code"`
	SourceBaselineID   int64                     `json:"source_baseline_id"`
	Maturity           string                    `json:"maturity,omitempty"`
	ReuseScope         string                    `json:"reuse_scope,omitempty"`
	CustomerName       string                    `json:"customer_name,omitempty"`
	RestrictedItems    []string                  `json:"restricted_items,omitempty"`
	ReplacementGuide   string                    `json:"replacement_guide,omitempty"`
	HostRequirements   *HostEnvRequirements      `json:"host_requirements,omitempty"`
	VerifyAttachments  []AttachmentFile          `json:"verify_attachments,omitempty"`
	ManualAttachments  []AttachmentFile          `json:"manual_attachments,omitempty"`
	ManualDocURL       string                    `json:"manual_doc_url,omitempty"`
	PreflightScriptURL string                    `json:"preflight_script_url,omitempty"`
	VerifyScriptURL    string                    `json:"verify_script_url,omitempty"`
	WeightDistribution string                    `json:"weight_distribution,omitempty"`
	KVTransferBackend  string                    `json:"kv_transfer_backend,omitempty"`
	MultiNodeLauncher  string                    `json:"multi_node_launcher,omitempty"`
	InterNodeNetwork   string                    `json:"inter_node_network,omitempty"`
	DeployContext      *BundleDeployContext      `json:"deploy_context,omitempty"`
	ModelName          string                    `json:"model_name"`
	ModelVariant       string                    `json:"model_variant"`
	TargetHardware     string                    `json:"target_hardware"`
	DeployMode         string                    `json:"deploy_mode"`
	ProxyMode          string                    `json:"proxy_mode,omitempty"`
	PDArtifacts        *PDArtifactsSummary       `json:"pd_artifacts,omitempty"`
	TopologySummary    string                    `json:"topology_summary"`
	EngineSummary      string                    `json:"engine_summary"`
	ImageURI           string                    `json:"image_uri"`
	WeightURI          string                    `json:"weight_uri"`
	Quantization       string                    `json:"quantization"`
	KVCacheDtype       string                    `json:"kv_cache_dtype"`
	ExpectedTTFTMS     float64                   `json:"expected_ttft_ms"`
	ExpectedTPOTMS     float64                   `json:"expected_tpot_ms"`
	ExpectedThroughput float64                   `json:"expected_throughput_tps"`
	SLAFeasibility     string                    `json:"sla_feasibility"`
	Prerequisites      []string                  `json:"prerequisites"`
	RiskWarnings       []string                  `json:"risk_warnings"`
	AdaptedParams      []RecipeParamDiff         `json:"adapted_params"`
	Sections           []RecipeSection           `json:"sections"`
	FromSimulation     bool                      `json:"from_simulation,omitempty"`
	SimNote            string                    `json:"sim_note,omitempty"`
	SimDiffs           []SimConfigDiff           `json:"sim_diffs,omitempty"`
	Simulation         *SimulationOptimizeResult `json:"simulation,omitempty"`
	RecipeV2           *RecipeV2                 `json:"recipe_v2,omitempty"`
	RecipeYAML         string                    `json:"recipe_yaml,omitempty"`
}

// L1CheckItem represents one mandatory L1 pre-check gate verdict.
type L1CheckItem struct {
	Status string `json:"status"` // PASS | WARN | BLOCKED
	Title  string `json:"title"`
	Detail string `json:"detail"`
	Action string `json:"action,omitempty"`
}

// L1PrecheckResult aggregates L1 hard-constraint checks and Roofline estimates for a scenario query.
type L1PrecheckResult struct {
	OverallStatus        string      `json:"overall_status"` // PASS | WARN | BLOCKED
	TargetCardName       string      `json:"target_card_name,omitempty"`
	TargetModelName      string      `json:"target_model_name,omitempty"`
	EffectiveQuant       string      `json:"effective_quant,omitempty"`
	TotalCards           int         `json:"total_cards"`
	TotalHBMGB           float64     `json:"total_hbm_gb"`
	EstimatedWeightGB    float64     `json:"estimated_weight_gb"`
	EstimatedKVGB        float64     `json:"estimated_kv_gb"`
	RequiredVRAMGB       float64     `json:"required_vram_gb"`
	HBMUtilizationPct    float64     `json:"hbm_utilization_pct"`
	RecommendedMinCards  int         `json:"recommended_min_cards"`
	TheoreticalTPOTMS    float64     `json:"theoretical_tpot_ms"`
	InterconnectSummary  string      `json:"interconnect_summary,omitempty"`
	HBMCheck             L1CheckItem `json:"hbm_check"`
	PrecisionCheck       L1CheckItem `json:"precision_check"`
	OperatorProfileCheck L1CheckItem `json:"operator_profile_check"`
}

// RecommendResponse wraps matched candidates, L1 pre-check verdict, and the top generated deployment recipe.
type RecommendResponse struct {
	NormalizedModel string            `json:"normalized_model"`
	ModelMatchNote  string            `json:"model_match_note,omitempty"`
	FallbackUsed    bool              `json:"fallback_used,omitempty"`
	TotalEvaluated  int               `json:"total_evaluated"`
	L1Precheck      *L1PrecheckResult `json:"l1_precheck,omitempty"`
	Candidates      []MatchCandidate  `json:"candidates"`
	TopRecipe       *DeploymentRecipe `json:"top_recipe,omitempty"`
}

// ForkBaselineRequest creates a new optimized baseline derived from an existing one.
type ForkBaselineRequest struct {
	NewCode          string  `json:"new_code"`
	NewTitle         string  `json:"new_title"`
	NewVersion       string  `json:"new_version"`
	Maturity         string  `json:"maturity"`
	OwnerFDE         string  `json:"owner_fde"`
	ProjectSource    string  `json:"project_source"`
	OptimizationDiff string  `json:"optimization_diff"`
	ChipModel        string  `json:"chip_model,omitempty"`
	NodeCount        int     `json:"node_count,omitempty"`
	TotalNPUs        int     `json:"total_npus,omitempty"`
	InputLenAvg      int     `json:"input_len_avg,omitempty"`
	OutputLenAvg     int     `json:"output_len_avg,omitempty"`
	TTFTP90MS        float64 `json:"ttft_p90_ms,omitempty"`
	TPOTP90MS        float64 `json:"tpot_p90_ms,omitempty"`
	TotalThroughput  float64 `json:"total_throughput_tps,omitempty"`
	ImageURI         string  `json:"image_uri,omitempty"`
	ValidationRunID  *int64  `json:"validation_run_id,omitempty"`
}

// DashboardStats summarizes overall baseline library health.
type DashboardStats struct {
	ModelCount         int            `json:"model_count"`
	BaselineCount      int            `json:"baseline_count"`
	ProdBaselineCount  int            `json:"prod_baseline_count"`
	LabBaselineCount   int            `json:"lab_baseline_count"`
	DraftBaselineCount int            `json:"draft_baseline_count"`
	DeliverableCount   int            `json:"deliverable_count"`
	ValidationCount    int            `json:"validation_count"`
	ValidationPassCnt  int            `json:"validation_pass_count"`
	ByChip             map[string]int `json:"by_chip"`
	ByEngine           map[string]int `json:"by_engine"`
	ByDeployMode       map[string]int `json:"by_deploy_mode"`
}
