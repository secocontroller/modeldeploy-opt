package model

// RecipeV2 implements the ascendrecipe.io/v2 declarative recipe schema.
// Runtime host-specific overrides MUST use ${VAR_NAME} (never {{VAR_NAME}}),
// keeping {{TARGET_IMAGE_URI}} / {{TARGET_WEIGHT_DIR}} strictly for redaction gates.
type RecipeV2 struct {
	APIVersion   string                  `json:"api_version" yaml:"api_version"`
	Metadata     RecipeV2Metadata        `json:"metadata" yaml:"metadata"`
	Target       RecipeV2Target          `json:"target" yaml:"target"`
	Artifacts    RecipeV2Artifacts       `json:"artifacts" yaml:"artifacts"`
	Topology     RecipeV2Topology        `json:"topology" yaml:"topology"`
	Env          map[string]string       `json:"env,omitempty" yaml:"env,omitempty"`
	Roles        map[string]RecipeV2Role `json:"roles" yaml:"roles"`
	Simulation   *RecipeV2Simulation     `json:"simulation,omitempty" yaml:"simulation,omitempty"`
	Verification RecipeV2Verification    `json:"verification,omitempty" yaml:"verification,omitempty"`
}

type RecipeV2Metadata struct {
	RecipeID           string            `json:"recipe_id,omitempty" yaml:"recipe_id,omitempty"`
	GeneratedAt        string            `json:"generated_at,omitempty" yaml:"generated_at,omitempty"`
	SourceBaselineCode string            `json:"source_baseline_code,omitempty" yaml:"source_baseline_code,omitempty"`
	Maturity           string            `json:"maturity,omitempty" yaml:"maturity,omitempty"`
	BusinessType       string            `json:"business_type" yaml:"business_type"`
	ReuseScope         string            `json:"reuse_scope,omitempty" yaml:"reuse_scope,omitempty"`
	CustomerName       string            `json:"customer_name,omitempty" yaml:"customer_name,omitempty"`
	FromSimulation     bool              `json:"from_simulation" yaml:"from_simulation"`
	Upstream           *RecipeV2Upstream `json:"upstream,omitempty" yaml:"upstream,omitempty"`
}

type RecipeV2Upstream struct {
	Source          string   `json:"source" yaml:"source"`
	Path            string   `json:"path,omitempty" yaml:"path,omitempty"`
	Ref             string   `json:"ref,omitempty" yaml:"ref,omitempty"`
	Variant         string   `json:"variant,omitempty" yaml:"variant,omitempty"`
	EnabledFeatures []string `json:"enabled_features,omitempty" yaml:"enabled_features,omitempty"`
}

type RecipeV2Target struct {
	Model       RecipeV2Model       `json:"model" yaml:"model"`
	Hardware    RecipeV2Hardware    `json:"hardware" yaml:"hardware"`
	Workload    RecipeV2Workload    `json:"workload" yaml:"workload"`
	SLAExpected RecipeV2SLAExpected `json:"sla_expected" yaml:"sla_expected"`
}

type RecipeV2Model struct {
	Name       string `json:"name" yaml:"name"`
	Variant    string `json:"variant,omitempty" yaml:"variant,omitempty"`
	ServedName string `json:"served_name" yaml:"served_name"`
}

type RecipeV2Hardware struct {
	Profile     string `json:"profile" yaml:"profile"`
	ChipModel   string `json:"chip_model,omitempty" yaml:"chip_model,omitempty"`
	TotalNodes  int    `json:"total_nodes" yaml:"total_nodes"`
	NPUsPerNode int    `json:"npus_per_node" yaml:"npus_per_node"`
	TotalNPUs   int    `json:"total_npus" yaml:"total_npus"`
}

type RecipeV2Workload struct {
	// text_gen
	InputLen            int     `json:"input_len,omitempty" yaml:"input_len,omitempty"`
	OutputLen           int     `json:"output_len,omitempty" yaml:"output_len,omitempty"`
	PrefixCacheHitRatio float64 `json:"prefix_cache_hit_ratio,omitempty" yaml:"prefix_cache_hit_ratio,omitempty"`
	// image_gen / video_gen
	Resolution     string  `json:"resolution,omitempty" yaml:"resolution,omitempty"`
	Steps          int     `json:"steps,omitempty" yaml:"steps,omitempty"`
	BatchImages    int     `json:"batch_images,omitempty" yaml:"batch_images,omitempty"`
	VideoDurationS float64 `json:"video_duration_s,omitempty" yaml:"video_duration_s,omitempty"`
	// audio_interactive
	InputAudioSec  float64 `json:"input_audio_sec,omitempty" yaml:"input_audio_sec,omitempty"`
	OutputAudioSec float64 `json:"output_audio_sec,omitempty" yaml:"output_audio_sec,omitempty"`
}

