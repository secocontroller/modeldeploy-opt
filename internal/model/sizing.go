package model

// HardwareSizingRequest specifies requirements for multi-hardware parallel msModeling sizing.
type HardwareSizingRequest struct {
	ModelQuery           string  `json:"model_query"`
	ModelID              int64   `json:"model_id,omitempty"`
	InputLen             int     `json:"input_len"`
	OutputLen            int     `json:"output_len"`
	PrefixCacheHitRatio  float64 `json:"prefix_cache_hit_ratio,omitempty"`
	TargetTTFTMS         float64 `json:"target_ttft_ms"`
	TargetTPOTMS         float64 `json:"target_tpot_ms"`
	TargetQPS            float64 `json:"target_qps,omitempty"`
	CandidateCardIDs     []int64 `json:"candidate_card_ids,omitempty"`
	DeviceCounts         []int   `json:"device_counts,omitempty"`
	AllowPDDisagg        *bool   `json:"allow_pd_disagg,omitempty"`
	AllowHeterogeneousPD *bool   `json:"allow_heterogeneous_pd,omitempty"`
	QuantizeLinear       string  `json:"quantize_linear,omitempty"`
	QuantizeAttention    string  `json:"quantize_attention,omitempty"`
	SpeculativeMethod    string  `json:"speculative_method,omitempty"`
	NumSpeculativeTokens int     `json:"num_speculative_tokens,omitempty"`
	SortPreference       string  `json:"sort_preference,omitempty"` // min_cards | min_nodes | max_efficiency
	MaxConcurrency       int     `json:"max_concurrency,omitempty"`
	FastSimMode          bool    `json:"fast_mode,omitempty"`
}

// SizingTaskItem tracks a single (stage, card, num_devices) msModeling sub-task.
type SizingTaskItem struct {
	TaskID      string                    `json:"task_id"`
	Stage       string                    `json:"stage"` // aggregation | disagg_prefill | disagg_decode
	CardID      int64                     `json:"card_id"`
	CardName    string                    `json:"card_name"`
	ChipModel   string                    `json:"chip_model"`
	SimDevice   string                    `json:"sim_device"`
	NumDevices  int                       `json:"num_devices"`
	Status       string                    `json:"status"` // pruned | pending | running | succeeded | no_feasible | failed | cancelled
	Progress     float64                   `json:"progress"`
	ProgressText string                    `json:"progress_text,omitempty"`
	RemoteJobID  string                    `json:"remote_job_id,omitempty"`
	SkipReason   string                    `json:"skip_reason,omitempty"`
	Error       string                    `json:"error,omitempty"`
	ElapsedSec  float64                   `json:"elapsed_sec,omitempty"`
	InputParams map[string]any            `json:"input_params,omitempty"`
	Simulation  *SimulationOptimizeResult `json:"simulation,omitempty"`
}

// SizingScoreBreakdown records the 0..100 score across 4 dimensions.
type SizingScoreBreakdown struct {
	ResourceScore    float64 `json:"resource_score"`    // max 40
	SLAScore         float64 `json:"sla_score"`         // max 25
	ThroughputScore  float64 `json:"throughput_score"`  // max 15
	EngineeringScore float64 `json:"engineering_score"` // max 20
}

// SizingDimStatus powers the 4-dimension match pill strip on recommendation cards.
type SizingDimStatus struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Status string `json:"status"` // ok | warn
}

