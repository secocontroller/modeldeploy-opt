# ModBaseLib 昇腾模型推理基线库系统 —— 关键问题、经验与结论沉淀

> 记录时间：2026-12-26  
> 关联项目：`modbaselib`（昇腾平台模型推理经验基线化与部署配方生成系统）

---

## 1. 昇腾模型推理基线化的三大核心领域经验

### 1.1 模型元数据不能只停留在“参数量 + 上下文”
- 以 `DeepSeek-V4.1-Flash` 为代表的新一代开源模型具有显著的架构分化：
  - **Prefill 与 Decode 激活参数分离**（Encoder-Decoder MoE：Prefill 激活 8B，Decode 激活 16B）；
  - **外挂记忆表占显存大头**（Engram n-gram 内存表高达 183 GiB，必须规划 CPU Offload 或跨 DP 共享）；
  - **极低 KV 占用 + 特殊投机解码**（Two-tier Sparse MLA 使全局 KV 降至 ~890 B/token，DSpark 5-token 块替代传统 MTP）；
  - **多模态裁剪收益明显**（纯文本业务务必使用 `--language-model-only` 裁剪 ViT 视觉塔，释放 HBM 并降低 TTFT）。
- **结论**：商用级模型档案库必须覆盖架构细节、Prefill/Decode 激活参数、Engram/ViT 组件、多量化变体（FP8/MXFP4/W4A8/W8A8）最低 HBM 预算与 Reasoning/Tool Parser 规范。

### 1.2 昇腾硬件与软件栈存在强耦合与隐性约束
- **芯片代际与量化匹配**：
  - `Ascend 950PR / 950DT`（A5 架构，96GB HBM）原生支持 MXFP4/MXFP8/FP8，适合直接部署 FP8 (1017/1214) 权重；
  - `Ascend 910C`（A3，16卡×64GB）与 `Ascend 910B2/B3`（A2，8卡×64GB）无原生 FP4/FP8，需优先使用昇腾定制 `W4A8` / `W8A8` 权重，并借助 `PCP`（Prefill Context Parallelism）优化长文本首字延迟。
- **同代际芯片的细粒度差异**：
  - Ascend 950 存在 **36 Cube Core vs 28 Cube Core** 差异，36-core 专属 `flash-mla-ascend` / `deep-jit-cache-a5` 补丁不可在 28-core 上误装；
  - **Atlas 850/850E vs Atlas 950 SuperPoD** 的 MoE 后端存在约束（前者用 `deep_gemm_mega_moe`，后者可开启 `deep_gemm_mega_moe_opt`）。
- **PD 分离与 KV 池化**：
  - 面对 `16K 输入 + 1K 输出`、`TTFT < 150ms, TPOT < 10ms` 这类严苛低时延诉求，**1P1D PD 分离（MooncakeConnectorV2 + Ascend Proxy）** 配合 Decode 侧 **DSpark 投机解码 + ACLGraph 全图捕获** 是最稳健的商用方案；若前缀缓存命中率高（>50%）且输入达 32K+，进一步叠加 **Memcache HBM+DRAM+SSD 三级 KV 池**。

### 1.3 交付件必须“结构化 + 可执行 + 可打包 + 含验收门禁”
- 单纯的文字 Wiki 无法在机房直接落地。商用交付件应拆分为可独立维护、按序执行的标准文件：`00_prereq_and_patch.sh` → `01_cluster_env.sh` → `02/03_start_prefill/decode.sh` → `04_start_proxy.sh` → `05_smoke_test.sh` → `06_verify_target_sla.sh` → `Runbook`。
- **闭环关键**：基于目标场景动态生成的 `06_verify_target_sla.sh` 自动将客户目标（输入/输出长度、TTFT/TPOT 阈值）写入压测门禁；实测结果登记回系统后，若经二次调优突破了原基线，可通过 **Fork 派生机制** 继承原交付件并保留 `parent_baseline_id` 血缘与 `optimization_diff`，实现团队经验的持续滚雪球式沉淀。

---

## 2. 工程架构与实现经验总结

