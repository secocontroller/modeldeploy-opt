# AscendRecipe 完整形态 `recipe.yaml` 设计方案（v2）

> 文档状态：待主会话实施  
> Schema 版本：`ascendrecipe.io/v2`  
> 目标：在「配方与部署分离」的前提下，使 `recipe.yaml` 成为支持**多部署模式（混部 / 单机 PD 分离 / 跨节点 PD 分离 / PD+KV 池化 / 可扩展 E-P-D）**、**多推理引擎（`vLLM` / `SGLang` / `MindIE`）**、**msModeling 仿真寻优闭环**与**vLLM 社区 Recipe 无损转换导入**的单一事实来源（Single Source of Truth）。

---

## 一、设计目标与四层分离架构

当前交付包已具备 `manifest.json`、`recipe.yaml`（v1 摘要版）、`config/cluster.env`、`deploy_all.sh` 与 `scripts/00..04`。v2 的演进目标是将并行策略、调度参数、引擎特性开关、环境变量、容器配置、启动入口与验收门禁完整纳入 `recipe.yaml`，彻底消除「参数散落在手写 `.sh` 中、靠正则改写」的耦合。

| 层级 | 文件 | 职责边界 | 是否允许现场修改 | 完整性校验 |
| :--- | :--- | :--- | :--- | :--- |
| **契约层** | `manifest.json` | 文件 SHA256、字节数、Schema 版本、未替换占位符清单、受限交付件标记 | 否（只读） | — |
| **配方层** | **`recipe.yaml`（v2）** | 模型、硬件要求、业务负载、预期 SLA、拓扑、角色级语义参数、引擎适配参数与环境变量 | 否（只读） | 纳入 SHA256 |
| **环境层** | `config/cluster.env` | 节点 IP、网卡、可见卡号、端口、`SHM_SIZE`、本地权重目录、离线目录等现场差异 | **是（唯一可改文件）** | 跳过 SHA256，但强制占位符门禁 |
| **执行层** | `deploy_all.sh` + `scripts/00..04` | 无状态生命周期执行器（`up / preflight / prepare / verify / status / logs / down`） | 否（只读） | 纳入 SHA256 |

### 三条核心设计原则

1. **引擎无关「语义层」与引擎专属「适配层」分离**
   - 语义层（`parallelism`、`scheduler`、`features`）使用统一字段表达 `tp / dp / pp / ep / pcp`、`max_num_seqs`、量化、投机解码、Prefix Cache 等。基线对比、SLA 评估与 **msModeling 仿真寻优**只读写语义层。
   - 适配层（`engine.type / version / entrypoint / args / config_files / script_override`）由各引擎渲染器翻译成 CLI 参数与配置文件；未建模的新特性通过有序数组 `engine.args` 原样透传。
2. **统一 `roles` 模型取代硬编码的 P/D 字段**
   - 混部、单机 PD 分离、**跨节点单实例**（例如 1 个 16 卡 Decode 实例横跨 2 台 8 卡节点）、Proxy、KV Pool（Memcache）全部由同一套 `role` 结构描述：`replicas` × `placement`。
3. **配方不可变 × 机房参数外置**
   - `recipe.yaml` 中**禁止写死具体机房 IP、网卡名、本地磁盘路径或凭证**，统一使用环境变量引用格式（如 `${PREFILL_HOST_IP}`、`${NIC_NAME}`、`${WEIGHT_DIR}`），运行期由 `config/cluster.env`（或 K8s ConfigMap / Helm values）注入。
   - **重要兼容性约定（AC-08）**：`scripts/acceptance_test.py` 会扫描导出包内所有文件并拦截 `{{[A-Z0-9_]+}}` 占位符。因此 `recipe.yaml` 的运行时变量引用**必须使用 `${VAR_NAME}`**（而非 `{{VAR_NAME}}`），把 `{{TARGET_IMAGE_URI}}` / `{{TARGET_WEIGHT_DIR}}` 保留给客户定制脱敏门禁。

---

## 二、`recipe.yaml` v2 完整 Schema 规范

### 2.1 顶层结构