type RecipeV2SLAExpected struct {
	// text_gen
	TTFTMS        float64 `json:"ttft_ms,omitempty" yaml:"ttft_ms,omitempty"`
	TPOTMS        float64 `json:"tpot_ms,omitempty" yaml:"tpot_ms,omitempty"`
	ThroughputTPS float64 `json:"throughput_tps,omitempty" yaml:"throughput_tps,omitempty"`
	BalancedQPS   float64 `json:"balanced_qps,omitempty" yaml:"balanced_qps,omitempty"`
	// image_gen / video_gen
	E2ELatencyS  float64 `json:"e2e_latency_s,omitempty" yaml:"e2e_latency_s,omitempty"`
	ImagesPerMin float64 `json:"images_per_min,omitempty" yaml:"images_per_min,omitempty"`
	VideosPerMin float64 `json:"videos_per_min,omitempty" yaml:"videos_per_min,omitempty"`
	// audio_interactive
	TTFAMs float64 `json:"ttfa_ms,omitempty" yaml:"ttfa_ms,omitempty"`
	RTF    float64 `json:"rtf,omitempty" yaml:"rtf,omitempty"`
	QPS    float64 `json:"qps,omitempty" yaml:"qps,omitempty"`
}

type RecipeV2Artifacts struct {
	HostHDK            *RecipeV2HostHDK  `json:"host_hdk,omitempty" yaml:"host_hdk,omitempty"`
	WeightDistribution string            `json:"weight_distribution,omitempty" yaml:"weight_distribution,omitempty"`
	Images             map[string]string `json:"images" yaml:"images"`
	Weights            map[string]string `json:"weights" yaml:"weights"`
}

type RecipeV2HostHDK struct {
	Version    string `json:"version,omitempty" yaml:"version,omitempty"`
	ArchiveURI string `json:"archive_uri,omitempty" yaml:"archive_uri,omitempty"`
}

type RecipeV2Topology struct {
	Mode              string              `json:"mode" yaml:"mode"` // colocated | pd_disaggregated | pd_memcache | epd_disaggregated
	InterNodeNetwork  string              `json:"inter_node_network,omitempty" yaml:"inter_node_network,omitempty"`
	MultiNodeLauncher string              `json:"multi_node_launcher,omitempty" yaml:"multi_node_launcher,omitempty"`
	Proxy             *RecipeV2Proxy      `json:"proxy,omitempty" yaml:"proxy,omitempty"`
	KVTransfer        *RecipeV2KVTransfer `json:"kv_transfer,omitempty" yaml:"kv_transfer,omitempty"`
}

type RecipeV2Proxy struct {
	Mode         string `json:"mode" yaml:"mode"` // bundled | customer_provided
	InterfaceDoc string `json:"interface_doc,omitempty" yaml:"interface_doc,omitempty"`
}

type RecipeV2KVTransfer struct {
	Protocol string           `json:"protocol,omitempty" yaml:"protocol,omitempty"` // mooncake | nixl | llm_datadist | none
	Backend  string           `json:"backend,omitempty" yaml:"backend,omitempty"`
	Links    []RecipeV2KVLink `json:"links,omitempty" yaml:"links,omitempty"`
	KVPool   *RecipeV2KVPool  `json:"kv_pool,omitempty" yaml:"kv_pool,omitempty"`
}

type RecipeV2KVLink struct {
	From string `json:"from" yaml:"from"`
	To   string `json:"to" yaml:"to"`
}

type RecipeV2KVPool struct {
	Enabled    bool   `json:"enabled" yaml:"enabled"`
	Tier       string `json:"tier,omitempty" yaml:"tier,omitempty"`
	DRAMGB     int    `json:"dram_gb,omitempty" yaml:"dram_gb,omitempty"`
	NVMeDevice string `json:"nvme_device,omitempty" yaml:"nvme_device,omitempty"`
}

