# 昇腾模型推理基线库系统（ModBaseLib）系统详细设计文档

> **文档版本**：v1.3（历经 3 轮架构与工程 Review 迭代完善）  
> **技术栈**：Backend: Golang 1.24 + SQLite (`modernc.org/sqlite`, 纯 Go 零 CGO) ｜ Frontend: Pure HTML5 + Vue 3 (本地化零构建部署)

---

## 1. 系统总体架构设计

系统采用 **单二进制单体分层架构（Single-Binary Modular Monolith）**，兼顾商用级可维护性与一线交付现场的“零依赖、一键部署”要求：

```
┌────────────────────────────────────────────────────────────────────────────┐
│                     Frontend (HTML5 + Vue 3 Local SPA)                     │
│  [场景推荐与配方工作台] [基线库全景] [模型档案] [交付件中心] [验证回流闭环]  │
└────────────────────────────────────┬───────────────────────────────────────┘
                                     │ HTTP / JSON + Tar.Gz Stream
┌────────────────────────────────────▼───────────────────────────────────────┐
│                     Golang HTTP Server (net/http stdlib)                   │
│  ┌─────────────────────┐  ┌──────────────────────┐  ┌───────────────────┐ │
│  │  REST API Handlers  │  │   Static UI Server   │  │ Bundle Exporter   │ │
│  │  (CRUD/Match/Fork)  │  │   (/web assets)      │  │ (.tar.gz stream)  │ │
│  └──────────┬──────────┘  └──────────────────────┘  └─────────┬─────────┘ │
│             │                                                  │           │
│  ┌──────────▼──────────────────────────────────────────────────▼─────────┐ │
│  │                        Core Domain Engines                             │ │
│  │  ┌────────────────────────────────┐  ┌──────────────────────────────┐ │ │
│  │  │  Baseline Matching & Gap Engine │  │  Ascend Recipe Generator     │ │ │
│  │  │  (6-Dim Weighted Scoring +     │  │  (Param Adaptation + Multi-  │ │ │
│  │  │   Hard/Soft Constraints + Risk)│  │   Role Commands + Verify Sh) │ │ │
│  │  └────────────────────────────────┘  └──────────────────────────────┘ │ │
│  └──────────────────────────────────┬────────────────────────────────────┘ │
│                                     │                                      │
│  ┌──────────────────────────────────▼────────────────────────────────────┐ │
│  │                  Repository & Schema Migration Layer                   │ │
│  │         SQLite (WAL Mode, Foreign Keys ON, Auto Seed on Init)          │ │
│  └───────────────────────────────────────────────────────────────────────┘ │
└────────────────────────────────────────────────────────────────────────────┘
```

### 技术选型考量
- **Golang 标准库 `net/http`（Go 1.22+ 增强路由）**：无需沉重框架，支持 `GET /api/v1/baselines/{id}` 路径参数、高并发低内存、编译产物仅单一可执行文件。
- **SQLite（`modernc.org/sqlite`）**：纯 Go 实现，无 CGO 交叉编译痛点；开启 `PRAGMA journal_mode=WAL` 与 `PRAGMA foreign_keys=ON`，满足团队并发读与中小规模并发写入。
- **HTML5 + Vue 3（本地化 `vue.global.prod.js`）**：无需 Node.js / Vite 构建环境，后端直接静态托管，确保在客户内网/隔离机房也能零依赖打开。

---

## 2. 数据库详细设计（SQLite Schema）

共设计 **6 张核心业务表**，兼顾强结构化检索字段与复杂 JSON 扩展属性：