```text
recipe.yaml (v2)
├── api_version       # 固定 "ascendrecipe.io/v2"
├── metadata          # 血缘、业务类型、复用边界、仿真标记、社区上游溯源
├── target            # 模型、硬件画像与规模、业务类型负载、预期 SLA
├── artifacts         # 宿主机 HDK 要求、逻辑镜像字典、逻辑权重字典（支持 P/D 异构）
├── topology          # 部署模式、Proxy 模式、KV 传输协议与拓扑连线、KV 池化
├── env               # 全局共享昇腾/引擎环境变量（可被 role.env 覆盖）
├── roles             # 核心：按角色声明实例布局、容器、语义配置、引擎适配与探活
├── simulation        # 可选：msModeling 仿真溯源与寻优结果摘要
└── verification      # 冒烟/性能/精度测试绑定与验收门禁阈值
```

### 2.2 字段明细表

#### `api_version` & `metadata`

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `api_version` | string | 是 | 固定 `"ascendrecipe.io/v2"` |
| `metadata.recipe_id` | string | 是 | 配方唯一 ID |
| `metadata.generated_at` | string | 是 | RFC3339 生成时间 |
| `metadata.source_baseline_code` | string | 是 | 来源场景基线编号 |
| `metadata.maturity` | string | 否 | `Verified-Prod` / `Verified-Lab` / `Draft` |
| `metadata.business_type` | string | 是 | `text_gen` / `image_gen` / `audio_interactive` / `video_gen` |
| `metadata.reuse_scope` | string | 是 | `general` / `customer_specific` |
| `metadata.customer_name` | string | 否 | `customer_specific` 时记录客户名称 |
| `metadata.from_simulation` | bool | 是 | 是否经过 msModeling 仿真寻优改写 |
| `metadata.upstream.source` | string | 否 | 上游来源标识，如 `"vllm-recipes"` |
| `metadata.upstream.path` | string | 否 | 上游配方路径，如 `"models/deepseek-ai/DeepSeek-V3.yaml"` |
| `metadata.upstream.ref` | string | 否 | 上游 commit / tag |
| `metadata.upstream.variant` | string | 否 | 导入时选定的社区 variant |
| `metadata.upstream.enabled_features` | `[]string` | 否 | 导入时启用的社区 feature 列表 |

#### `target`

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `target.model.name` | string | 是 | 模型名称（如 `DeepSeek-V4.1-Flash`） |
| `target.model.variant` | string | 否 | 权重制品/变体名 |
| `target.model.served_name` | string | 是 | 对外 API `--served-model-name` |
| `target.hardware.profile` | string | 是 | 硬件画像名（对齐 msModeling，如 `ATLAS_950_486T_144G`） |
| `target.hardware.chip_model` | string | 否 | 芯片型号（如 `Ascend 950DT`） |
| `target.hardware.total_nodes` | int | 是 | 总节点数 |
| `target.hardware.npus_per_node` | int | 是 | 单节点卡数 |
| `target.hardware.total_npus` | int | 是 | 集群总卡数 |
| `target.workload` | object | 是 | 按 `business_type` 区分：`text_gen` 用 `input_len`/`output_len`/`prefix_cache_hit_ratio`；`image_gen` 用 `resolution`/`steps`/`batch_images`；`audio_interactive` 用 `input_audio_sec`/`output_audio_sec`；`video_gen` 用 `resolution`/`video_duration_s`/`steps` |
| `target.sla_expected` | object | 是 | 按 `business_type` 区分：`text_gen` 用 `ttft_ms`/`tpot_ms`/`throughput_tps`/`balanced_qps`；图像/视频用 `e2e_latency_s`/`images_per_min`/`videos_per_min`；语音用 `ttfa_ms`/`rtf`/`qps` |

#### `artifacts`

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `artifacts.host_hdk.version` | string | 否 | 宿主机 HDK / 驱动与固件版本要求 |
| `artifacts.host_hdk.archive_uri` | string | 否 | HDK 归档 URI |
| `artifacts.images` | `map[string]string` | 是 | 逻辑镜像字典（如 `vllm_a5`, `sglang_a5`, `proxy`），支持角色引用 |
| `artifacts.weights` | `map[string]string` | 是 | 逻辑权重字典（如 `default`, `prefill_w`, `decode_w`），支持 P/D 异构权重 |

#### `topology`