// SizingRecommendation is one ranked hardware sizing option (up to Top-3 returned).
type SizingRecommendation struct {
	Rank                  int                  `json:"rank"`
	Tag                   string               `json:"tag"`        // 综合最优 | 异构 PD 优选 | 同构极简 | 性能余量最优
	Mode                  string               `json:"mode"`       // aggregation | pd_homo | pd_hetero
	ModeLabel             string               `json:"mode_label"` // PD 混部 | 同构 PD 分离 | 异构 PD 分离
	Score                 float64              `json:"score"`
	Breakdown             SizingScoreBreakdown `json:"breakdown"`
	Reasons               []string             `json:"reasons"`
	SummaryReason         string               `json:"summary_reason"`
	TotalDevices          int                  `json:"total_devices"`
	TotalNodes            int                  `json:"total_nodes"`
	ExpectedTTFTMS        float64              `json:"expected_ttft_ms"`
	ExpectedTPOTMS        float64              `json:"expected_tpot_ms"`
	ExpectedQPS           float64              `json:"expected_qps"`
	ThroughputTPS         float64              `json:"throughput_tps"`
	NormalizedTPS         float64              `json:"normalized_tps"` // 4-card normalized output TPS
	HBMUtilPct            float64              `json:"hbm_util_pct,omitempty"`
	VerifiedBaselineCount int                  `json:"verified_baseline_count"`

	// Homogeneous / Colocated fields
	CardID       int64  `json:"card_id,omitempty"`
	CardName     string `json:"card_name,omitempty"`
	ChipModel    string `json:"chip_model,omitempty"`
	SimDevice    string `json:"sim_device,omitempty"`
	Parallel     string `json:"parallel,omitempty"`
	BatchSize    int    `json:"batch_size,omitempty"`
	Concurrency  int    `json:"concurrency,omitempty"`
	Nodes        int    `json:"nodes,omitempty"`
	CardsPerNode int    `json:"cards_per_node,omitempty"`
	Replicas     int    `json:"replicas,omitempty"`

	// PD Disaggregated fields (pd_homo | pd_hetero)
	PrefillCardID         int64   `json:"prefill_card_id,omitempty"`
	PrefillCardName       string  `json:"prefill_card_name,omitempty"`
	PrefillChipModel      string  `json:"prefill_chip_model,omitempty"`
	PrefillSimDevice      string  `json:"prefill_sim_device,omitempty"`
	PrefillInstances      int     `json:"prefill_instances,omitempty"`
	PrefillDevicesPerInst int     `json:"prefill_devices_per_inst,omitempty"`
	PrefillParallel       string  `json:"prefill_parallel,omitempty"`
	PrefillQPS            float64 `json:"prefill_qps,omitempty"`
	DecodeCardID          int64   `json:"decode_card_id,omitempty"`
	DecodeCardName        string  `json:"decode_card_name,omitempty"`
	DecodeChipModel       string  `json:"decode_chip_model,omitempty"`
	DecodeSimDevice       string  `json:"decode_sim_device,omitempty"`
	DecodeInstances       int     `json:"decode_instances,omitempty"`
	DecodeDevicesPerInst  int     `json:"decode_devices_per_inst,omitempty"`
	DecodeParallel        string  `json:"decode_parallel,omitempty"`
	DecodeQPS             float64 `json:"decode_qps,omitempty"`
	PDQPSGapPct           float64 `json:"pd_qps_gap_pct,omitempty"`

	Dims          []SizingDimStatus `json:"dims"`
	PrefillTaskID string            `json:"prefill_task_id,omitempty"`
	DecodeTaskID  string            `json:"decode_task_id,omitempty"`
	AggTaskID     string            `json:"agg_task_id,omitempty"`
}

// SizingRejectedItem explains why a candidate device/scale did not enter recommendations.
type SizingRejectedItem struct {
	Label       string `json:"label"`
	Mode        string `json:"mode"`
	CardSummary string `json:"card_summary"`
	Reason      string `json:"reason"`
}

// HardwareSizingJobStatus tracks an async multi-hardware parallel sizing job.
type HardwareSizingJobStatus struct {
	JobID           string                 `json:"job_id"`
	Status          string                 `json:"status"` // pending | running | succeeded | failed | cancelled
	ModelName       string                 `json:"model_name"`
	BackendMode     string                 `json:"backend_mode,omitempty"`
	Progress        float64                `json:"progress"`
	ProgressText    string                 `json:"progress_text,omitempty"`
	ElapsedSec      float64                `json:"elapsed_sec"`
	TotalTasks      int                    `json:"total_tasks"`
	CompletedTasks  int                    `json:"completed_tasks"`
	PrunedTasks     int                    `json:"pruned_tasks"`
	SucceededTasks  int                    `json:"succeeded_tasks"`
	FailedTasks     int                    `json:"failed_tasks"`
	Tasks           []SizingTaskItem       `json:"tasks"`
	Recommendations []SizingRecommendation `json:"recommendations,omitempty"`
	Rejected        []SizingRejectedItem   `json:"rejected,omitempty"`
	Error           string                 `json:"error,omitempty"`
}