### 2.1 `models`（模型档案表）
| 字段 | 类型 | 说明 |
| :--- | :--- | :--- |
| `id` | INTEGER PK | 主键 |
| `code` | TEXT UNIQUE | 模型唯一编码，如 `deepseek-v4.1-flash` |
| `name` | TEXT | 展示名称，如 `DeepSeek-V4.1-Flash` |
| `family` | TEXT | 模型家族，如 `DeepSeek` / `Qwen` / `Llama` |
| `repo_id` | TEXT | 开源仓库 ID，如 `deepseek-ai/DeepSeek-V4.1-Flash-1017` |
| `task_type` | TEXT | `LLM` / `VLM` / `Reasoning` / `Code` / `MultiModal` |
| `arch_type` | TEXT | `MoE` / `Encoder-Decoder MoE` / `Dense` |
| `total_params_b` | REAL | 总参数量（B），如 `552.0` |
| `active_params_b` | REAL | Decode 激活参数量（B），如 `16.0` |
| `prefill_active_params_b` | REAL | Prefill 激活参数量（B），如 `8.0` |
| `num_layers` | INTEGER | Transformer 层数 |
| `hidden_size` | INTEGER | 隐层维度 |
| `attention_type` | TEXT | `MLA` / `Two-tier Sparse MLA` / `GQA` / `MHA` |
| `max_context_len` | INTEGER | 最大上下文长度，如 `1048576` |
| `num_experts` | INTEGER | 总专家数（Dense 为 0） |
| `active_experts` | INTEGER | 单 Token 激活专家数 |
| `kv_bytes_per_token` | INTEGER | 单 Token 全局 KV 占用估算（Bytes） |
| `has_vision_tower` | INTEGER | 是否包含视觉编码器 (0/1) |
| `has_engram_memory` | INTEGER | 是否包含 Engram 外挂记忆 (0/1) |
| `engram_size_gb` | REAL | Engram 内存表大小（GB） |
| `spec_decode_method` | TEXT | 支持的投机解码方案，如 `DSpark` / `MTP` / `Eagle` |
| `tokenizer_mode` | TEXT | Tokenizer 模式，如 `deepseek_v41` |
| `reasoning_parser` | TEXT | 思维链解析器 |
| `tool_call_parser` | TEXT | 工具调用解析器 |
| `variants_json` | TEXT (JSON) | 量化变体清单（`name`, `checkpoint`, `quant_format`, `disk_gb`, `min_vram_gb`, `recommended_chips`, `notes`） |
| `architecture_notes` | TEXT | 架构特性、采样建议与适配注意事项 |
| `created_at` / `updated_at` | TEXT | ISO8601 时间戳 |

### 2.2 `hardware_profiles`（昇腾硬件规格参考表）
| 字段 | 类型 | 说明 |
| :--- | :--- | :--- |
| `id` | INTEGER PK | 主键 |
| `chip_model` | TEXT UNIQUE | 芯片型号，如 `Ascend 950PR` / `Ascend 950DT` / `Ascend 910C` / `Ascend 910B2` / `Ascend 910B3` |
| `chip_series` | TEXT | 代际系列，如 `A5` / `A3` / `A2` |
| `form_factor` | TEXT | 典型节点形态，如 `Atlas 850 / Atlas 950 SuperPoD` |
| `hbm_per_npu_gb` | INTEGER | 单卡 HBM 显存（GB） |
| `npus_per_node` | INTEGER | 单节点标准卡数（8 或 16） |
| `intra_node_interconnect` | TEXT | 节点内互联（`UB / HCCS`） |
| `inter_node_interconnect` | TEXT | 节点间互联（`RoCE v2 400G` / `UB SuperPoD`） |
| `supported_quants` | TEXT (JSON) | 硬件原生/高效支持的量化精度（如 `["MXFP4","MXFP8","FP8","W4A8","BF16"]`） |
| `fp8_native` | INTEGER | 是否原生支持 FP8/MXFP4 算力 (0/1) |
| `notes` | TEXT | 硬件选型与已知差异说明（如 36 vs 28 Cube cores） |