| 字段 | 类型 | 必填 | 说明 |
| :--- | :--- | :--- | :--- |
| `topology.mode` | string | 是 | `colocated` / `pd_disaggregated` / `pd_memcache`（预留 `epd_disaggregated`） |
| `topology.proxy.mode` | string | 否 | `bundled` / `customer_provided` |
| `topology.proxy.interface_doc` | string | 否 | 客户自提供 Proxy 时指向 `docs/proxy/` 接口文档 |
| `topology.kv_transfer.protocol` | string | 否 | `mooncake` / `nixl` / `llm_datadist` / `none` |
| `topology.kv_transfer.links` | `[]object` | 否 | 角色连线声明，如 `[{ from: "prefill", to: "decode" }]` |
| `topology.kv_transfer.kv_pool` | object | 否 | `enabled` / `tier`（`DRAM` / `DRAM+SSD`）/ `dram_gb` / `nvme_device` |

#### `env`（全局环境变量）

`map[string]string`，声明所有角色共享的昇腾/通信/框架环境变量（例如 `HCCL_OP_EXPANSION_MODE`、`HCCL_BUFFSIZE`、`PYTORCH_NPU_ALLOC_CONF`、`OMP_PROC_BIND`）。任何角色的 `roles.<k>.env` 同名键自动覆盖全局值。

#### `roles.<role_key>`（核心：统一角色模型）

`<role_key>` 为逻辑角色名（典型：`colocated` / `prefill` / `decode` / `proxy` / `kv_pool`）。

| 子块 | 字段 | 说明 |
| :--- | :--- | :--- |
| 身份 | `kind` | `colocated` / `prefill` / `decode` / `proxy` / `kv_pool` / `encoder` |
| 规模与跨节点布局 | `replicas` | 同构实例副本数（默认 `1`） |
| | `placement.nodes_per_replica` | **单个实例跨越的节点数**（`1`=单机实例，`>1`=跨节点多机实例） |
| | `placement.npus_per_node` | 单节点占用卡数（Proxy 等无卡服务为 `0`） |
| | `placement.distributed_init` | `none` / `dp_rpc` / `ray` / `hccl` / `torchrun` |
| | `placement.master_host` | 跨节点协调主节点地址，如 `${DECODE_MASTER_IP}` |
| | `placement.rpc_port` | 跨节点 DP/通信端口，如 `${DP_RPC_PORT}` |
| | `placement.node_rank_env` | 多机节点编号环境变量名（默认 `"NODE_RANK"`，值由 `cluster.env` 提供） |
| 容器 | `container.image_ref` | 引用 `artifacts.images` 中的键 |
| | `container.weight_ref` | 引用 `artifacts.weights` 中的键（可选） |
| | `container.shm_size` | 如 `${SHM_SIZE}` |
| | `container.net_mode` | 默认 `"host"` |
| | `container.ulimits` | 如 `["memlock=-1:-1"]` |
| | `container.mounts` | 挂载清单，如 `["/usr/local/Ascend/driver:/usr/local/Ascend/driver", "${WEIGHT_DIR}:/models"]` |
| | `container.visible_devices` | 如 `${VISIBLE_DEVICES}` |
| | `container.docker_run_override` | 兼容历史基线：若存在非标手写 `docker run` 命令则原样保留 |
| 并行策略（语义层） | `parallelism` | `{ tp, dp, pp, ep, pcp, cp }`（整型，按需填写） |
| 调度（语义层） | `scheduler` | `{ max_num_seqs, max_num_batched_tokens, max_model_len, gpu_memory_utilization }` |
| 特性（语义层） | `features` | `{ quantization, kv_cache_dtype, enable_prefix_cache, chunked_prefill: { enabled, threshold }, moe_backend, enable_eplb, eplb_redundant_experts, engram_cpu_offload, speculative_decode: { enabled, method, num_tokens }, graph_mode, vision_enabled }` |
| 角色环境变量 | `env` | `map[string]string`，覆盖全局 `env` |
| 引擎适配层 | `engine.type` | `vllm` / `sglang` / `mindie` / `custom` |
| | `engine.version` | 引擎版本（如 `v0.35.0` / `v0.4.6-ascend`） |
| | `engine.entrypoint` | 启动命令入口（如 `vllm serve`、`python3 launch_online_dp.py`、`python3 -m sglang.launch_server`） |
| | `engine.args` | **`[]string` 有序参数数组**，透传引擎专属/Day-0 实验性参数，保证零丢失 |
| | `engine.config_files` | `[]string` 配套配置文件清单（如 `["launch_online_dp.py", "mmc-local.conf"]`） |
| | `engine.script_override` | 可选：指向交付包内历史手写脚本（如 `"02_start_prefill.sh"`），平滑兼容存量基线 |
| 探活 | `healthcheck` | `{ port, path, timeout_sec, interval_sec }` |

