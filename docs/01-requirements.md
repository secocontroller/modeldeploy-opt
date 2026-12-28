# 昇腾模型推理基线库系统（ModBaseLib）需求分析文档

> **文档版本**：v1.3（历经 3 轮内部 Review 迭代完善）  
> **目标角色**：昇腾平台模型推理优化 FDE（Field Deployment Engineer）、交付架构师、性能调优工程师、算法评测工程师  
> **核心定位**：面向昇腾 NPU（Ascend 950PR / 950DT / 910C / 910B 等）的**商用级模型推理经验基线化沉淀、智能场景匹配、部署配方自动生成与验证回流闭环平台**。

---

## 1. 业务背景与核心痛点

作为昇腾平台的模型推理优化 FDE，团队在大量客户项目中已经完成了诸多开源大模型（如 DeepSeek-V4.1-Flash、DeepSeek-R1/V3、Qwen3-235B/32B、Qwen2.5-VL、Llama-3.3 等）在不同昇腾硬件（Atlas 800I A2 / 910B、Atlas 910C / A3、Atlas 850/950PR/950DT SuperPoD）和不同业务负载与 SLA 约束下的推理适配和极致调优工作。

然而在实际交付过程中，存在以下五大痛点：
1. **经验资产碎片化**：历史调优参数、环境变量、镜像 Tag、补丁命令、PD 分离拓扑配置散落在个人笔记、工单、Wiki 和服务器目录中，换人或跨项目难以复用。
2. **新项目“从零试错”成本高**：当客户提出新的部署诉求（例如：`DeepSeek-V4.1-Flash` + `950PR 2节点 16卡` + `16K输入/1K输出` + `TTFT < 150ms, TPOT < 10ms`）时，FDE 需要重新排查显存预算、并行策略（TP/PP/EP/DP/PCP）、量化方案、是否启用 PD 分离或 KV Cache 池化。
3. **硬件与软件栈强耦合，隐性坑多**：例如 950 系列 36 Cube cores 与 28 Cube cores 的算子补丁差异、Atlas 850 与 950 SuperPoD 对 `deep_gemm_mega_moe_opt` 的支持差异、A2/A3 上必须使用 W4A8 而 950PR/DT 原生支持 FP8/MXFP4、CANN 版本与 vLLM-Ascend/MindIE 镜像的严格绑定关系等。
4. **验证标准不统一，验收返工**：缺少与历史基线绑定的标准化烟测、精度回归（GSM8K/MMLU 等）和压测验证脚本（AISBench / vLLM Bench），难以在新环境快速确认是否达到预期 SLA。
5. **二次优化无法形成正循环**：新项目遇到更严苛 SLA 诉求并完成二次调优后，新成果缺少结构化的版本演进与入库机制，无法反哺基线库。

---

## 2. 系统建设目标与核心闭环

本系统构建 **“沉淀入库 → 场景检索与推荐 → 配方自动生成 → 新环境验证 → 二次调优回流”** 的全生命周期闭环：

1. **商用级三大核心数据域标准化**：
   - **模型档案库（Model Registry）**：覆盖架构参数、显存/KV 公式、量化变体、特色机制（MoE/MLA/稀疏注意力/Engram/投机解码/多模态）。
   - **场景基线库（Scenario Baselines）**：覆盖硬件拓扑、昇腾软硬件栈、推理负载画像、实测性能 SLA、精度基线、部署并行策略与成熟度等级。
   - **交付件仓库（Deliverables Vault）**：覆盖镜像与权重清单、容器/K8s/多节点启动命令、环境变量与内核补丁、路由与 KV 池配置、一键健康检查与压测/精度验证脚本、Runbook 与排障经验。
2. **核心入口：场景推荐与部署配方生成器（Recommendation & Recipe Generator）**：
   - 用户输入：模型、硬件资源（芯片型号/节点数/总卡数/互联方式）、推理负载特征（输入长度/输出长度/并发/前缀缓存命中率）、SLA 要求（TTFT/TPOT/吞吐）、可选约束（推理引擎/量化精度/部署模式）。
   - 系统输出：最匹配的历史基线列表（含多维度匹配得分、精确差距分析 Gap Analysis、风险预警与调优建议）+ **可直接落地的昇腾推理部署配方（Deployment Recipe）**（参考 vLLM Recipes 的专业呈现，并深度融入昇腾硬件、CANN、PD 分离、Memcache/Mooncake、Proxy 与一键验证脚本）。