### 2.3 `scenario_baselines`（场景基线核心表）
| 字段 | 类型 | 说明 |
| :--- | :--- | :--- |
| `id` | INTEGER PK | 主键 |
| `code` | TEXT UNIQUE | 基线编号，如 `BL-DSV41F-950PR-2N16C-PD-001` |
| `title` | TEXT | 基线标题 |
| `model_id` | INTEGER FK | 关联 `models.id` |
| `model_variant` | TEXT | 使用的权重变体，如 `FP8 (1214)` / `W4A8 (Ascend)` |
| `version` | TEXT | 基线版本，如 `v1.2` |
| `maturity` | TEXT | `Verified-Prod` / `Verified-Lab` / `Draft` / `Deprecated` |
| `parent_baseline_id` | INTEGER NULL | 派生自哪条父基线（用于二次优化血缘追溯） |
| `optimization_diff` | TEXT | 相对父基线的核心优化点说明 |
| `chip_model` | TEXT | 芯片型号，如 `Ascend 950PR` |
| `node_form_factor` | TEXT | 节点形态，如 `Atlas 950 SuperPoD` / `Atlas 850` |
| `node_count` | INTEGER | 节点数 |
| `npus_per_node` | INTEGER | 单节点卡数 |
| `total_npus` | INTEGER | 总卡数 |
| `interconnect` | TEXT | 实际互联类型 |
| `host_dram_gb` | INTEGER | 单节点主机内存要求（GB） |
| `nvme_ssd_required` | INTEGER | 是否要求独立 NVMe SSD (0/1) |
| `engine_name` | TEXT | 推理引擎：`vLLM-Ascend` / `MindIE` / `SGLang-Ascend` |
| `engine_version` | TEXT | 引擎版本，如 `v0.35.0rc1-a5` / `MindIE 2.0.RC2` |
| `cann_version` | TEXT | CANN 版本，如 `CANN 9.3.0` |
| `hdk_version` | TEXT | 驱动/固件版本 |
| `scenario_tag` | TEXT | 业务场景标签，如 `长文本Agentic` / `低时延对话` / `高吞吐RAG` / `多模态理解` |
| `input_len_avg` | INTEGER | 平均输入 Token 数（如 `16384`） |
| `input_len_p95` | INTEGER | P95 输入 Token 数 |
| `output_len_avg` | INTEGER | 平均输出 Token 数（如 `1024`） |
| `output_len_p95` | INTEGER | P95 输出 Token 数 |
| `concurrency` | INTEGER | 基准并发数 |
| `qps` | REAL | 基准 QPS |
| `prefix_cache_hit_ratio` | REAL | 前缀缓存命中率 (0.0~1.0) |
| `multimodal_enabled` | INTEGER | 是否开启视觉/多模态输入 (0/1) |
| `deploy_mode` | TEXT | `Colocated` / `PD-Disaggregated` / `PD-Memcache` |
| `topology_summary` | TEXT | 拓扑摘要，如 `1P1D (P: DP8/TP1 + D: DP8/TP1)` |
| `quantization` | TEXT | 量化精度，如 `MXFP4/MXFP8` / `W4A8` / `W8A8` / `BF16` |
| `kv_cache_dtype` | TEXT | KV Cache 精度，如 `fp8` / `bf16` |
| `parallel_config_json` | TEXT (JSON) | 结构化并行与角色配置（P/D 节点数、TP/DP/EP/PCP、max_num_seqs、max_num_batched_tokens、spec_decode、eplb、engram_offload 等） |
| `kv_transfer_protocol` | TEXT | KV 传输协议，如 `MooncakeConnectorV2` / `AscendStoreConnector` / `None` |
| `ttft_avg_ms` / `ttft_p90_ms` / `ttft_p99_ms` | REAL | 实测 TTFT（ms） |
| `tpot_avg_ms` / `tpot_p90_ms` / `tpot_p99_ms` | REAL | 实测 TPOT（ms） |
| `throughput_per_npu_tps` | REAL | 单卡输出吞吐（tokens/s/NPU） |
| `total_throughput_tps` | REAL | 整群输出吞吐（tokens/s） |
| `hbm_peak_gb` | REAL | 单卡峰值 HBM 占用（GB） |
| `accuracy_json` | TEXT (JSON) | 精度基线（如 `{"GSM8K": 97.4, "GPQA": 91.2, "baseline_diff": "-0.2%"}`） |
| `stability_hours` | INTEGER | 长稳压测通过时长（小时） |
| `image_uri` | TEXT | 容器镜像地址（含 Tag/Digest） |
| `weight_uri` | TEXT | 权重仓库或路径规范 |
| `owner_fde` | TEXT | 贡献/维护 FDE |
| `project_source` | TEXT | 来源项目/标杆编号 |
| `summary` | TEXT | 核心设计亮点与适用边界摘要 |
| `created_at` / `updated_at` | TEXT | 时间戳 |

