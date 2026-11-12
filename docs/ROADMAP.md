# 路线图与阶段决策

> 决策日期：2026-11-12 · 当前阶段：M2 收尾（M2.1–M2.4 完成，M2.5 待续）
> 本文件记录产品方向、阶段目标与验收标准；具体实施进度以提交为准。

## 北极星

**让任何人在 10 秒内理解一个仓库最近发生了什么、谁在推动它、哪里在变慢。**

当前实现停留在「把 `git log` 渲染得好看」（L0 输出层）。下一阶段要上移到 L1 工作流（机器消费）与 L2 洞察（给出结论）；L3 平台化暂缓。渲染格式已有 6 种，缺的不是表达形式，而是可信度与结论。

## 方向决策

| 方向 | 决策 | 理由 |
|------|------|------|
| D Graph Core | 采纳（M2.1 已交付） | 把提交历史接成真正的 DAG 内核，兑现项目名 `visualize` |
| B CI/PR 自动化报告 | 采纳（M1） | 让机器成为第一用户，形成外部反馈闭环；复用已有 JSON/Markdown/HTML 与纯本地、零网络的特性 |
| A 仓库健康与贡献洞察 | 采纳（M2.2、M2.3、M2.4 已交付） | 贡献集中度、停滞分支、活跃度趋势与结论式摘要 |
| C 交互式 TUI | 暂缓 | 开发与维护成本高、用户面窄，与 `tig`/`lazygit` 竞争；等 D 完成后仅作为展示层 |
| E 多仓/组织平台 | 暂缓 | 需要先有稳定契约与真实用户，且与平台内置洞察功能重叠 |
| AI 叙事层 | 暂缓 | 需要网络与密钥，会破坏当前「本地只读、零依赖」的分发优势 |
| #8 贡献者榜 | 已收编为内置 section（M2.4） | 不新增独立命令；未合并的 `origin/feature/issue-8-leaderboard` 保留为历史参考，功能已由 Top Contributors 图表与按作者统计覆盖，无需合并 |

## 默认假设

- 第一真实用户是 **CI 流水线**，不是终端个人用户。
- `graph` 是核心能力，不是营销词。
- 保持本地只读、不联网、不引入持久化（M3 再评估）。

## 里程碑

### M0 可信（地基；Gate 未通过前不加新功能）

- [x] M0.0 文档基线提交：`README.md`、`CHANGELOG.md`、`LICENSE`、`main.go`、`version.go`
- [x] M0.1 重构 `GetCommits`：`--all` 与 ref 二选一、`--max-count`、`--` 分隔、ref 校验；`-n<=0` 语义明确（0 不限 / 负数报错）
- [x] M0.2 作者过滤改用 `--regexp-ignore-case`
- [x] M0.3 颜色参数全局化，抽 `flags.ColorEnabled`，支持 `NO_COLOR`/`CLICOLOR_FORCE`/`TERM=dumb`，无颜色时进度条仍显示
- [x] M0.4 Git 输出改 NUL 分隔 + 逐行解析，显式处理时间戳；`for-each-ref` 改用 `%00`
- [x] M0.5 默认排除 `refs/notes/*`，提供 `--refs` 白名单；按 `refs/remotes/` 前缀区分远端分支
- [x] M0.6 `encoding/json`、`encoding/csv`、`html/template` 统一输出，加 `schema_version`，补齐 `email`/`parents`/`by_*` 字段
- [x] M0.7 `runewidth` 显示宽度、rune 截断、短哈希边界保护、`Stats.Calculate` 幂等与确定性
- [x] M0.8 fixture 仓库 + 表驱动测试、`gofmt`/`vet`/覆盖率门禁（实测覆盖率 79.0%，CI 已启用 60% 硬门槛）
- [ ] M0.9 安装脚本归档名/`checksums.txt`/参数转发、Makefile `go env GOPATH`、ldflags、CI release 去重（脚本与配置已修；在线安装链路仍需在带 `gh` CLI 的机器上验收）