3. **验证记录与二次优化回流机制**：
   - 支持基于选定基线发起“新环境验证任务”，记录实测 TTFT/TPOT/吞吐与精度结果；
   - 支持基于历史基线“派生（Fork / Optimize）”创建新一代基线，保留血缘关系（`parent_baseline_id`），记录优化变更点（Optimization Diff）与新交付件，完成审核后正式入库。

---

## 3. 三大核心数据域详细需求（商用级覆盖）

### 3.1 模型信息（Model Metadata）
| 维度 | 核心字段 | 商用必要性说明 |
| :--- | :--- | :--- |
| 基础标识 | 模型名称、模型家族、开源仓库/ModelScope/HF ID、版本号/权重日期（如 `1017`/`1214`）、任务类型（LLM/VLM/Reasoning/Code） | 精准区分同模型的不同权重迭代（如 V4.1-Flash 的 0909/1017/1214） |
| 架构参数 | 架构类型（Dense/MoE/Encoder-Decoder MoE）、总参数量、激活参数量（Prefill/Decode 可区分）、层数、Hidden Size、注意力机制（MHA/GQA/MLA/Two-tier Sparse）、上下文上限（如 1M） | 决定显存计算、并行切分约束与算子适配范围 |
| 特色组件 | 专家数/激活专家数、是否有共享专家、Engram 外挂记忆（参数量/是否支持 CPU Offload）、多模态视觉塔（ViT 层数/Token上限）、投机解码头（DSpark/MTP/Eagle） | 决定是否需要 EP/EPLB、CPU 内存预留、纯文本裁剪 `--language-model-only` 等 |
| 权重与量化变体 | 支持的量化格式列表（FP8/MXFP4/W4A8/W8A8/BF16）、每种变体的磁盘体积（GB）与最低 HBM 显存预算（含 1.2x 余量）、KV Cache 单 Token 字节数与支持精度 | 直接决定在 910B(64G)/910C(64G)/950PR(96G/128G) 上能否装下及最小卡数 |
| 协议与解析器 | Tokenizer 模式、Reasoning Parser、Tool Call Parser、推荐采样参数（temperature/top_p/thinking budget） | 避免上线后出现思维链截断、工具调用格式异常等交付事故 |

### 3.2 模型场景基线信息（Scenario Baseline）
| 维度 | 核心字段 | 商用必要性说明 |
| :--- | :--- | :--- |
| 基线身份与治理 | 基线编码（如 `BL-DSV41F-950PR-2N16C-PD-001`）、标题、所属模型与权重变体、版本号、成熟度状态（`Verified-Prod` / `Verified-Lab` / `Draft` / `Deprecated`）、血缘父基线 ID、适配 FDE/项目来源、更新时间 | 支持基线生命周期治理、可信度分级与优化演进追溯 |
| 硬件与拓扑画像 | 昇腾芯片型号（950PR/950DT/910C/910B2/910B3）、单卡显存、节点形态（Atlas 850/Atlas 950 SuperPoD/Atlas 800I A2/A3）、Cube 核心数特征、节点数、单节点卡数、总卡数、卡间/节点间互联（HCCS/UB/RoCE v2）、主机内存与 NVMe SSD 要求 | 精准匹配客户现场资源配额，避免拓扑不兼容 |
| 软件栈版本 | 推理引擎（vLLM-Ascend / MindIE / SGLang-Ascend）及版本、CANN 版本、HDK 驱动/固件版本、关键依赖包（fastokens/flash-mla-ascend/deep-jit-cache/mooncake/memcache） | 昇腾平台版本强绑定，缺少任何一层版本都会导致无法复现 |
| 推理负载特征 | 业务场景标签（长文本RAG/Agentic编程/高并发对话/多模态理解/批量离线）、输入长度（Avg/P95，如 16K）、输出长度（Avg/P95，如 1K）、目标并发数（Concurrency）、QPS、前缀缓存命中率（Prefix Cache Hit Ratio）、是否含图像输入 | 性能强依赖于输入输出分布与并发度，必须结构化量化 |
| 部署架构与并行策略 | 部署模式（单机混布 Colocated / 多机混布 / PD分离 Disaggregated / PD+KV池化）、角色拓扑（如 1P1D: P侧 DP8×TP1 + D侧 DP8×TP1）、TP/PP/DP/EP/PCP 切分、KV 传输协议（MooncakeConnectorV2/HCCL）、KV 池化方案（HBM/DRAM/SSD）、投机解码与 EPLB 开关、量化精度 | 决定如何将模型映射到目标硬件并满足特定 SLA 偏向（低时延 vs 高吞吐） |
| 实测 SLA 与性能指标 | TTFT（Avg/P50/P90/P99 ms）、TPOT（Avg/P50/P90/P99 ms）、端到端时延 E2E（s）、单卡吞吐（tokens/s/NPU）、整群总吞吐（tokens/s）、单用户交互速度（tokens/s/user）、HBM 峰值显存占用（GB/卡）、NPU 利用率 | 作为新项目匹配达标判定的核心量化基准 |
| 精度与稳定性基线 | 精度评测数据集及得分（如 GSM8K、MMLU、GPQA、长文本 Needle）、与 BF16/官方标杆的精度偏差、长稳压测时长（如 24h 无 OOM/无精度漂移） | 确保“极致优化”没有以牺牲业务可用精度为代价 |