### 2.4 `deliverables`（交付件仓库表）
| 字段 | 类型 | 说明 |
| :--- | :--- | :--- |
| `id` | INTEGER PK | 主键 |
| `baseline_id` | INTEGER FK | 关联 `scenario_baselines.id`（级联删除） |
| `category` | TEXT | `prereq` / `env` / `startup_prefill` / `startup_decode` / `startup_colocated` / `proxy_router` / `kv_pool` / `smoke_test` / `sla_benchmark` / `accuracy_eval` / `runbook` |
| `title` | TEXT | 交付件展示标题 |
| `filename` | TEXT | 导出文件名，如 `01_start_prefill.sh`, `04_verify_sla.sh` |
| `format` | TEXT | `bash` / `yaml` / `json` / `python` / `markdown` |
| `content` | TEXT | 完整可执行/可复制内容 |
| `description` | TEXT | 使用说明与注意事项 |
| `sort_order` | INTEGER | 排序权重 |
| `updated_at` | TEXT | 更新时间 |

### 2.5 `validation_runs`（新环境验证与验收记录表）
| 字段 | 类型 | 说明 |
| :--- | :--- | :--- |
| `id` | INTEGER PK | 主键 |
| `baseline_id` | INTEGER FK | 基于哪条历史基线验证 |
| `project_name` | TEXT | 新项目名称 |
| `tester` | TEXT | 执行 FDE |
| `target_chip` | TEXT | 实际验证硬件芯片 |
| `target_nodes` / `target_npus` | INTEGER | 实际验证规模 |
| `workload_desc` | TEXT | 实际验证负载（如 `16K+1K @ c=32`） |
| `target_ttft_ms` / `target_tpot_ms` | REAL | 目标 SLA 阈值 |
| `measured_ttft_p90_ms` / `measured_tpot_p90_ms` | REAL | 实测 P90 SLA |
| `measured_throughput_tps` | REAL | 实测总吞吐 |
| `accuracy_pass` | INTEGER | 精度回归是否通过 (0/1) |
| `sla_verdict` | TEXT | `PASS` / `CONDITIONAL` / `FAIL`（后端自动计算） |
| `notes` | TEXT | 现场发现的问题、调优日志与结论 |
| `promoted_baseline_id` | INTEGER NULL | 若经二次优化并回流入库，记录新生成的基线 ID |
| `created_at` | TEXT | 验证时间 |

---

## 3. 智能匹配与推荐评分算法设计（Matcher Engine）

当用户在“场景推荐部署生成入口”提交需求 `RecommendRequest`：
- `model_query`（模型 ID 或关键字，如 `DeepSeek-V4.1-Flash`）
- `chip_model`（如 `Ascend 950PR`）、`node_count`（如 `2`）、`total_npus`（如 `16`）
- `input_len`（如 `16384`）、`output_len`（如 `1024`）、`concurrency`（可选）、`prefix_cache_hit_ratio`（可选）
- `target_ttft_ms`（如 `150`）、`target_tpot_ms`（如 `10`）、`target_throughput_tps`（可选）
- 可选过滤/偏好：`engine_name`、`deploy_mode`、`quantization`、`multimodal_enabled`