type RecipeV2Role struct {
	Kind        string               `json:"kind" yaml:"kind"` // colocated | prefill | decode | proxy | kv_pool | encoder
	Replicas    int                  `json:"replicas" yaml:"replicas"`
	Placement   RecipeV2Placement    `json:"placement" yaml:"placement"`
	Container   RecipeV2Container    `json:"container" yaml:"container"`
	Parallelism *RecipeV2Parallelism `json:"parallelism,omitempty" yaml:"parallelism,omitempty"`
	Scheduler   *RecipeV2Scheduler   `json:"scheduler,omitempty" yaml:"scheduler,omitempty"`
	Features    *RecipeV2Features    `json:"features,omitempty" yaml:"features,omitempty"`
	Env         map[string]string    `json:"env,omitempty" yaml:"env,omitempty"`
	Engine      RecipeV2Engine       `json:"engine" yaml:"engine"`
	Healthcheck *RecipeV2Healthcheck `json:"healthcheck,omitempty" yaml:"healthcheck,omitempty"`
}

type RecipeV2Placement struct {
	NodesPerReplica int    `json:"nodes_per_replica" yaml:"nodes_per_replica"`
	NPUsPerNode     int    `json:"npus_per_node" yaml:"npus_per_node"`
	DistributedInit string `json:"distributed_init,omitempty" yaml:"distributed_init,omitempty"` // none | dp_rpc | ray | hccl | torchrun
	MasterHost      string `json:"master_host,omitempty" yaml:"master_host,omitempty"`
	RPCPort         string `json:"rpc_port,omitempty" yaml:"rpc_port,omitempty"`
	NodeRankEnv     string `json:"node_rank_env,omitempty" yaml:"node_rank_env,omitempty"`
}

type RecipeV2Container struct {
	ImageRef          string   `json:"image_ref" yaml:"image_ref"`
	WeightRef         string   `json:"weight_ref,omitempty" yaml:"weight_ref,omitempty"`
	ShmSize           string   `json:"shm_size,omitempty" yaml:"shm_size,omitempty"`
	NetMode           string   `json:"net_mode,omitempty" yaml:"net_mode,omitempty"`
	Ulimits           []string `json:"ulimits,omitempty" yaml:"ulimits,omitempty"`
	VisibleDevices    string   `json:"visible_devices,omitempty" yaml:"visible_devices,omitempty"`
	Mounts            []string `json:"mounts,omitempty" yaml:"mounts,omitempty"`
	Devices           []string `json:"devices,omitempty" yaml:"devices,omitempty"`
	ExtraArgs         []string `json:"extra_args,omitempty" yaml:"extra_args,omitempty"`
	DockerRunOverride string   `json:"docker_run_override,omitempty" yaml:"docker_run_override,omitempty"`
}

type RecipeV2Parallelism struct {
	TP  int `json:"tp,omitempty" yaml:"tp,omitempty"`
	DP  int `json:"dp,omitempty" yaml:"dp,omitempty"`
	PP  int `json:"pp,omitempty" yaml:"pp,omitempty"`
	EP  int `json:"ep,omitempty" yaml:"ep,omitempty"`
	PCP int `json:"pcp,omitempty" yaml:"pcp,omitempty"`
	CP  int `json:"cp,omitempty" yaml:"cp,omitempty"`
}

type RecipeV2Scheduler struct {
	MaxNumSeqs           int     `json:"max_num_seqs,omitempty" yaml:"max_num_seqs,omitempty"`
	MaxNumBatchedTokens  int     `json:"max_num_batched_tokens,omitempty" yaml:"max_num_batched_tokens,omitempty"`
	MaxModelLen          int     `json:"max_model_len,omitempty" yaml:"max_model_len,omitempty"`
	GPUMemoryUtilization float64 `json:"gpu_memory_utilization,omitempty" yaml:"gpu_memory_utilization,omitempty"`
}

type RecipeV2Features struct {
	Quantization         string                  `json:"quantization,omitempty" yaml:"quantization,omitempty"`
	KVCacheDtype         string                  `json:"kv_cache_dtype,omitempty" yaml:"kv_cache_dtype,omitempty"`
	EnablePrefixCache    bool                    `json:"enable_prefix_cache,omitempty" yaml:"enable_prefix_cache,omitempty"`
	ChunkedPrefill       *RecipeV2ChunkedPrefill `json:"chunked_prefill,omitempty" yaml:"chunked_prefill,omitempty"`
	MoEBackend           string                  `json:"moe_backend,omitempty" yaml:"moe_backend,omitempty"`
	EnableEPLB           bool                    `json:"enable_eplb,omitempty" yaml:"enable_eplb,omitempty"`
	EPLBRedundantExperts int                     `json:"eplb_redundant_experts,omitempty" yaml:"eplb_redundant_experts,omitempty"`
	EngramCPUOffload     bool                    `json:"engram_cpu_offload,omitempty" yaml:"engram_cpu_offload,omitempty"`
	SpeculativeDecode    *RecipeV2SpecDecode     `json:"speculative_decode,omitempty" yaml:"speculative_decode,omitempty"`
	GraphMode            string                  `json:"graph_mode,omitempty" yaml:"graph_mode,omitempty"`
	VisionEnabled        bool                    `json:"vision_enabled,omitempty" yaml:"vision_enabled,omitempty"`
}

