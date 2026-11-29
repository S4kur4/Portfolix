<div align="center">
  <img src="/Portfolix.png" alt="Portfolix" width="96" height="96" />

  <h1>Portfolix</h1>

  <p><strong>把散落在各券商、基金 App 与交易所的资产汇聚于一处——本地优先的 macOS 全局投资驾驶舱与 AI 投研工作台。</strong></p>
  <p><em>A local-first macOS portfolio cockpit that unifies stocks, funds, crypto, and multi-currency cash across brokers and exchanges—with global analytics, risk guardrails, and portfolio-wide AI research.</em></p>

  <p>
    <code>macOS 15+</code> · <code>Apple Silicon</code> · <code>Local-First</code> · <code>Zero Brokerage Login</code> · <code>Apache-2.0</code>
  </p>

  <p>
    <strong>中文</strong> | <a href="#english">English</a> · <a href="https://github.com/S4kur4/Portfolix/releases">下载最新版本 (Releases)</a>
  </p>
</div>

---

## 为什么做 Portfolix

对个人投资者而言，资产往往天然是分散的：公募基金买在不同的理财 App，A 股分散在多个境内券商，港股与美股放在境外券商，加密资产留在 OKX、币安等交易所，手里还有人民币、港币、美元和稳定币现金。

每个平台都只能看到冰山一角。你想知道自己**全局到底有多少资产、各大类资产和币种占比是否失衡、跨市场叠加起来是不是把筹码押在了同一种风险上、过去一段时间的真实收益与回撤如何**时，往往只能靠手动拼 Excel。

**Portfolix 正是为此而生**：它不替代券商下单，而是用一款克制、原生的 macOS 应用，把你散落各处的全部持仓收拢到一个**统一的全局真相视图**里——让你一眼看清全景资产分布与风险边界，也让 AI 第一次能真正站在**全组合视角**为你提供有深度的投研分析。

<div align="center">
  <img src="/Resources/Screenshot-1.png?raw=true" alt="Portfolix 资产总览" width="760" />
</div>

---

## 核心能力

### 1. 跨市场统一视图与可视化驾驶舱

把不同市场、不同平台、不同币种的资产放进同一张仪表盘：

- **全品类多币种覆盖**：支持记录 A 股、B 股、港股、美股、公募基金、加密资产与现金，支持 `CNY` / `HKD` / `USD` / `USDT` 一键实时折算。
- **全局收益与波动透视**：组合价值与近 30 天走势、**收益波动**双区图（浮盈曲线、历史回撤水下带、最大回撤、年化波动率与胜率）、**盈亏日历**（日历 / 柱状图切换）、**持仓占比**与可点击定位的**主要持仓**列表。
- **投资云图**：支持在「今日盈亏」（按当日盈亏体量加权）与「投资分布」（按资产类别或 AI 识别的实际投资主题归类）间一键切换。
- **免 Key 自动行情**：支持自动行情的股票、基金与加密资产可直接获取公开报价，无需配置行情 API Key；每次冷启动自动刷新一次价格，亦可在设置中开启后台定时更新。

### 2. 全组合量化风险护栏

单看某一个券商账户，往往意识不到跨平台叠加后的真实风险。Portfolix 在全局层面提供可量化的**风险偏好**单页工作台：

- **6 项核心护栏**：单一资产集中度上限、股票与加密资产总上限、加密资产上限、外币资产占比上限、最低现金缓冲下限、阶段性最大回撤容忍（联动组合真实历史回撤）。
- **三档直观状态**：实时以「正常 / 临界 / 超限」呈现全局健康度，内置保守型、平衡型、进取型预设护栏，支持草稿预览与显式保存。

### 3. 站在全局视角的 AI 投研与只读 MCP

基础全局视图与风险护栏无需配置 AI 即可完整使用；当你需要更深度的全局研判时，按需开启 **AI 投研**：

<div align="center">
  <img src="/Resources/Screenshot-2.png?raw=true" alt="Portfolix AI 投研" width="760" />
</div>