### 3.1 六维加权综合匹配模型（总分 100 分）
1. **模型匹配度（权重 30%）**：
   - 精确匹配同一模型：30 分；
   - 同模型家族且架构相同（如均是 MoE MLA）：18 分；
   - 同任务类型且参数量级接近（±50%）：8 分；
   - 不匹配模型默认过滤（除非开启“跨模型参考”）。
2. **硬件平台与芯片代际匹配度（权重 20%）**：
   - 芯片完全一致（如 `950PR == 950PR`）：20 分；
   - 同代际亲缘芯片（如 `950PR` ↔ `950DT` 均属 A5 架构，原生 FP8/MXFP4 算子高度兼容）：17 分；
   - 跨代际但同为昇腾（如 `950PR` ↔ `910C`）：10 分；`950PR` ↔ `910B`：6 分。
3. **资源规模与拓扑匹配度（权重 15%）**：
   - `total_npus` 与 `node_count` 完全一致：15 分；
   - 卡数相同但节点数不同（如 1×16 vs 2×8）：11 分；
   - 卡数呈 2 倍/半数伸缩关系（可线性扩缩 DP/PD 副本）：9 分；
   - 其他按 `15 * exp(-|log2(req_npus / bl_npus)|)` 平滑衰减。
4. **负载特征匹配度（权重 15%）**：
   - 输入长度匹配（权重 9%）：基于对数距离 `9 * exp(-|log2((req_in+1)/(bl_in+1))| * 0.7)`，兼顾短文本与 16K/32K/128K 长文本的量级差异；
   - 输出长度匹配（权重 6%）：同理对数距离衰减。
5. **SLA 达标度与余量匹配（权重 15%）**：
   - TTFT（权重 7.5%）：若基线 `ttft_p90_ms <= target_ttft_ms`，满分 7.5；若超出但 ≤ 1.3x，线性给 4~7 分并标记 `SLIGHT_GAP`；若超出 > 1.3x，低分并标记 `SLA_RISK`；
   - TPOT（权重 7.5%）：同理判定 `tpot_p90_ms <= target_tpot_ms`。
6. **可选偏好与基线成熟度加分（权重 5%）**：
   - 指定引擎/部署模式一致：+3 分；
   - `Verified-Prod` 成熟度：+2 分，`Verified-Lab`：+1 分。

### 3.2 差距分析（Gap Analysis）与风险引擎
对每条候选基线，自动生成结构化的 `gaps[]` 与 `tuning_hints[]`：
- **硬件亲缘差异**：例如目标 `Ascend 950PR` 匹配到 `Ascend 950DT` 基线 → 提示“同属 A5 架构，镜像与 MXFP4/FP8 算子可复用，需核验 950PR 的 Cube Core 数量（36 vs 28）与 HBM 容量，并确认 `moe_backend`（Atlas 850 用 `deep_gemm_mega_moe`，SuperPoD 可开 `deep_gemm_mega_moe_opt`）”。
- **上下文长度外推**：若目标 `input_len + output_len > 基线 max_model_len` → 自动在生成配方中上调 `--max-model-len`，并计算额外 KV Cache 显存增量，预警是否需要启用 `chunked_prefill` 或 `Memcache DRAM/SSD 池化`。
- **SLA 严苛度差距**：若目标 `TTFT < 150ms` 或 `TPOT < 10ms` 严于历史基线实测值 → 给出具体昇腾调优抓手（如：TTFT 紧张时建议开启 PD 分离 / 增加 Prefill DP / 启用 Prefix Cache + Memcache / 开启 `fastokens`；TPOT 紧张时建议开启 DSpark/MTP 投机解码 / 启用 `deep_gemm_mega_moe_opt` / 压低 Decode `--max-num-seqs` / 启用 ACLGraph 捕获）。