#### `simulation`（可选，仅 `from_simulation: true`）

记录 `engine`（`msmodeling throughput-optimizer`）、`mode`、`backend_mode`（`http` / `cli` / `mock`）、`remote_job_id`、`model_id`、`device`、`pd_ratio`、`balanced_qps`、`recommended_total_devices` 以及 `input_params` 摘要。

#### `verification`

| 字段 | 类型 | 说明 |
| :--- | :--- | :--- |
| `verification.smoke_script` | string | 相对路径（如 `tests/smoke.sh`），`04_health_check.sh` 优先调用 |
| `verification.perf_scripts` | `[]string` | 性能压测脚本与用例附件 |
| `verification.accuracy_scripts` | `[]string` | 精度评测脚本与用例附件 |
| `verification.report_path` | string | 默认 `"verify_report.json"` |
| `verification.gates` | object | 验收门禁阈值（如 `max_ttft_ms`、`max_tpot_ms`、`max_rtf`、`min_qps`） |

---

## 三、典型场景完整 YAML 示例

### 示例 1：跨节点 PD 分离 + KV 池化 + `vLLM`（Decode 单实例跨 2 节点 16 卡）

```yaml
api_version: "ascendrecipe.io/v2"
metadata:
  recipe_id: "RCP-BL-DSV41F-950DT-3N24C-MEM-001"
  generated_at: "2026-12-29T12:00:00Z"
  source_baseline_code: "BL-DSV41F-950DT-2N16C-MEM-002"
  maturity: "Verified-Prod"
  business_type: "text_gen"
  reuse_scope: "general"
  from_simulation: true

target:
  model:
    name: "DeepSeek-V4.1-Flash"
    variant: "DeepSeek-V4.1-Flash-FP8"
    served_name: "dsv41"
  hardware:
    profile: "ATLAS_950_486T_144G"
    chip_model: "Ascend 950DT"
    total_nodes: 3
    npus_per_node: 8
    total_npus: 24
  workload:
    input_len: 32768
    output_len: 1024
    prefix_cache_hit_ratio: 0.5
  sla_expected:
    ttft_ms: 138.0
    tpot_ms: 9.1
    throughput_tps: 4608.0
    balanced_qps: 4.5

artifacts:
  host_hdk:
    version: "HDK 25.2.RC1 (Driver 25.2.RC1 / Firmware 7.7.0.1)"
    archive_uri: "obs://ascend-releases/hdk/25.2.RC1/Ascend-hdk-950-driver_firmware.tar.gz"
  images:
    vllm_a5: "quay.io/ascend/vllm-ascend:v0.35.0-a5"
    proxy: "quay.io/ascend/vllm-ascend:v0.35.0-a5"
  weights:
    default: "obs://models/DeepSeek-V4.1-Flash-FP8"

topology:
  mode: "pd_memcache"
  proxy:
    mode: "bundled"
  kv_transfer:
    protocol: "mooncake"
    links:
      - from: "prefill"
        to: "decode"
    kv_pool:
      enabled: true
      tier: "DRAM+SSD"
      dram_gb: 512
      nvme_device: "${DEDICATED_NVME_DEVICE}"

env:
  HCCL_OP_EXPANSION_MODE: "CCU_SCHED"
  HCCL_BUFFSIZE: "1600"
  PYTORCH_NPU_ALLOC_CONF: "expandable_segments:True"
  OMP_PROC_BIND: "false"

roles:
  prefill:
    kind: "prefill"
    replicas: 1
    placement:
      nodes_per_replica: 1
      npus_per_node: 8
      distributed_init: "dp_rpc"
    container:
      image_ref: "vllm_a5"
      weight_ref: "default"
      shm_size: "${SHM_SIZE}"
      net_mode: "host"
      ulimits: ["memlock=-1:-1"]
      visible_devices: "${VISIBLE_DEVICES}"
      mounts:
        - "/usr/local/Ascend/driver:/usr/local/Ascend/driver"
        - "${WEIGHT_DIR}:/models"
    parallelism: { tp: 4, dp: 2, pp: 1, ep: 8, pcp: 1 }
    scheduler:
      max_num_seqs: 64
      max_num_batched_tokens: 16384
      max_model_len: 36864
      gpu_memory_utilization: 0.90
    features:
      quantization: "FP8"
      kv_cache_dtype: "fp8"
      enable_prefix_cache: true
      chunked_prefill: { enabled: true, threshold: 8192 }
      moe_backend: "deep_gemm"
    env:
      VLLM_USE_FASTOKENS: "1"
    engine:
      type: "vllm"
      version: "v0.35.0"
      entrypoint: "python3 launch_online_dp.py"
      args:
        - "--kv-transfer-config"
        - '{"kv_connector":"MooncakeStoreConnector","kv_role":"kv_producer"}'
      config_files: ["launch_online_dp.py", "mmc-local.conf"]
    healthcheck: { port: "${SERVICE_PORT}", path: "/health", timeout_sec: 600, interval_sec: 5 }

  decode:
    kind: "decode"
    replicas: 1
    placement:
      nodes_per_replica: 2
      npus_per_node: 8
      distributed_init: "dp_rpc"
      master_host: "${DECODE_MASTER_IP}"
      rpc_port: "${DP_RPC_PORT}"
      node_rank_env: "NODE_RANK"
    container:
      image_ref: "vllm_a5"
      weight_ref: "default"
      shm_size: "${SHM_SIZE}"
      net_mode: "host"
      ulimits: ["memlock=-1:-1"]
      visible_devices: "${VISIBLE_DEVICES}"
      mounts:
        - "/usr/local/Ascend/driver:/usr/local/Ascend/driver"
        - "${WEIGHT_DIR}:/models"
    parallelism: { tp: 2, dp: 8, pp: 1, ep: 16 }
    scheduler:
      max_num_seqs: 128
      max_model_len: 36864
      gpu_memory_utilization: 0.92
    features:
      quantization: "FP8"
      kv_cache_dtype: "fp8"
      speculative_decode: { enabled: true, method: "mtp", num_tokens: 5 }
      graph_mode: "FULL_DECODE_ONLY"
      enable_eplb: true
    engine:
      type: "vllm"
      version: "v0.35.0"
      entrypoint: "python3 launch_online_dp.py"
      args:
        - "--kv-transfer-config"
        - '{"kv_connector":"MooncakeStoreConnector","kv_role":"kv_consumer"}'
      config_files: ["launch_online_dp.py", "mmc-local.conf"]
    healthcheck: { port: "${SERVICE_PORT}", path: "/health", timeout_sec: 600, interval_sec: 5 }

  proxy:
    kind: "proxy"
    replicas: 1
    placement: { nodes_per_replica: 1, npus_per_node: 0, distributed_init: "none" }
    container: { image_ref: "proxy", net_mode: "host" }
    engine:
      type: "custom"
      entrypoint: "python3 proxy_router.py"
      args:
        - "--prefill-hosts"
        - "${PREFILL_HOSTS}"
        - "--decode-hosts"
        - "${DECODE_HOSTS}"
        - "--port"
        - "${PROXY_PORT}"
    healthcheck: { port: "${PROXY_PORT}", path: "/healthcheck", timeout_sec: 120, interval_sec: 5 }

simulation:
  engine: "msmodeling throughput-optimizer"
  mode: "pd_ratio"
  backend_mode: "http"
  model_id: "DeepSeek-V4.1-Flash"
  device: "ATLAS_950_486T_144G"
  pd_ratio: 1.0
  balanced_qps: 4.5
  recommended_total_devices: 24

verification:
  report_path: "verify_report.json"
  gates:
    max_ttft_ms: 160.0
    max_tpot_ms: 10.0
```