1. **零依赖单二进制部署**：采用 `Golang + modernc.org/sqlite`（纯 Go 零 CGO）与本地化 `Vue 3`（零 Node 构建、零外部 CDN），编译产出仅 15MB 单二进制，极其适合客户私有化/内网环境一键交付。
2. **推荐引擎的实用鲁棒性**：
   - 一线用户在查询模型时常有简称或拼写误差（如 `deekseek v4.1 Flash`），在推荐入口实现 Token 标准化与常见拼写纠错可显著提升命中率与体验；
   - 六维加权评分（模型 30%、芯片亲缘 20%、规模 15%、负载对数距离 15%、SLA 达标度 15%、偏好与成熟度 5%）结合结构化 **Gap Analysis** 与 **自动参数派生（如自动扩容 `--max-model-len`）**，比简单关键字过滤更具工程决策价值。
3. **Go Raw String 避坑**：在 Go 反引号多行字符串（`` `...` ``）中不可使用 `\` 转义反引号，嵌套 Markdown 文本时应使用双引号或字符串拼接，避免语法编译失败。
4. **UI 信息架构分层与基础库管理模式**：
   - 将**高频动态工作台**（场景推荐、基线库、交付件、验证回流）与**相对固定的基础资产库**（模型档案库、硬件规格库）在导航层级明确区分，可显著降低认知负担；
   - 模型档案库应采用**“顶部 KPI 汇总 + 模型家族/架构/任务多维筛选 + 表格列表”**的模式替代冗长平铺卡片；
   - 同一模型下不同量化版本/不同参数规格对应完全不同的权重文件，必须在模型档案下以结构化子清单独立维护每个版本的**开源归档链接（HF/ModelScope）、内网镜像路径（OBS/NAS）及 SHA256 校验摘要**，并支持在线增删改。
5. **以“寻优推荐与部署决策”为尺度的模型档案字段收敛与引用完整性**：
   - 模型档案只保留直接参与“匹配寻优、显存/KV核算、配方生成”的字段（身份与家族、架构/任务、总参/P激活/D激活、注意力/上下文/单Token KV、ViT/Engram/投机解码/Parser、多量化权重归档清单），去除不参与决策的冗余细节（如层数、HiddenSize、专家数、顶层 RepoID、SHA256 在主视图的干扰）；
   - 作为基础主数据，必须实现**入库新增 / 更新 / 删除**全闭环，并在前后端双重落实引用保护：**被场景基线引用时更新须显式预警并二次确认，删除严格拦截（后端返回 `HTTP 409 Conflict` 并附带引用基线列表，前端置灰禁用）**。
6. **企业级 Model Registry 四级资产层级规范（两级分类 + 两级资产）**：
   - 严格采用 `Model Family -> Model Profile -> Model Version -> Model Artifact` 四级一对多关联（均以独立 ID 关联，禁止引入 Model Series / Model Variant 中间分类层级）；
   - 任务类型、架构类型（Dense/MoE/AR/DiT/AR+DiT）、模态作为 `Model Profile` 的独立属性维度，不相互合并；
   - `Model Artifact` 视为不可变资产，区分文件格式（Safetensors/GGUF/PyTorch）与量化方法（AWQ/GPTQ/SmoothQuant），并显式维护 `sourceArtifactId` 权重转换血缘链与 JSON 档案导出。
7. **Vue 3 运行时模板编译器（`vue.global.prod.js`）内联事件避坑**：
   - 在无构建步骤的 Vue 3 浏览器运行时模板编译模式下，内联事件处理器（如 `@input="if(!a) a = b"`）中若包含 `if (...)` 语句且不含分号，编译器会将其包裹为 `$event => (if(!a) a = b)`，导致 `new Function` 抛出 `SyntaxError: Unexpected token 'if'`，进而使整个组件渲染失败、页面空白；
   - **最佳实践**：事件处理逻辑一律抽离为组件 `methods` 中的具名方法（如 `@input="onWizardNewFamilyVendorInput"`），避免在模板内联事件中编写 `if` 等控制流语句，并在前端改动后于真实浏览器中校验 Console 零报错。
8. **产品边界收敛与四支柱演进路线**：
   - 相比在早期引入独立的「交付件管理工作台」与「验证回流闭环」，聚焦 **「模型档案库 → 硬件档案库 → 场景基线库 → 场景配方寻优」** 四大核心支柱，能显著降低维护复杂度并夯实主数据底座；
   - 硬件档案库作为与模型档案库同等重要的基础主数据，需覆盖 Roofline 核算关键维度（单卡 HBM 容量与带宽、FP16/FP8 算力、Cube Core、单节点卡数与主机 DRAM、节点内/间互联、量化支持与最低 CANN 版本），并落实前后端双重引用保护（被场景基线引用时删除返回 `HTTP 409 Conflict`）。
9. **模型档案库三层极简重构（面向“实践权重”而非“官方全量镜像”）**：
   - 当系统定位于登记“经过昇腾实践验证的权重”时，独立的 `Model Version` 层级显得过重；将其降维为 `Model Artifact` 上的 `versionTag`（如 `1214` / `1017`）与 `releaseDate` 属性后，整体收敛为 **`Model Family → Model Profile → Model Artifact`** 三层结构；
   - 同一型号的不同日期迭代（如 `DeepSeek-V4.1-Flash` 的 `1017` 与 `1214`）归属同一条 `Model Profile` 以避免架构元数据重复并便于配方寻优聚合；详情页收敛为 2 个 Tab（基本信息 / 权重制品，支持按实践版本筛选与实时展示“已验证/未验证”状态），新建向导从 5 步精简为 3 步。
10. **硬件档案库与场景基线库的职责边界收敛（静态物理规格 vs 动态软件栈）**：
   - 硬件档案库应严格聚焦**芯片的静态物理规格**（芯片型号、架构代际、单卡 HBM、单节点卡数、HBM 带宽、FP16/FP8 算力、Cube Core、节点内/间互联、原生 FP8 及支持量化格式、描述），剔除强软件/部署形态属性（如推荐推理引擎、最低 CANN 版本、典型服务器形态、主机 DRAM）；
   - CANN 版本、推理框架版本等随模型与特性高频演进的软件栈约束，应统一归属至**场景基线库**中随实测基线记录，避免硬件主数据语义失真与频繁过期。
   - 硬件档案列表应保持主数据检索视角：优先展示自定义硬件型号名称、芯片型号、单机显存与算力/带宽；节点互联与量化支持可保留在新建/编辑表单与详情抽屉中，列表页副标题与过宽列应删除以免信息过载。
   - 新建场景基线时，「硬件类型」应直接选择硬件档案库中已创建的硬件档案（展示自定义硬件型号名称，并回填其芯片型号）；基线描述为选填，不作为入库必填项。
11. **场景基线入库表单必须覆盖“诉求 → 部署 → 实践结果”闭环**：
   - 新建场景基线至少拆为四段：**基础信息**（场景名/描述）、**场景信息**（模型与权重制品、输入/输出序列长度、SLA 要求含自定义指标、硬件类型/芯片/节点数/卡数）、**部署信息**（PD分离或 PD混合、推理框架及可选版本）、**实践结果**（实际达成 SLA 含自定义指标，以及按部署模式展开的 P/D/Proxy 或混合部署交付件）。
   - SLA 要求与实际达成结果必须分开记录；交付件随部署模式切换字段，并同步落库为可下载交付件，避免只保存零散镜像 URI。
12. **WSL 安装 msModeling 的版本与环境约束**：
   - 指定 GitHub tag `tag_MindStudio_26.2.0-alpha.106.B010_001` 的 Release 页只有源码包，没有官方 whl；应按该 tag 源码在独立 venv 中 `pip install`，不要装进系统/conda 默认环境。
   - 当前 WSL 默认 Python 为 3.14，而 msModeling 依赖 `torch>=2.8,<=2.10`，应改用系统 Python 3.12 创建虚拟环境；安装指南也明确要求使用虚拟环境。
   - 本机 WSL 无 NVIDIA GPU 时，应先安装 CPU 版 `torch==2.10.0+cpu`，避免 pip 默认拉取数 GB 的 CUDA 依赖；清华源下载大体积 wheel 容易 Read timeout，可改用阿里云或 PyTorch 官方 CPU 源。
13. **msModeling CLI 安装不等于 Web UI 可用**：
   - 该 tag 的 Python 包会带上 `web_ui` 后端代码和 FastAPI 依赖，但前端还需要 Node.js ≥ 18 以及在 `web_ui/frontend` 执行 `npm install`；当前前端依赖 `@vueuse/core@15` 实际要求 Node ≥ 22。
   - 官方文档里的 `python -m web_ui.web_ui_start` 在该 tag 中不存在，实际入口是仓库根目录执行 `python web_ui/main.py`，前端 `http://127.0.0.1:5173`，后端 `http://127.0.0.1:8000`。
   - Web UI 默认只绑定回环地址且无认证，适合本机访问；WSL 中若系统 `apt` 无 sudo 权限，可用用户目录安装官方 Node 二进制。`npm install` 在部分网络下会卡在 audit，可加 `--no-audit --no-fund`。
   - 后端硬编码绑定 `127.0.0.1`，不能改成 `0.0.0.0`。Windows 侧应通过 WSL localhost 转发访问 `http://127.0.0.1:5173`；用 WSL IP（如 `172.22.58.24:5173`）会连接被拒绝。前端会把 `/api` 代理到本机后端，因此 Windows 只需打开前端地址。