---

## 4. 部署配方生成引擎设计（Recipe Generator）

参考 `https://recipes.vllm.ai/deepseek-ai/DeepSeek-V4.1-Flash` 的结构清晰度，并深度适配昇腾平台商用交付习惯，生成的 `DeploymentRecipe` 包含 **8 大标准化板块**：

1. **配方摘要与匹配结论（Summary & Match Scorecard）**：匹配基线编号、综合得分、6维评分拆解、预期可达 SLA 评估、风险等级徽章。
2. **自适应参数变更清单（Adapted Parameters Diff）**：清晰列出系统根据用户本次输入（模型/硬件/节点数/16K+1K 负载/SLA）对历史基线做了哪些自动调整。
3. **软件栈与前置准备（Prerequisites & Image & Hotfix）**：容器镜像、权重路径、CANN/HDK 要求、容器启动命令（挂载 `/dev/davinci*`, `/usr/local/Ascend/driver`, `ulimit -l unlimited`）、950 36-core 等关键补丁命令。
4. **集群环境变量与网络配置（Cluster Env & HCCL/Mooncake）**：可直接修改节点 IP 与网卡名（`PREFILL_IP`、`DECODE_IP`、`HCCL_IF_IP`、`MC_GID_INDEX`）的统一环境脚本。
5. **多角色服务部署命令（Node Deployment Commands）**：
   - 自动按部署模式拆分 Tab：混布模式展示单/多节点启动命令；PD 分离模式分别展示 **Prefill 节点命令**、**Decode 节点命令**、**Ascend Proxy / Router 路由命令**、以及可选的 **Memcache KV 池化服务配置**。
6. **健康检查与烟测验证脚本（Health & Smoke Test）**：`/health` 探测 + 文本正确性验证 + 思维链/工具调用验证 +（若开启外部 KV）前缀命中率核验。
7. **目标 SLA 自动化压测脚本（SLA Verification Benchmark）**：直接把用户本次输入的 `input_len`（如 16384）、`output_len`（如 1024）、`target_ttft_ms`（150ms）、`target_tpot_ms`（10ms）渲染进可执行压测脚本中，运行完直接打印英文 `PASS/FAIL` 验收报告！
8. **一键打包下载交付件（Download Deliverable Bundle `.tar.gz`）**：后端动态将上述所有脚本、配置文件、Runbook 与 `README_DEPLOY.md` 打包成标准 `.tar.gz` 压缩包，FDE 解压到昇腾服务器即可执行！

---

## 5. REST API 契约设计

| 方法 | 路径 | 功能说明 |
| :--- | :--- | :--- |
| `GET` | `/api/v1/health` | 健康检查与数据库统计概览 |
| `GET` | `/api/v1/dashboard/stats` | 首页统计（模型数、基线数、交付件数、验证通过率、芯片分布） |
| `GET` / `POST` | `/api/v1/models` | 模型列表查询 / 新建模型档案 |
| `GET` / `PUT` | `/api/v1/models/{id}` | 模型详情 / 更新模型 |
| `GET` | `/api/v1/hardware` | 昇腾硬件规格参考库列表 |
| `GET` / `POST` | `/api/v1/baselines` | 场景基线多维筛选列表 / 新建基线入库 |
| `GET` / `PUT` / `DELETE` | `/api/v1/baselines/{id}` | 基线详情（含交付件、血缘、验证记录）/ 更新 / 删除 |
| `POST` | `/api/v1/baselines/{id}/fork` | **二次优化派生**：基于父基线创建新一代优化基线（自动复制交付件并记录 Diff） |
| `GET` / `POST` | `/api/v1/baselines/{id}/deliverables` | 获取或新增基线交付件 |
| `PUT` / `DELETE` | `/api/v1/deliverables/{id}` | 更新或删除指定交付件 |
| `GET` | `/api/v1/baselines/{id}/bundle` | 下载历史基线完整交付件 `.tar.gz` 包 |
| `POST` | `/api/v1/recommend` | **核心入口**：场景推荐匹配 + 差距分析 + 生成 Top-N 及首选部署配方 |
| `POST` | `/api/v1/recommend/recipe` | 针对指定 `baseline_id` + 当前用户输入动态生成定制部署配方 |
| `POST` | `/api/v1/recommend/bundle` | 将当前定制生成的部署配方一键打包为 `.tar.gz` 下载 |
| `GET` / `POST` | `/api/v1/validations` | 验证记录列表 / 登记新环境验证实测结果（自动判定 SLA Verdict） |