### 示例 2：PD 分离 + `SGLang`（语义层保持一致，仅切换 `engine` 块）

```yaml
roles:
  prefill:
    kind: "prefill"
    replicas: 1
    placement: { nodes_per_replica: 1, npus_per_node: 8, distributed_init: "hccl" }
    container: { image_ref: "sglang_a5", weight_ref: "default", shm_size: "${SHM_SIZE}" }
    parallelism: { tp: 4, dp: 2, ep: 8 }
    scheduler: { max_num_seqs: 64, max_model_len: 32768, gpu_memory_utilization: 0.88 }
    features: { quantization: "FP8", enable_prefix_cache: true }
    engine:
      type: "sglang"
      version: "v0.4.6-ascend"
      entrypoint: "python3 -m sglang.launch_server"
      args:
        - "--disaggregation-mode"
        - "prefill"
        - "--disaggregation-transfer-backend"
        - "mooncake"
        - "--enable-dp-attention"
    healthcheck: { port: "${SERVICE_PORT}", path: "/health" }
```

### 示例 3：从 `vllm-project/recipes` 导入的单角色混部配方

```yaml
api_version: "ascendrecipe.io/v2"
metadata:
  recipe_id: "RCP-IMPORT-DSV3-FP8"
  generated_at: "2026-12-29T12:00:00Z"
  source_baseline_code: "BL-DSV3-950PR-IMPORT-DRAFT"
  maturity: "Draft"
  business_type: "text_gen"
  reuse_scope: "general"
  from_simulation: false
  upstream:
    source: "vllm-recipes"
    path: "models/deepseek-ai/DeepSeek-V3.yaml"
    variant: "fp8"
    enabled_features: ["reasoning", "tool_calling"]

target:
  model: { name: "DeepSeek-V3", variant: "fp8", served_name: "deepseek-v3" }
  hardware: { profile: "ATLAS_950_486T_128G", total_nodes: 1, npus_per_node: 8, total_npus: 8 }
  workload: { input_len: 4096, output_len: 1024 }
  sla_expected: { ttft_ms: 0, tpot_ms: 0, throughput_tps: 0 }

artifacts:
  images:
    vllm_a5: "quay.io/ascend/vllm-ascend:v0.35.0-a5"
  weights:
    default: "https://huggingface.co/deepseek-ai/DeepSeek-V3"

topology:
  mode: "colocated"

env:
  HCCL_OP_EXPANSION_MODE: "CCU_SCHED"
  PYTORCH_NPU_ALLOC_CONF: "expandable_segments:True"

roles:
  colocated:
    kind: "colocated"
    replicas: 1
    placement: { nodes_per_replica: 1, npus_per_node: 8, distributed_init: "none" }
    container: { image_ref: "vllm_a5", weight_ref: "default", shm_size: "${SHM_SIZE}" }
    parallelism: { tp: 8, dp: 1 }
    scheduler: { max_model_len: 65536 }
    features: { quantization: "FP8", kv_cache_dtype: "fp8" }
    engine:
      type: "vllm"
      version: "v0.35.0"
      entrypoint: "vllm serve"
      args:
        - "--trust-remote-code"
        - "--enable-auto-tool-choice"
        - "--tool-call-parser"
        - "deepseek_v3"
        - "--reasoning-parser"
        - "deepseek_r1"
    healthcheck: { port: "${SERVICE_PORT}", path: "/health" }
```