- **真正理解全组合上下文**：基于你的跨市场持仓、历史收益与 6 项风险护栏展开对话——穿透不同渠道买到的重复暴露（如多只同类指数/科技标的）、评估因子集中度、对照护栏做模拟调仓推演。
- **可控的投研工作流**：支持多会话线程管理、4 档投顾风格（稳重顾问 / 严格风控 / 极简要点 / 深度投研）与可查看/编辑/删除的本地投研记忆。
- **自带 Key 与按需联网研究**：使用你自己的 DeepSeek API Key；按需在「基础分析」与「联网研究」间切换（支持 Parallel Search、DeepSeek Search、Tavily、博查、Exa、AnySearch）。
- **内置只读 MCP 服务**：可授权本机 Agent 安全只读查询你的持仓、收益与操作记录，支持 ChatGPT / Codex、Claude、Antigravity、DeepSeek Harness 与 WorkBuddy（客户端配置参考可在 App 内一键复制）。

### 4. 本地优先、零券商凭据与低摩擦录入

- **绝不索取券商权限**：不绑定任何券商或交易所账户，不需要密码、Cookie 或交易 API，也不执行真实交易。
- **纯本机存储与完整备份**：所有持仓、操作流水、历史收益、报价缓存、风险偏好与投研记录默认保存在本机 SQLite，支持一键导出与恢复完整备份。
- **精细账本与便捷录入**：完整支持添加、买入、卖出、现金转出、余额校准与可撤销操作记录；内置本机语音识别录入，减少手动填写成本。
- **只读演示模式**：全新安装默认开启 **30 天多币种只读演示模式**，无需填数据即可直接体验完整图表、风险护栏与交互，随时一键关闭切回个人真实账本（老用户亦可在「设置 → 数据管理」中随时开关，且永不污染个人数据）。

---

## 快速开始

### 安装