14. **msModeling 能做 SLA 约束下的仿真寻优，但不能一次自动裁定 PD 混合还是 PD 分离**：
   - 对应能力是 Throughput Optimizer（`msmodeling inference throughput-optimizer` / Web UI「吞吐优化」/`POST /api/jobs` 且 `module_id=throughput_optimizer`）。它在给定模型、卡数、输入输出长度和 TTFT/TPOT 上限后，搜索并行策略、batch、并发，并给出仿真吞吐。
   - 部署模式需人工指定：默认 PD 混部；`--disagg` 只分别评估 P 或 D；`--enable-optimize-prefill-decode-ratio` 才计算 P/D 配比。要比较混合与分离，需要分别跑混部和配比，再人工对比。
   - PD 配比还要求预先给出 `--prefill-devices-per-instance` 与 `--decode-devices-per-instance`，工具不会自动搜索所有 P/D 单实例卡数组合。
   - 当前版本官方支持 DeepSeek-V4-Flash/Pro，设备画像是 `ATLAS_950_486T_128G` 这类名字，没有 `DeepSeek-V4.1-Flash` 或 `950PR` 直出名称。结果是 Roofline/解析仿真，不是实机 SLA 承诺；OptiX 才是真机实测寻优，且需要真实昇腾服务环境。