---

## 四、vLLM 社区 Recipe（`vllm-project/recipes`）兼容性与导入方案

### 4.1 定位关系

社区 Recipe 是「**多组合模板**」（单份 YAML 内含多个 `variants`、`features`、`hardware_overrides`），而 `AscendRecipe v2` 是「**实例化场景配方**」（锁定模型、硬件、负载、SLA 与拓扑）。在选定社区配方中的 `(variant, enabled_features)` 后，它等价于 **`AscendRecipe v2` 中 `topology.mode: colocated` + `engine.type: vllm` 的子集**，可实现高精度、零参数丢失的转换导入。

### 4.2 字段映射表

| `vllm-project/recipes` 字段 | → `AscendRecipe v2` 映射 | 说明 |
| :--- | :--- | :--- |
| `meta.title` / `meta.slug` | `target.model.name` + `metadata.upstream.path` | 自动记录上游出处 |
| 选定的 `variants.<k>.precision` | `target.model.variant` + `roles.colocated.features.quantization` | 支持 FP8 / BF16 / INT8 / MXFP4 |
| `base_args` + `variants.<k>.extra_args` + `features.*.args` | **双轨解析**（见 4.3） | 已知参数结构化，未知参数原样透传 |
| `base_env` + `features.*.env` | `env` / `roles.colocated.env` | 过滤 `CUDA_*` / `ROCM_*` / `VLLM_ROCM_*` 等非昇腾变量，叠加默认昇腾 `HCCL_*` |
| `hardware_overrides` | 仅提取通用/架构无关项，或忽略 GPU 专属项 | 昇腾设备由平台 `target.hardware.profile` 显式指定 |
| 缺失字段（SLA、HDK、PD 拓扑） | 标记 `maturity: Draft`、`publish_status: unpublished` | 后续通过 msModeling 仿真寻优或实测回填 SLA 后转 `Verified-Prod` |

