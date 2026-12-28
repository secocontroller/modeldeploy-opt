# ModBaseLib · 昇腾模型推理基线库与部署配方生成平台

面向昇腾（Ascend 950PR / 950DT / 910C / 910B）推理优化 FDE 团队的**商用级推理经验基线库与场景配方生成系统**。

- **后端**：Golang 1.24 + SQLite（`modernc.org/sqlite`，纯 Go 零 CGO，单二进制可直接部署）
- **前端**：纯 HTML5 + Vue 3（已内置本地化 `vue.global.prod.js`，零 Node 构建，内网离线可用）

---

## 快速一键部署启动

```bash
chmod +x scripts/deploy.sh scripts/smoke_test.sh
./scripts/deploy.sh
```

默认监听 `http://localhost:8090`，首次启动会自动初始化 `data/modbaselib.db` 并写入商用级种子数据（含 5 款昇腾硬件规格、5 款开源模型档案、8 条典型商用场景基线与全套可执行交付件）。

### 自定义环境变量
- `MODBASELIB_ADDR`：监听地址（默认 `:8090`）
- `MODBASELIB_DB_PATH`：SQLite 数据库文件路径（默认 `data/modbaselib.db`）
- `MODBASELIB_WEB_DIR`：静态前端目录（默认 `web`）

---

## 核心功能亮点

1. **🚀 场景推荐与部署配方生成器（核心入口）**
   - 输入模型（支持拼写容错，如 `deekseek v4.1 Flash` 自动标准化为 `DeepSeek-V4.1-Flash`）、昇腾硬件资源（如 `Ascend 950PR` + `2节点` + `16卡`）、负载特征（如 `16K输入 + 1K输出`）、SLA 要求（如 `TTFT < 150ms, TPOT < 10ms`）及可选引擎/机房 IP。
   - 六维加权匹配算法输出 Top-N 历史基线、差距分析（Gap Analysis）与风险预警，并动态渲染多角色可执行部署配方（容器与补丁、集群环境、Prefill/Decode/Proxy 启动脚本、烟测脚本、定制目标 SLA 自动化压测验收脚本、Runbook）。
   - 支持 **一键下载 `.tar.gz` 完整可部署交付包**。
2. **📚 场景基线库全景 & 血缘演进**
   - 多维检索、在线查看与下载、支持基于历史基线一键 **Fork 派生二次优化新基线**。
3. **🧠 模型档案库 & 🖥️ 昇腾硬件规格库**
   - 完整沉淀架构参数（MoE/MLA/Sparse Attention/Engram/DSpark/ViT）、多量化变体显存预算、昇腾芯片代际与原生量化矩阵。
4. **📦 交付件工作台 & ✅ 验证回流闭环**
   - 在线管理 6 大类交付件；登记新环境验证实测 SLA（自动判定 `PASS/CONDITIONAL/FAIL`），并一键回流派生新基线入库。

---

## 设计文档
- 需求分析与 3 轮 Review 记录：`docs/01-requirements.md`
- 系统详细设计与 3 轮 Review 记录：`docs/02-system-design.md`
- 经验与结论沉淀：`learning.md`
