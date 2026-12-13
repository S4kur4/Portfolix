<div align="center">
  <img src="/Portfolix.png" alt="Portfolix" width="96" height="96" />

  <h1>Portfolix</h1>

  <p><strong>把散落在各券商、基金 App 与交易所的资产汇聚于一处——基于纯 Go 与 Metal GPU 渲染的本地优先 macOS 全局投资驾驶舱与 AI 投研工作台。</strong></p>
  <p><em>A local-first, GPU-rendered macOS portfolio cockpit built in pure Go—unifying stocks, funds, crypto, and multi-currency cash across brokers and exchanges with global analytics, risk guardrails, and portfolio-wide AI research.</em></p>

  <p>
    <code>macOS 13+</code> · <code>Apple Silicon &amp; Intel</code> · <code>Pure Go + MyGo</code> · <code>Local-First</code> · <code>PolyForm Noncommercial 1.0.0</code>
  </p>

  <p>
    <strong>中文</strong> | <a href="#english">English</a> · <a href="https://github.com/S4kur4/Portfolix/releases">下载最新版本 (Releases)</a>
  </p>
</div>

---

## 为什么做 Portfolix

对个人投资者而言，资产往往分散在多个基金 App、境内/境外券商、加密交易所与多币种现金账户中。每个平台都只能看到冰山一角，想知道**全局总资产、大类与币种占比、真实收益与回撤、跨渠道叠加风险**时，往往只能手动拼 Excel。

**Portfolix** 不替代券商下单，而是作为一款克制、轻快的 macOS 桌面应用，把分散在各处的全部持仓收拢到一个统一的全局视图里——既能一眼看清全景资产与风险边界，也让 AI 能真正站在**全组合视角**为你做投研分析。

<div align="center">
  <img src="/Resources/Screenshot-1.png?raw=true" alt="Portfolix 资产总览" width="760" />
</div>

---

## 核心能力

- **跨市场全局驾驶舱**：覆盖 A 股、B 股、港股、美股、公募基金、加密资产与现金，支持 `CNY` / `HKD` / `USD` / `USDT` 实时折算；提供近 30 天走势、收益与回撤双区图、盈亏日历、持仓占比与投资云图；支持免 Key 自动行情、冷启动刷新与可选后台定时更新，内置 4 套主题（紫晶 / 纸墨 / 冰蓝 / 琥珀）× 浅/深色外观。
- **全组合量化风险护栏**：围绕单一资产集中度、股票与加密总上限、加密上限、外币占比、最低现金缓冲与阶段性最大回撤 6 项核心指标，实时以「正常 / 临界 / 超限」呈现全局健康度，内置保守 / 平衡 / 进取预设与草稿保存。
- **全局视角 AI 投研与只读 MCP**：基础功能无需配置 AI 即可完整使用；按需配置你自己的 DeepSeek API Key 即可基于全组合持仓与风险护栏展开多轮投研，支持 4 档投顾风格、可编辑本地记忆、多引擎联网研究（Parallel Search、DeepSeek Search、Tavily、博查、Exa、AnySearch）、macOS 端侧语音输入，以及面向 ChatGPT / Codex、Claude、Antigravity 等本机 Agent 的只读 MCP 服务。
- **本地优先与零券商凭据**：不绑定任何券商/交易所账户，不索取密码或交易 API；账本、收益与记忆全部保存在本机，支持一键备份恢复、可撤销操作流水、30 天只读演示模式、无缝兼容 `v0.1.x` 数据及应用内签名自动更新。

<div align="center">
  <img src="/Resources/Screenshot-2.png?raw=true" alt="Portfolix AI 投研" width="760" />
</div>

---

## 技术架构与致谢