### 4.3 双轨 CLI 参数解析规则（零信息丢失）

导入器按顺序消费社区展开后的 `args` 数组：

1. **提取到语义层（并从 `engine.args` 中移除避免重复）**：
   - `--tensor-parallel-size` / `-tp` → `parallelism.tp`
   - `--data-parallel-size` / `-dp` → `parallelism.dp`
   - `--pipeline-parallel-size` / `-pp` → `parallelism.pp`
   - `--enable-expert-parallel` → `parallelism.ep` 标记
   - `--max-model-len` → `scheduler.max_model_len`
   - `--max-num-seqs` → `scheduler.max_num_seqs`
   - `--max-num-batched-tokens` → `scheduler.max_num_batched_tokens`
   - `--gpu-memory-utilization` → `scheduler.gpu_memory_utilization`
   - `--kv-cache-dtype` → `features.kv_cache_dtype`
   - `--quantization` → `features.quantization`
   - `--enable-prefix-caching` → `features.enable_prefix_cache: true`
   - `--enable-chunked-prefill` → `features.chunked_prefill.enabled: true`
   - `--speculative-config` → `features.speculative_decode`
2. **原样透传到 `roles.colocated.engine.args`**：
   - 所有其余参数（如 `--trust-remote-code`、`--reasoning-parser`、`--tool-call-parser`、`--hf-overrides`、`--enable-auto-tool-choice`、Day-0 新增标志）保持原始顺序写入 `engine.args`。

---

## 五、`modbaselib` 代码实施蓝图

> 注：当前 `go.mod` 尚未引入 YAML 依赖（仅含 `modernc.org/sqlite`）。Phase 1 可先用确定性 YAML 输出函数（零新增依赖），或直接 `go get gopkg.in/yaml.v3`（Phase 3 解析社区 YAML 时必需）。

### 5.1 建议新增/修改文件

| 文件 | 变更类型 | 职责 |
| :--- | :--- | :--- |
| `internal/model/recipe_v2.go` | 新增 | 定义 `RecipeV2`、`RecipeV2Metadata`、`RecipeV2Upstream`、`RecipeV2Target`、`RecipeV2Artifacts`、`RecipeV2Topology`、`RecipeV2Role`、`RecipeV2Placement`、`RecipeV2Engine` 等结构体（同时带 `json` 与 `yaml` tag） |
| `internal/engine/recipe_v2.go` | 新增 | 实现 `BuildRecipeV2(recipe *model.DeploymentRecipe, baseline *model.ScenarioBaseline) *model.RecipeV2` 和 `MarshalRecipeV2YAML(...)`，从现有 `DeploymentRecipe` + `ParallelConfig` + `BundleDeployContext` 组装完整 v2 结构 |
| `internal/engine/recipe_generator.go` | 修改 | 将 `buildRecipeYAML` 切换为调用 `BuildRecipeV2` + `MarshalRecipeV2YAML`；`manifest.json` 继续对 `recipe.yaml` 做 SHA256 校验 |
| `internal/engine/engine_renderer.go` | 新增（Phase 2） | 定义 `EngineRenderer` 接口，提供 `VLLMRenderer`、`SGLangRenderer`、`MindIERenderer`、`ScriptOverrideRenderer`，由 `RecipeV2Role` 渲染 `02_start_<role>.sh` 与 `docker run` 命令 |
| `internal/engine/sim_apply.go` | 修改（Phase 2） | 仿真寻优结果优先写回 `RecipeV2.Roles[k].Parallelism` / `Scheduler`，再由 `EngineRenderer` 重绘脚本（保留旧基线正则兜底） |
| `internal/engine/vllm_recipe_importer.go` | 新增（Phase 3） | 解析 `vllm-project/recipes` YAML + 选定 `(variant, features)`，输出 `RecipeV2` 与 `Draft` 状态的 `ScenarioBaseline` |
| `internal/engine/bundle_contract_test.go` | 修改 | 扩展断言：`recipe.yaml` 包含 `api_version: "ascendrecipe.io/v2"`、`roles`、`parallelism`、`engine`、`env`、`verification`，且全包仍满足 0 个 `{{...}}` 占位符 |