15. **`throughput-optimizer` 未加 `--disagg` / `--enable-optimize-prefill-decode-ratio` 时默认是 PD 混部寻优**：
   - 该命令在给定模型、设备画像、卡数、输入输出长度和 TTFT/TPOT 上限后，搜索并行策略、batch 与并发，目标是最大化满足 SLO 的 token 吞吐。
   - 命令里没写的参数仍有默认值，会显著影响结果：`--quantize-linear-action` 默认 `W8A8_DYNAMIC`，`--quantize-attention-action` 默认 `DISABLED`，`--reserved-memory-gb` 默认 `10`，`--performance-model` 默认 `analytic`，未指定 `--tp-sizes` 时按不超过卡数的 2 的幂搜索 TP。
   - `--compile` 打开图编译/融合建模，使仿真更接近真实部署；`--quantize-linear-action FP8` 只约束线性层，不自动量化 KV cache。
16. **2026-12-28 19:57 源码被整目录回退，不能从当前 Local History 找回当天下午的版本**：
   - 回退覆盖了后端与前端源码，内容回到 12-26 傍晚的硬件档案/场景基线表单版本。当天下午的 L1 预检、多档 950PR/950DT、真实模型对齐和交付包改造从源码中消失。
   - 未回退的是 `bin/modbaselib`（18:57，仍含 `EvaluateL1Precheck` 等符号）、`data/modbaselib.db`、`scripts/acceptance_test.py`。该目录没有 git，WSL Cursor Local History 的源码快照停在 12-26 18:00，与回退后的内容一致，无法据此恢复 12-28 下午的源码。
17. **Throughput Optimizer 的 TTFT/TPOT 是解析平均值，不是 P50/P90**：
   - PD 混部里 `ttft = sum_for_ttft / concurrency`，按 Prefill 波次把各批请求的首 token 时间做请求数加权平均。
   - 同模式 `tpot = (ttft + decode_latency * output_length) / output_length`，把 TTFT 摊进每个输出 token，不是实测算子里常见的 `(E2E - TTFT) / (output_len - 1)`。
   - 只有实验性的 ServingCast YAML 仿真会同时打印 AVERAGE、MEDIAN、P75、P90、P99。