1. 前往 [GitHub Releases](https://github.com/S4kur4/Portfolix/releases) 下载最新版本的 `Portfolix-*.dmg`。
2. 打开 `.dmg`，将 `Portfolix.app` 拖入 `/Applications`（应用程序）文件夹即可启动。

**系统要求**：macOS 15.0 及以上，Apple Silicon（`arm64`）。

### 从源码构建

```sh
git clone https://github.com/S4kur4/Portfolix.git
cd Portfolix
./scripts/build-app.sh
```

---

## 隐私与数据边界

- **默认完全本地运行**：持仓、操作记录、每日收益、风险护栏与本地记忆均保存在本机，不会上传到任何第三方服务器。
- **公开行情**：仅向公开行情源请求标的报价与汇率，不发送你的持仓份额或金额。
- **AI 与 MCP 边界**：仅在你主动启用 AI 投研、联网研究或授权本机外部 MCP 客户端时，相关组合上下文才会发送至你指定的模型/搜索服务或已授权的本地 Agent。

---

## 许可证

Portfolix 源代码采用 Apache License 2.0 授权，详见 [`LICENSE`](LICENSE)。

Portfolix 名称、Logo、App Icon 与品牌资产不随代码自动授予商标许可，详见 [`TRADEMARK.md`](TRADEMARK.md)。

---

<a id="english"></a>

# English

[中文](#portfolix) | **English** · [Download Latest Release](https://github.com/S4kur4/Portfolix/releases)

> **A local-first macOS portfolio cockpit that unifies stocks, funds, crypto, and multi-currency cash scattered across brokers and exchanges—with global analytics, risk guardrails, and portfolio-wide AI research.**

## Why Portfolix

Individual investors rarely hold everything in one place. Mutual funds sit in wealth-management apps, domestic equities live across multiple local brokerages, US/HK stocks sit in offshore brokers, crypto lives on exchanges like OKX or Binance, and cash is split across currencies.

Every app only shows a narrow slice. Answering simple, high-stakes questions—*What is my true total net worth? How concentrated am I across markets and currencies? What has my real drawdown been? Am I unknowingly doubling down on the same risk factor across different accounts?*—usually degrades into fragile spreadsheets.

**Portfolix was built to give you one unified global vantage point.** It is a calm, native, local-first macOS workspace that brings every fragmented holding into a single structured view—so you can track performance and risk across your entire portfolio at a glance, and let AI reason over your **complete** portfolio when you want deeper research.

## Core Capabilities

### 1. Unified Multi-Market Portfolio Cockpit
- **All major asset classes & currencies**: Track A-shares, B-shares, Hong Kong and US stocks, public funds, crypto assets, and cash, with instant valuation switching across `CNY`, `HKD`, `USD`, and `USDT`.
- **Global performance & risk visuals**: Portfolio Value with a 30-day trend, a dual-pane **Returns & Drawdown** chart (unrealized P&L curve, underwater drawdown band, max drawdown, annualized volatility, and win rate), an adaptive **P&L Calendar** (calendar and bar views), **Holding Mix**, and clickable **Primary Positions**.
- **Investment Cloud**: Switch between **Today's P&L** (weighted by daily P&L magnitude) and **Investment Distribution** (by asset class or AI-identified underlying investment themes).
- **Keyless automatic quotes**: Supported stocks, funds, and crypto fetch public market quotes with no market-data API key required. Prices refresh automatically on each fresh app launch, with optional scheduled background updates.

### 2. Portfolio-Wide Quantitative Risk Guardrails
- **6 global guardrails**: Single-position concentration cap, combined equities + crypto cap, crypto cap, foreign-currency exposure cap, minimum cash reserve, and max drawdown tolerance (evaluated directly against your portfolio's real drawdown history).
- **3-tier live status**: Clear *Normal / Approaching / Breached* indicators with Conservative, Balanced, and Growth presets, draft previewing, and explicit save controls.

### 3. Portfolio-Wide AI Research & Read-Only MCP
Core tracking, visualization, and risk guardrails work completely without AI. When you want deeper analysis, enable **AI Insights** on demand:
- **Global portfolio context**: Because your fragmented holdings live in one ledger, the AI agent can inspect cross-account overlap, hidden factor concentration, guardrail status, and simulated rebalancing scenarios.
- **Controlled research workflow**: Multi-thread conversations, 4 advisor personas (Balanced Advisor, Strict Risk Officer, Concise Brief, Deep Researcher), and transparent local research memory you can inspect, edit, or delete anytime.
- **Bring your own key & optional web research**: Uses your own DeepSeek API key, with optional web research via Parallel Search, DeepSeek Search, Tavily, Bocha, Exa, or AnySearch.
- **Built-in read-only MCP server**: Authorize local AI agents—including ChatGPT / Codex, Claude, Antigravity, DeepSeek Harness, and WorkBuddy—to securely query your holdings, returns, and activity records (with ready-to-copy client configs inside the app).

### 4. Local-First, Zero Brokerage Credentials & Low-Friction Entry
- **No brokerage logins**: Portfolix never connects to brokerage or exchange accounts, never asks for passwords, cookies, or trading keys, and never executes trades.
- **Local SQLite & full backups**: Holdings, activity logs, daily returns, cached quotes, risk profiles, and research history stay on your Mac by default, with one-click backup export and restore.
- **Auditable bookkeeping & voice input**: Supports additions, buys, sells, cash withdrawals, balance reconciliations, reversible records, and on-device speech dictation.
- **Read-only 30-day Demo Mode**: New installs open with a realistic multi-currency demo portfolio so you can explore every chart and guardrail immediately without touching your real ledger (toggleable anytime in **Settings → Data Management**).

## Getting Started

1. Download the latest `Portfolix-*.dmg` from [GitHub Releases](https://github.com/S4kur4/Portfolix/releases).
2. Open the `.dmg` and drag `Portfolix.app` into `/Applications`.

**Requirements**: macOS 15.0+ · Apple Silicon (`arm64`).

To build from source:

```sh
git clone https://github.com/S4kur4/Portfolix.git
cd Portfolix
./scripts/build-app.sh
```

## Privacy & Data Boundaries

- **Local by default**: Your ledger, returns history, risk guardrails, and research memory remain on your Mac.
- **Public market quotes**: Only asset symbols and FX pairs are queried for public prices—your share quantities and amounts are never sent to quote providers.
- **Opt-in AI & MCP**: Portfolio context is only shared when you actively invoke AI research, web search, or authorize a local MCP client.

## License

Portfolix source code is licensed under the Apache License 2.0. See [`LICENSE`](LICENSE).

The Portfolix name, logo, App Icon, and brand assets are not automatically licensed as trademarks. See [`TRADEMARK.md`](TRADEMARK.md).