**Gate**：命令矩阵正确、CI 全绿、JSON schema 稳定、覆盖率 ≥60%。
**当前进度**：M0.0–M0.8 已完成；M0 Gate 除「无 Go 环境的 gh 扩展在线安装验收」外已通过。

### M1 被机器消费

- [x] M1.1 `--output <file>`、stdout/stderr 分离、退出码表（0 成功 / 1 未知 / 2 参数 / 3 非 Git 仓库 / 4 git 失败 / 5 无数据 / 6 写文件失败 / 7 提交规范失败）
- [x] M1.2 `docs/OUTPUT_SCHEMA.md` 契约文档与字段兼容性测试（`schema_version` 固定为 `"1"`，字段只增不删）
- [x] M1.3 `--baseline <ref>` 差异窗口（`baseline..HEAD`）与 `--check` Conventional Commits 检查（文本/JSON，退出码 7）
- [x] M1.4 `examples/ci-report.yml`：GitHub Actions / CNB 可用的报告与注解示例
- [x] M1.5 流式解析（`scanCommits` / `streamGit`）、时间窗口与 `--limit` 下推、`stats --limit`、解析与真实仓库基准

**Gate**：真实 PR 里自动生成报告，全程无需人工干预。
**当前进度**：M1.1–M1.5 已完成并本地验证；示例工作流需在目标仓库启用后完成 Gate 验收。

### M2 有洞察

- [x] M2.1 Graph Core：`--graph` 模式、列分配（首父继承车道、合并父开新道）、简化 ASCII DAG、Graphviz DOT 与 schema v1 图数据 JSON；同时修复三张 ASCII 表格的边框闭合与列对齐
- [x] M2.2 洞察指标：贡献集中度 / bus factor / 合并比例 / 30 天活跃度对比与周桶 / 活跃天数与最长间隔；`--stale-days` 停滞分支、`--churn`（`--numstat`）增删行与文件数；五种输出格式统一呈现
- [x] M2.3 结论式 Verdict：确定性风险判断（单点所有权、活跃升降、停滞分支、长间隔、churn、合并密度），终端与 Markdown 报告置顶；HTML 报告加 CSS-only 周趋势与贡献者图表（无 JS / 外部资源）
- [x] M2.4 #8 贡献者榜以内建 Top Contributors section 落地（不新增独立命令），远端实验分支保留为历史参考
- [ ] M2.5 清理剩余死代码（`Graph`/`Edge`/`CommitList` 等预留 API），`deadcode` 纳入 CI

**Gate**：一条命令能回答「过去 90 天谁在维护、哪些分支停滞了」。
**当前进度**：已达成——`stats` 首屏 Verdict 直接给出结论，指标与图表提供支撑；仅剩 M2.5 工程清理。

### M3 暂缓

多仓聚合与持久化、AI 摘要、TUI（D 完成后再评估）。

## 明确不做

第 7 种输出格式（Graph Core 的 `dot` / 图数据 JSON 属于 M2.1 的核心能力输出，不在此约束内）、TUI、多仓平台/持久化、AI 叙事层、leaderboard 独立命令、新配色主题。

## 顺序与依赖

M0.0 →（M0.1 ∥ M0.2）→（M0.3 ∥ M0.4 ∥ M0.5）→ M0.6 →（M0.7 ∥ M0.8 ∥ M0.9）→ **M0 Gate** → M1.1/M1.2 → M1.3/M1.4/M1.5 → **M1 Gate** →（M2.1 ∥ M2.2）→ M2.3 → M2.4/M2.5。

D 放在 M2 是因为 Graph Core 依赖 M0 的可信 ref 范围与 M1 的稳定 schema；最多提前到 M1 之后并行，不得早于 M0 Gate。

## 风险与止损