### 3.3 历史场景交付件内容（Deliverables / Artifacts）
每条基线必须关联完整、可直接执行的交付件包，分为 6 大类：
1. **环境与镜像清单（Image & Prereq）**：容器镜像地址+Digest、权重路径规范、CANN/驱动前置检查脚本、容器内热补丁命令（如 950 36-core 的 `flash-mla-ascend` / `deep-jit-cache-a5` 安装命令）、系统内核参数（`ulimit`、`somaxconn`、RoCE GID）。
2. **部署配置与启动脚本（Deployment Configs）**：
   - 节点级启动脚本（混布单/多节点脚本，或 PD 分离下的 Prefill 启动脚本 + Decode 启动脚本 + Proxy/Router 启动脚本）；
   - 完整环境变量清单（`ASCEND_RT_VISIBLE_DEVICES`、`VLLM_USE_FASTOKENS`、`HCCL_*`、`MC_*` 等）；
   - 引擎启动参数（结构化 JSON + 可直接复制的 CLI 命令 + Docker Run / K8s YAML 模板）；
   - 附属组件配置（如 Memcache MetaService / LocalService 配置、EPLB 静态/动态配置）。
3. **健康检查与功能烟测脚本（Smoke Test）**：服务 `/health` 轮询检查、文本推理验证（如 `17*19=323`）、思维链/工具调用验证、多模态图像验证、PD 分离与外部 KV 命中率验证脚本。
4. **性能压测与 SLA 验收脚本（SLA Benchmark Script）**：基于指定输入输出分布（如 16K/1K）和并发梯度的压测命令（`vllm bench serve` / `ais_bench`），自动采集 TTFT/TPOT/吞吐并与目标 SLA 比对判定 PASS/FAIL。
5. **精度回归测试脚本（Accuracy Eval Script）**：GSM8K / MMLU / 业务抽样集快速回归命令。
6. **调优手册与排障指南（Runbook & Troubleshooting）**：关键调参说明（降 TTFT 怎么调、降 TPOT 怎么调）、常见报错与规避方案（已知缺陷、冷启动超时、OOM 处理、长尾抖动排查）。

---

## 4. 三轮需求 Review 与完善记录

### Review #1（视角：一线昇腾交付 FDE —— 落地可执行性审查）
- **发现的问题**：
  1. 初稿只关注了“找到一条最相似基线”，但实际场景中客户硬件或 SLA 往往与历史基线存在细微偏差（例如历史基线是 950DT 2节点 16卡 1P1D，客户是 950PR 2节点 16卡；或者历史基线输入是 8K，客户要求 16K），如果直接照搬原命令容易 OOM 或超时。
  2. 缺少对昇腾特有硬件子型号差异（如 950PR vs 950DT、950 36 Cube cores vs 28 Cube cores、Atlas 850 vs SuperPoD 的 `moe_backend` 差异）的显式校验和风险提示。