---

## 6. 三轮系统设计 Review 与完善记录

### Design Review #1（数据建模与昇腾领域深度审查）
- **发现的问题**：
  1. 早期 Schema 将并行参数（TP/DP/EP/PCP）平铺成顶层列，但在 PD 分离场景下，Prefill 节点和 Decode 节点的并行配置是完全不同的（例如 910C 上 P 侧是 `DP4/PCP4`，D 侧是 `DP16/TP1`；950PR 上 P 侧和 D 侧的 `max_num_seqs`、`eplb`、`moe_backend` 也各不相同）。
  2. 模型表最初只有一个 `active_params_b`，但像 `DeepSeek-V4.1-Flash` 这类 Causal Encoder-Decoder MoE 模型，Prefill 激活 8B、Decode 激活 16B，且有 196B 的 Engram 内存表。
- **完善措施**：
  - 在 `scenario_baselines` 中引入结构化 `parallel_config_json`（区分 `prefill` 与 `decode` 独立块），并在 `models` 中增加 `prefill_active_params_b`、`has_engram_memory`、`engram_size_gb`、`spec_decode_method` 等商用细粒度字段。

### Design Review #2（匹配算法鲁棒性与边界场景审查）
- **发现的问题**：
  1. 用户输入模型名称可能存在拼写误差或简称（例如用户输入 `deekseek v4.1 Flash` 或 `deepseek v4.1` 或 `DS-R1`），如果只做精确字符串匹配，会直接匹配失败返回空结果！
  2. 如果用户只填了部分可选条件（如不填并发数、不填引擎、只填 TTFT 不填 TPOT），评分权重分母若不动态归一化，会导致匹配得分偏低误导用户。
- **完善措施**：
  - 在匹配引擎中实现 **模糊标准化模型匹配（Token Normalization + 常见拼写纠错 + Levenshtein 相似度）**，确保即使输入 `deekseek v4.1 Flash` 也能精准命中 `DeepSeek-V4.1-Flash` 并提示已自动标准化！
  - 实现 **权重动态归一化**：用户未填写的可选条件不扣分，自动将权重按实际有效维度归一化到 100 分。

### Design Review #3（交付可用性与闭环工程审查）
- **发现的问题**：
  1. 仅仅在网页上展示部署命令还不够“商用可用”——FDE 实际到机房部署时，需要填写集群 IP（如 `PREFILL_HOST_IP`、`DECODE_HOST_IP`、`NIC_NAME`）、一键生成整套可执行 shell 脚本包（含 `chmod +x` 权限与执行顺序编号 `00_env.sh` ~ `05_verify_sla.sh`）。
  2. 代码打印输出和脚本日志必须严格遵守英文输出规范，方便服务器终端日志采集与国际化协作。
- **完善措施**：
  - 在配方生成器中支持传入可选的集群参数（`prefill_ip`、`decode_ip`、`weight_dir`、`nic_name`），实时渲染进所有脚本；
  - 后端提供 `/api/v1/recommend/bundle` 流式打包 `.tar.gz`，自动为 `.sh` 文件赋予 `0755` 可执行权限，并自动生成 `README_DEPLOY.md` 操作清单；
  - 后端所有标准输出/日志、以及生成的验证脚本 `echo`/打印输出全部使用规范英文。