- 默认 ref 范围与 JSON/CSV 输出契约变更属 breaking change：已通过 `--refs` 开关、`schema_version: "1"`、`docs/OUTPUT_SCHEMA.md` 与 CHANGELOG 说明；后续字段只增不删，需兼容性测试。
- M0 两周未全绿则冻结新功能。
- M2.1 采用简化列分配（车道不复用、无复杂跨行连线），符合止损条款「先交付 JSON 图数据 + 简化 ASCII」；若后续需要完整 `git log --graph` 级别拓扑，再单独迭代。
- 洞察趋势以「最新提交」为基准而非当前时间，保证同一仓库重复运行结果一致；`--stale-days` 使用当前时间，属于唯一例外。
- Verdict 只在数据可用时给出判断：未启用 `--stale-days` / `--churn` 时不会声称「无停滞或 churn 风险」。
- 安装链路与 CI 示例验收需要带 `gh` CLI / 目标仓库的环境。

## 进度记录

| 日期 | 阶段 | 进展 |
|------|------|------|
| 2026-11-12 | 决策 | 方向 D+B+A 确定，北极星、里程碑与默认假设记录入仓 |
| 2026-11-12 | M0 | 完成 M0.0–M0.5（过滤/解析/ref 范围/颜色）；补回归测试与 CI gofmt/vet 门禁；修复安装脚本与分发配置 |
| 2026-11-12 | M0 | 完成 M0.6–M0.8：schema v1 输出契约、标准库序列化与 HTML 自动转义、显示宽度与统计确定性、覆盖率与 60% CI 门禁 |
| 2026-11-12 | M1 | 完成 M1.1–M1.4：--output/退出码、输出契约文档与兼容性测试、--baseline/--check、CI 报告示例 |
| 2026-11-12 | M1 | 完成 M1.5：git log 流式解析、基准实测（解析约 535 MB/s；200 提交全量 4.2 ms/op、限量 20 条 1.2 ms/op）、CLI 与退出码回归通过 |
| 2026-11-12 | M2 | 修复三张 ASCII 表格的边框闭合、表头列对齐与长分支名溢出；完成 M2.1 Graph Core（--graph / --graph-format ascii\|dot\|json、列分配、合并车道、schema v1 图数据） |
| 2026-11-12 | M2 | 完成 M2.2 洞察层：集中度/bus factor/趋势/合并比例、--stale-days、--churn，五种格式统一呈现；实测 10 提交窗口 churn +2237/-184 行、6 条停滞分支 |
| 2026-11-12 | M2 | 完成 M2.3 Verdict 结论段与 HTML CSS 图表、M2.4 内置贡献者榜；M2 Gate 已达成，覆盖率 79.0%；仅剩 M2.5 死代码清理 |

## 下次启动清单（环境可销毁）

本工作区可能被销毁。恢复时先确认远端已包含全部提交：

```bash
git fetch origin && git status -sb   # main 应与 origin/main 同步
```

待办（与会话 todo 一致，全部未开始）：

1. **M2.5** 用 `go run golang.org/x/tools/cmd/deadcode@v0.24.0 ./...` 列出并清理预留死代码（`Graph`/`Edge`/`GraphRow`/`CommitList`/`GetCommitGraph` 等），同步删除对应测试。
2. **M2.5** 在 `.github/workflows/ci.yml` 加 `deadcode` 门禁，维持覆盖率 ≥60%（当前 79.0%）。
3. **M0.9** 在带 `gh` CLI 的环境验收 `gh extension install` 与首次调用的参数转发。
4. **M1 Gate** 在目标仓库启用 `examples/ci-report.yml`，验证真实 PR 自动生成报告。

恢复后的基线检查：

```bash
go build ./... && go vet ./... && go test -race -cover ./...
gofmt -l .        # 应为空
```

关键文档：`docs/ROADMAP.md`（方向与进度）、`docs/OUTPUT_SCHEMA.md`（输出契约）、`CHANGELOG.md`（变更）、`README.md`（用法）、`examples/ci-report.yml`（CI 示例）。验证数据：覆盖率 79.0%，`go test -race` 全绿，工作区干净。M3（多仓平台 / AI 摘要 / TUI）仍按决策暂缓，不在待办内。