type RecipeV2ChunkedPrefill struct {
	Enabled   bool `json:"enabled" yaml:"enabled"`
	Threshold int  `json:"threshold,omitempty" yaml:"threshold,omitempty"`
}

type RecipeV2SpecDecode struct {
	Enabled   bool   `json:"enabled" yaml:"enabled"`
	Method    string `json:"method,omitempty" yaml:"method,omitempty"`
	NumTokens int    `json:"num_tokens,omitempty" yaml:"num_tokens,omitempty"`
}

type RecipeV2Engine struct {
	Type           string   `json:"type" yaml:"type"` // vllm | sglang | mindie | custom
	Version        string   `json:"version,omitempty" yaml:"version,omitempty"`
	Entrypoint     string   `json:"entrypoint,omitempty" yaml:"entrypoint,omitempty"`
	Args           []string `json:"args,omitempty" yaml:"args,omitempty"`
	ConfigFiles    []string `json:"config_files,omitempty" yaml:"config_files,omitempty"`
	ScriptOverride string   `json:"script_override,omitempty" yaml:"script_override,omitempty"`
}

type RecipeV2Healthcheck struct {
	Port        string `json:"port,omitempty" yaml:"port,omitempty"`
	Path        string `json:"path,omitempty" yaml:"path,omitempty"`
	TimeoutSec  int    `json:"timeout_sec,omitempty" yaml:"timeout_sec,omitempty"`
	IntervalSec int    `json:"interval_sec,omitempty" yaml:"interval_sec,omitempty"`
}

type RecipeV2Simulation struct {
	Engine                  string         `json:"engine,omitempty" yaml:"engine,omitempty"`
	Mode                    string         `json:"mode,omitempty" yaml:"mode,omitempty"`
	BackendMode             string         `json:"backend_mode,omitempty" yaml:"backend_mode,omitempty"`
	RemoteJobID             string         `json:"remote_job_id,omitempty" yaml:"remote_job_id,omitempty"`
	ModelID                 string         `json:"model_id,omitempty" yaml:"model_id,omitempty"`
	Device                  string         `json:"device,omitempty" yaml:"device,omitempty"`
	PDRatio                 float64        `json:"pd_ratio,omitempty" yaml:"pd_ratio,omitempty"`
	BalancedQPS             float64        `json:"balanced_qps,omitempty" yaml:"balanced_qps,omitempty"`
	RecommendedTotalDevices int            `json:"recommended_total_devices,omitempty" yaml:"recommended_total_devices,omitempty"`
	InputParams             map[string]any `json:"input_params,omitempty" yaml:"input_params,omitempty"`
}

type RecipeV2Verification struct {
	PreflightScript string         `json:"preflight_script,omitempty" yaml:"preflight_script,omitempty"`
	SmokeScript     string         `json:"smoke_script,omitempty" yaml:"smoke_script,omitempty"`
	PerfScripts     []string       `json:"perf_scripts,omitempty" yaml:"perf_scripts,omitempty"`
	AccuracyScripts []string       `json:"accuracy_scripts,omitempty" yaml:"accuracy_scripts,omitempty"`
	ReportPath      string         `json:"report_path,omitempty" yaml:"report_path,omitempty"`
	Gates           *RecipeV2Gates `json:"gates,omitempty" yaml:"gates,omitempty"`
}

type RecipeV2Gates struct {
	MaxTTFTMS float64 `json:"max_ttft_ms,omitempty" yaml:"max_ttft_ms,omitempty"`
	MaxTPOTMS float64 `json:"max_tpot_ms,omitempty" yaml:"max_tpot_ms,omitempty"`
	MaxRTF    float64 `json:"max_rtf,omitempty" yaml:"max_rtf,omitempty"`
	MinQPS    float64 `json:"min_qps,omitempty" yaml:"min_qps,omitempty"`
}