### 5.2 分阶段实施计划

- **Phase 1（最小闭环，零破坏）**
  - 新增 `internal/model/recipe_v2.go` 与 `internal/engine/recipe_v2.go`。
  - 升级 `buildRecipeYAML` 输出完整的 `recipe.yaml v2`（把现有基线已有的 `ParallelConfig`、角色镜像/权重、环境变量、启动脚本与 `config_files` 全部结构化写入；历史手写脚本通过 `engine.script_override` 标记）。
  - 保留 `scripts/00..04` 与现有 14 项验收行为完全不变。
  - 更新 `bundle_contract_test.go`，验证导出的真实基线包（混部、PD 分离、Memcache、客户定制）。
- **Phase 2（多引擎渲染器 & 仿真结构化改写）**
  - 引入 `EngineRenderer`（`vLLM` / `SGLang` / `MindIE`），新建基线时可从结构化 `roles` 自动生成启动脚本。
  - `sim_apply.go` 改为修改 `RecipeV2.Roles` 语义层并重新渲染，逐步替代脆弱的 Shell 正则。
  - `scripts/02_run_containers.sh` / `03_start_services.sh` 原生支持 `placement.nodes_per_replica > 1` + `NODE_RANK` 跨节点拉起。
- **Phase 3（社区 vLLM Recipe 导入）**
  - 引入 `gopkg.in/yaml.v3`，实现 `POST /api/v1/baselines/import/vllm-recipe`。
  - 前端基线库增加「从 vLLM Recipe 导入」入口：粘贴 YAML → 选择 `variant` & `features` → 预览生成的 `RecipeV2` → 一键入库为 `Draft` 基线。

---

## 六、验证与验收标准

1. **契约完整性**：
   - `go vet ./...`、`go test -v ./...`、`go build -o ./bin/modbaselib ./cmd/server` 全部通过。
   - 导出包内 `recipe.yaml` 可被标准 YAML 解析器无错解析，且包含 `api_version: "ascendrecipe.io/v2"`、`metadata`、`target`、`artifacts`、`topology`、`env`、`roles`。
   - `manifest.json` 覆盖 `recipe.yaml` 在内的所有不可变文件 SHA256，篡改 `recipe.yaml` 后 `./deploy_all.sh preflight --dry-run` 必须失败阻断。
2. **占位符规范**：
   - 通用基线导出包全文件匹配 `\{\{[A-Z0-9_]+\}\}` 结果必须为 **0**（运行期变量一律用 `${VAR_NAME}`）。
   - 客户定制基线（如 `BL-HY41F-950DT-2N16C-PD-008`）未替换脱敏项时，`manifest.json` 必须正确标记 `has_unreplaced_placeholders: true` 且 `preflight` 阻断退出。
3. **跨模式与跨引擎单测**：
   - 单测覆盖：混部 `vLLM`、跨节点 PD 分离 + KV 池化 `vLLM`、PD 分离 `SGLang`、`script_override` 历史脚本兼容、以及（Phase 3）社区 Recipe 双轨参数无损转换。
4. **回归门禁**：
   - `python3 scripts/acceptance_test.py` 保持 **14/14 PASS**（`AC-01`..`AC-14`）。