18. **「基于仿真生成配方」必须真正调用 msModeling throughput-optimizer，不能再用前端估算值**：
   - 寻优输入以当前场景基线为底座：沿用基线的 PD 混合/分离形态、量化、KV 精度、Prefix Cache、投机解码和 ACLGraph/`--compile`；再用当前推荐场景的卡数、输入输出长度和 TTFT/TPOT 上限做进一步搜索。
   - 硬件档案里的 `ATLAS_950PR_32C_128G` 不是当前 msModeling 内置画像，需映射到 `ATLAS_950_486T_128G` 这类官方 device；`DeepSeek-V4.1-Flash` 需映射到 `deepseek-ai/DeepSeek-V4-Flash`。
   - 本地 HF snapshot 若目录对 group/world 可写，msModeling 会拒绝 local path，联动时应优先传模型 ID。
   - DeepSeek-V4 在 8K 输入下，即使用 `--compile` 和 DSpark，解析 TTFT 仍可能高于 250ms；CLI 此时不打印 Top 表，但 `--log-level info` 仍会留下各并行配置的 TTFT/TPOT/吞吐，配方侧应回收这些搜索行，并在无一满足 SLA 时回退到吞吐最高的配置且标记 AT_RISK。
   - 一次 DeepSeek-V4-Flash / 8 卡寻优在本机 CPU 仿真上大约需要 10–20 分钟，接口超时不能按普通推荐请求的秒级来设。
   - PD 基线的单实例卡数可能大于当前推荐场景配额（例如 8+8 对 8 卡）。此时应按目标卡数按比例收缩 Prefill/Decode 单实例卡数后继续配比寻优，不能直接 400 失败。
   - 浏览器里点「基于仿真生成配方」会同步等待 throughput-optimizer。WSL 休眠、页面刷新或请求中断后，CLI 主进程可能退出，但 multiprocessing worker 会变成孤儿进程继续占 CPU/内存；验证中断后需要检查并清掉这些残留进程。HTTP 访问日志只在请求结束后才打印，长时间无 `POST /api/v1/recommend/recipe` 记录通常表示请求仍在跑或已被中途打断。
19. **throughput-optimizer 可在性能上限内寻优，但原生 SLA 约束只有 TTFT 和 TPOT**：
   - CLI/Web 用 `--ttft-limit`、`--tpot-limit` 过滤候选，再在满足约束的配置里按吞吐排序。混部和 PD 配比可同时限这两个指标；Prefill 单阶段只限 TTFT，Decode 单阶段只限 TPOT。
   - 这两个上限比较的是解析平均 TTFT/TPOT。P50/P90、端到端时延、吞吐下限都不是该工具的原生过滤条件。
   - ModBaseLib 会把推荐页的目标 TTFT/TPOT 传给仿真；若无一配置达标，会回退到吞吐最高的搜索行并标记 AT_RISK。目标 QPS 只用于事后容量规划换算建议卡数，`--max-concurrency` / `--max-batched-tokens` 是搜索空间约束。
20. **目标 QPS 目前是容量规划输入，不能当作 throughput-optimizer 的硬性达标指标**：
   - 仿真仍按给定卡数搜索最大吞吐；结束后用单实例均衡 QPS 做线性外推：`建议卡数 = ceil(目标QPS / 单实例QPS) × 当前仿真卡数`。
   - msModeling CLI 没有 `--target-qps`，传入会报 `unrecognized arguments`。HTTP 作业参数校验只保留已知字段，多余的 `target-qps` 会被丢掉。
   - 若要把 QPS 做成硬约束，需要平台在仿真后比较实例 QPS 与目标值，未达标则扩卡重跑或标记风险；当前实现没有这一步。
21. **用户给出的 P50/P90 TTFT/TPOT 不能直接当作 throughput-optimizer 的均值上限**：
   - 推荐匹配把目标 SLA 与基线实测 P90 比较；仿真却把同一组数字传给 `--ttft-limit` / `--tpot-limit`，而 optimizer 比较的是解析平均值。
   - 若用户 SLA 是 P90，应先折算成均值预算再限定仿真：`均值上限 = P90上限 / k`，`k = 基线P90 / 基线Avg`。本库种子数据里 TTFT 的 k 大约在 1.20–1.25。
   - 若用户 SLA 是 P50，P50 通常低于平均值，直接把 P50 当作均值上限会偏严；没有分布模型时，只能把仿真均值结果标为风险提示，最终仍以实机 P50/P90 验收。
   - ServingCast YAML 仿真可以给出 P90，但当前「基于仿真生成配方」走的是 throughput-optimizer，拿不到分位数。