- **完善措施**：
  - 在推荐引擎中增加 **Gap Analysis（差距分析）与参数自适应修正引擎**：自动根据用户输入的节点数、卡数、上下文长度（如 16K+1K 自动推算 `--max-model-len` 与 chunked prefill 预算）、SLA 偏向，对基础基线交付件进行安全参数派生与高亮标注。
  - 在部署配方中强制输出 **“昇腾前置校验与风险预警（Prerequisites & Risk Warnings）”** 板块，明确列出硬件前提与已知约束。

### Review #2（视角：架构师与技术主管 —— 基线资产治理与演进闭环审查）
- **发现的问题**：
  1. 初稿把基线当成静态记录，缺少“新环境验证 → 不达标二次调优 → 派生新基线入库”的完整工程闭环。
  2. 交付件缺少结构化拆分，如果全部塞在一个大文本里，既无法按需下载单个脚本，也无法清晰对比两个版本基线到底改了哪些参数。
- **完善措施**：
  - 新增 **验证运行记录（Validation Runs）** 模块：FDE 可在生成配方后登记新环境实测数据，系统自动对比目标 SLA 并生成验收结论。
  - 新增 **基线派生与回流入库（Fork & Optimize to Baseline）** 流程：支持基于已有基线一键派生新版本，记录 `parent_baseline_id` 和优化变更说明，支持在界面上查看基线演进血缘。
  - 将交付件拆分为结构化实体表（`deliverables`），支持按类型（Startup/Proxy/Env/SmokeTest/Benchmark/Runbook）独立预览、复制、编辑、新增和一键打包导出（`.tar.gz` / `.sh` 脚本包）。

### Review #3（视角：商用可用性与用户体验审查）
- **发现的问题**：
  1. 用户特别强调“场景推荐部署生成入口”是核心目标，且参考 `recipes.vllm.ai`。如果推荐页面过于表单化、缺少直观的交互式配方工作台（如一键切换节点角色 Prefill/Decode/Proxy 标签页、一键复制命令、一键下载完整部署包、查看推荐匹配雷达/分项打分），商用体验会大打折扣。
  2. 交付现场经常处于内网/半离线环境，如果前端强依赖外部 CDN 加载 Vue 3 或复杂前端构建流程，会导致“拿到手无法直接部署”。
- **完善措施**：
  - 后端采用单一 Go 二进制 + 嵌入式/本地 SQLite 文件，前台采用纯 HTML + 本地化 Vue 3（零 Node 构建、零外部 CDN 依赖），一行脚本即可编译并启动，真正实现“开箱即用、可直接部署”。
  - 场景推荐入口设计为 **左右联动/上下贯通的商用配方工作台**：左侧/顶部为结构化场景需求输入（内置一键填充典型案例，如 `DeepSeek-V4.1-Flash + 950PR 2节点16卡 + 16K/1K + TTFT<150ms, TPOT<10ms`），右侧即时呈现 Top-N 匹配基线排名、分项匹配度拆解、差距与风险提示，以及分 Tab 的完整部署配方（总览、镜像与前置补丁、节点部署命令、路由/KV池、验证脚本、压测与验收、调优手册），支持一键导出完整可执行的部署交付包。

---

## 5. 功能模块清单

| 模块 | 核心功能 |
| :--- | :--- |
| 1. 场景推荐与配方生成（核心入口） | 结构化场景输入（模型/硬件/负载/SLA/引擎等）、多维加权匹配 Top-N、差距分析与风险预警、动态生成昇腾部署配方、多角色 Tab 切换、一键复制与一键打包下载交付件 |
| 2. 场景基线库全景 | 多维筛选（模型/芯片/部署模式/引擎/成熟度）、基线详情抽屉/页面、实测性能与精度看板、血缘演进查看、一键“派生优化新基线”与新建基线入库 |
| 3. 模型档案库 | 模型元数据全览、架构与显存预算解析、多量化变体对比、关联基线跳转、新增/编辑模型档案 |
| 4. 交付件工作台 | 按基线管理 6 大类交付件、在线代码预览/编辑、新增交付件、一键打包下载 `.tar.gz` 部署包 |
| 5. 验证记录与回流闭环 | 登记新环境验证实测 SLA（自动判定 PASS/FAIL）、从验证结果一键转化为“二次优化新基线”入库 |
| 6. 昇腾硬件规格参考库 | 内置 950PR / 950DT / 910C / 910B2 / 910B3 等芯片与节点拓扑规格、互联带宽与推荐精度矩阵 |