Portfolix `v0.2.0` 基于 **[MyGo](https://github.com/egoist/mygo)** 框架采用**纯 Go（`CGO_ENABLED=0`）+ Metal GPU UI** 全面重构——不依赖 Electron 或 WebView，界面与金融图表均由 GPU 直接绘制，冷启动迅速、内存与 CPU 占用极低；本地持久化采用纯 Go SQLite，语音输入通过 `purego` 调用 macOS 端侧语音识别，并内置独立只读 MCP 服务与后台行情更新登录项。

特别致谢以下开源项目：
- **[MyGo](https://github.com/egoist/mygo)**（by [@egoist](https://github.com/egoist)）——支撑了 Portfolix `v0.2.0` 全部纯 Go 桌面 UI、Metal GPU 渲染与应用内更新能力。
- **[modernc.org/sqlite](https://gitlab.com/cznic/sqlite)**、**[purego](https://github.com/ebitengine/purego)**、**[shopspring/decimal](https://github.com/shopspring/decimal)**——分别支撑了零 CGO 本地账本、本机语音桥接与高精度十进制计算。

---

## 快速开始

### 安装

1. 前往 [GitHub Releases](https://github.com/S4kur4/Portfolix/releases) 按你的 Mac 芯片下载 `Portfolix-*-arm64.dmg`（Apple Silicon）或 `Portfolix-*-x86_64.dmg`（Intel）。
2. 打开 `.dmg` 将 `Portfolix.app` 拖入 `/Applications` 即可使用，后续可在「设置 → 关于」中完成应用内更新。

**系统要求**：macOS 13.0 及以上，支持 Apple Silicon 与 Intel。

### 从源码构建

需要 macOS 13.0+、Go 1.24+ 与 Xcode Command Line Tools：

```sh
git clone https://github.com/S4kur4/Portfolix.git
cd Portfolix
./scripts/build-go-app.sh
```

同步打包 Apple Silicon 与 Intel 双架构 `.dmg`：

```sh
PORTFOLIX_ARCH=all ./scripts/package-release-dmg.sh
```

---

## 隐私与数据边界

- **本地优先**：持仓、流水、每日收益、风险护栏与本地记忆均保存在本机，不上传至任何第三方服务器。
- **公开行情与端侧语音**：行情请求仅发送标的代码与汇率对（不含份额与金额）；语音听写全程在 macOS 本机处理。
- **按需启用 AI / MCP**：仅在你主动发起 AI 投研、联网研究或授权本机 MCP 客户端时，才向你指定的服务或本地 Agent 提供必要组合上下文。

---

## 许可与商标

自 `v0.2.0` 起，Portfolix 源代码公开并采用 **[PolyForm Noncommercial License 1.0.0](LICENSE)** 授权：
- **免费个人与非商业使用**：可免费下载、使用、阅读源码、学习、修改与非商业分发。
- **禁止商用与售卖**：未经作者书面商业授权，禁止用于任何商业目的、售卖、付费打包或对外商业服务。如需商业授权，请联系项目维护者。

Portfolix 名称、Logo、App Icon 与品牌资产不随代码自动授予商标许可，详见 [`TRADEMARK.md`](TRADEMARK.md)。

---

<a id="english"></a>

# English

[中文](#portfolix) | **English** · [Download Latest Release](https://github.com/S4kur4/Portfolix/releases)

> **A local-first, GPU-rendered macOS portfolio cockpit built in pure Go—unifying stocks, funds, crypto, and multi-currency cash across brokers and exchanges with global analytics, risk guardrails, and portfolio-wide AI research.**

## Why Portfolix

Individual investors rarely hold everything in one place. Mutual funds, domestic/offshore equities, crypto exchanges, and multi-currency cash are scattered across apps—leaving no clean way to see true net worth, real drawdown, or overlapping cross-account risks without fragile spreadsheets.

**Portfolix** brings all your holdings into one calm, fast, GPU-rendered macOS desktop app so you can monitor portfolio-wide performance and risk at a glance, and let AI reason over your **entire** portfolio on demand.

## Core Capabilities

- **Unified Multi-Market Cockpit**: Track A-shares, B-shares, HK/US stocks, public funds, crypto, and cash with instant `CNY` / `HKD` / `USD` / `USDT` conversion; includes 30-day trend, Returns & Drawdown dual chart, P&L Calendar, Holding Mix, Investment Cloud, keyless auto quotes, and 4 themes (Amethyst / Paper / Ice / Amber) × Light/Dark.
- **Portfolio-Wide Risk Guardrails**: 6 quantitative guardrails (single-position concentration, equities + crypto cap, crypto cap, FX exposure, minimum cash buffer, and max drawdown tolerance) with live *Normal / Approaching / Breached* status, presets, and draft saving.
- **Portfolio-Wide AI Research & Read-Only MCP**: Core tracking works completely without AI. Optionally bring your own DeepSeek API key for multi-thread portfolio research, 4 advisor styles, editable local memory, web research (Parallel Search, DeepSeek Search, Tavily, Bocha, Exa, AnySearch), on-device macOS voice dictation, and a built-in read-only MCP server for local AI agents (ChatGPT / Codex, Claude, Antigravity, etc.).
- **Local-First & Zero Brokerage Logins**: Never asks for brokerage passwords, cookies, or trading APIs. Everything stays locally in SQLite with one-click backup/restore, reversible activity records, a 30-day read-only Demo Mode, seamless `v0.1.x` migration, and signed in-app updates.

## Architecture & Acknowledgements

Portfolix `v0.2.0` is rebuilt in **Pure Go (`CGO_ENABLED=0`)** on **[MyGo](https://github.com/egoist/mygo)**—no Electron or WebView overhead, with Metal GPU-rendered views and charts, instant startup, and low memory usage. Persistence runs on pure-Go SQLite, on-device macOS dictation is bridged in-process via `purego`, and read-only MCP and scheduled quote refresh run as lightweight companion binaries.

Special thanks to:
- **[MyGo](https://github.com/egoist/mygo)** (by [@egoist](https://github.com/egoist)) — powering Portfolix `v0.2.0`'s pure-Go desktop UI, Metal GPU rendering, and signed in-app updater.
- **[modernc.org/sqlite](https://gitlab.com/cznic/sqlite)**, **[purego](https://github.com/ebitengine/purego)**, and **[shopspring/decimal](https://github.com/shopspring/decimal)** — enabling our zero-CGO local ledger, native speech bridge, and exact decimal arithmetic.

## Getting Started

### Install

1. Download `Portfolix-*-arm64.dmg` (Apple Silicon) or `Portfolix-*-x86_64.dmg` (Intel) from [GitHub Releases](https://github.com/S4kur4/Portfolix/releases).
2. Open the `.dmg` and drag `Portfolix.app` into `/Applications`. Future updates can be installed directly from **Settings → About**.

**Requirements**: macOS 13.0+ · Apple Silicon & Intel.

### Build from Source

Requires macOS 13.0+, Go 1.24+, and Xcode Command Line Tools:

```sh
git clone https://github.com/S4kur4/Portfolix.git
cd Portfolix
./scripts/build-go-app.sh
```

To package both Apple Silicon and Intel `.dmg` installers:

```sh
PORTFOLIX_ARCH=all ./scripts/package-release-dmg.sh
```

## Privacy & Data Boundaries

- **Local by default**: Your ledger, returns history, guardrails, and research memory remain on your Mac.
- **Public quotes & local speech**: Quote requests send only asset symbols and FX pairs (never quantities or amounts); dictation runs locally on macOS.
- **Opt-in AI & MCP**: Portfolio context is only sent when you actively invoke AI research, web search, or authorize a local MCP client.

## License & Trademark

Starting with `v0.2.0`, Portfolix is source-available under the **[PolyForm Noncommercial License 1.0.0](LICENSE)**:
- **Free for personal & noncommercial use**: You may freely use, study, modify, and share the software for noncommercial purposes.
- **No commercial use or resale**: Commercial use, resale, paid redistribution, or commercial hosting is prohibited without a separate commercial license from the maintainer.

The Portfolix name, logo, App Icon, and brand assets are not automatically licensed as trademarks. See [`TRADEMARK.md`](TRADEMARK.md).