22. **本机 msModeling 部署在 WSL Ubuntu 用户目录，Web UI 不会随系统自动拉起**：
   - 安装根目录是 `/home/vllm/msmodeling`，venv 为 `/home/vllm/msmodeling/.venv`，CLI 入口 `/home/vllm/.local/bin/msmodeling`，Web 启动脚本 `/home/vllm/.local/bin/msmodeling-web`。
   - 启动前需保证 `web_ui/frontend/node_modules` 存在；缺失时用 `/home/vllm/msmodeling/node/bin` 下的 Node 22 执行 `npm install --no-audit --no-fund`。
   - 服务起来后前端 `http://127.0.0.1:5173`、后端 `http://127.0.0.1:8000`。ModBaseLib 会优先走 HTTP；HTTP 不可达时回退 CLI。
23. **当前 msModeling HTTP 表单字段已经换成单数 SLA 和 MXFP 枚举，硬件选型默认路径会对接失败**：
   - `throughput_optimizer` 表单版本 `2.9.23` 的线性量化枚举是 `W4A4_MXFP` / `W4A8_MXFP` / `W8A8_MXFP`，不再接受 `MXFP4`。`mapLinearQuant()` 仍把含 `MXFP` 的输入映射成 `MXFP4`，默认 16 卡选型 12 个任务会在参数校验阶段全部失败。
   - SLA 字段是 `ttft-limit` / `tpot-limit`。选型 HTTP 参数仍发送 `ttft-limits` / `tpot-limits`，Web 后端会丢掉这两个字段，CLI 实际看到 `ttft-limit=None`。
   - `--disagg` 必须且只能带其中一个 SLA：Prefill 用 `--ttft-limit`，Decode 用 `--tpot-limit`。限制字段丢失后，分离任务会在约 0.2 秒内退出且不产出候选，页面会误报成“16 卡无可行并行策略”。
   - 混部任务在没有 SLA 时会按最大吞吐搜索到并发 4096/8192，解析 TTFT 可到十几万毫秒，然后再被选型页按 150 ms / 10 ms 判为不满足 SLA。这种结果不能当成硬件不可行结论。
24. **当前 msModeling 已支持 `deepseek-ai/DeepSeek-V4.1-Flash`，不要再映射到 V4-Flash**：
   - 表单模型列表和本地仿真都能加载 `deepseek-ai/DeepSeek-V4.1-Flash`。`MapMSModelingModelID()` 仍写着“尚未进入官方支持矩阵”，会把选型任务改成 `deepseek-ai/DeepSeek-V4-Flash`。
   - V4.1-Flash 不接受 `--quantize-attention-action`。其 CSA2 稀疏注意力保持 BF16 计算语义，并固定使用 FP8 window KV 与 FP4 compressed/index KV。传入 `MXFP8` 会让全部并行候选构建失败。
   - V4.1 的 grouped O projection 要求 `o_proj_tp <= o_groups`，`o_groups=8`，因此 16 卡上的 TP=16 会被跳过。可行搜索落在 TP=1/2/4/8。
25. **DeepSeek-V4.1-Flash、16K 输入 / 1K 输出、TTFT 150 ms / TPOT 10 ms 时，16 卡 950PR/950DT 解析仿真都未达标，瓶颈在时延而不是显存**：
   - 约束搜索使用 `W4A4_MXFP`、attention `DISABLED`、analytic、compile。四款 SKU 的混部、Prefill-only、Decode-only 都没有满足 SLA 的候选；各候选 Memory Left 仍为正。
   - 950PR Atlas 950 128G 与 Atlas 850 112G 的最佳点接近：混部/Prefill 最佳 TTFT 约 707 ms（TP=8，并发 2），Decode 最佳 TPOT 约 14.5–15.1 ms。
   - 950DT Atlas 950 144G 与 96G 的时延几乎相同，因为两者都是 4.0 TB/s HBM 档：最佳 TTFT 约 520 ms（TP=8，并发 2），最佳 TPOT 约 11.36 ms（TP=1，并发 16）。96G 最低剩余显存约 58.9 GB，仍然装得下。
   - 并发等于 `batch_size * DP`。TP=8 时并发 2 已是每 DP rank 1 条请求，继续降并发不是这次搜索给出的出路。UI 默认 `max_concurrency=4` 时，950DT 在并发 4 的 TTFT 仍约 717 ms、TPOT 约 11.66 ms。
   - 这组数字是 analytic 平均时延，不是实机 P50/P90。若要在 16 卡上冲击 150/10，需要放宽 SLA、缩短输入、或引入投机解码后再复测；当前默认产品路径还不能自动完成这次真实模型对接。
