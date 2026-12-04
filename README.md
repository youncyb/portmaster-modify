# Portmaster Modify

> **说明**：本仓库是 [Safing/Portmaster](https://github.com/safing/portmaster) 的 **非官方修改版**（fork），在 GPL-3.0 下发布。  
> 与官方无隶属关系；商标与品牌归 Safing 所有。SPN 等云端付费服务仍以官方账号/套餐为准。

基于上游 Portmaster，本修改版主要调整如下。

## 本仓库修改说明

### 1. 免费启用原 Plus 能力（本地功能）

无需登录 Safing 账号、无需 Plus 套餐即可使用：

| 功能 | 官方 | 本修改版 |
|------|------|----------|
| **Bandwidth Visibility**（带宽可视） | Plus（`bw-vis`） | 默认可用 |
| **Network History**（网络历史） | Plus（`history`） | 默认可用（仍尊重应用内「启用历史」开关） |

> SPN 等依赖官方网络与订阅的功能 **未** 解锁。

### 2. Dashboard：近期带宽可视

- **Recent Top Consumers**：按应用汇总收/发流量（环形图）
- **Recent Bandwidth Usage**：近期总带宽时序（折线图）

![Recent Top Consumers 与 Recent Bandwidth Usage](docs/images/mod-recent-bandwidth.png)

### 3. Dashboard：按日 / 周 / 月的应用流量统计（新增）

新增 **App Bandwidth by Period**：

- 切换 **Day / Week / Month**
- 周期内 **总下载 / 总上传 / 合计**
- 按应用横向柱状图（绿=下载，蓝=上传）
- 显示应用图标与名称
- 数据持久化在本地 `history.bandwidth_app_daily`（`history.db`）

![App Bandwidth by Period（日/周/月）](docs/images/mod-app-bandwidth-period.png)

### 4. 联网 Prompt 通知更易识别

系统通知（Windows toast）调整：

- **标题**：应用名称（不再固定为 “Connection Prompt”）
- **正文**：精简可执行路径 + 目标（如 `父目录\程序.exe → example.com`）
- 路径过长时自动缩短，兼顾通知栏长度

### 5. Dashboard：最近应用连接规则（新增）

新增 **Recent App Connection Rules**，集中查看并快速改写各应用的出站 / 入站规则，无需逐个进入 App 设置页。

#### 列表

- 展示各应用的 Outgoing / Incoming 规则（Allow / Block）
- 显示应用图标、方向、动作、主机（域名 / IP）、**逐条编辑时间**
- 按编辑时间倒序排列，便于处理刚通过 Prompt 或连接菜单新增的规则
- 时间保存在 profile 数据库（`filter/ruleEditTimesJson`）；**修改一条只更新该条时间**，不会带动同 App 其它规则

![Recent App Connection Rules 列表](docs/images/mod-recent-rules-list.png)

#### 就地编辑

点击 **Edit** 展开编辑面板：

| 能力 | 说明 |
|------|------|
| **Allow / Block** | 写入 `+` / `-` 规则（引擎原生支持） |
| **Prompt** | 删除该条明确规则，流量回落到应用默认动作（常为 Ask） |
| **Host / Entity** | 可改 IP、域名、通配符、CIDR、LAN 等 |
| **Exact Domain** | 收敛为精确域名 |
| **Zone (.domain)** | 改为 `.example.com`（含主域与子域） |
| **name.*** | 前缀通配快捷 |
| **Open App Settings** | 跳转到该应用完整设置页 |

![Recent App Connection Rules 编辑面板](docs/images/mod-recent-rules-edit.png)

#### 规则语法提示

- `.example.com`：主域 + 所有子域  
- `example.com`：仅该 FQDN  
- `*cdn*`：包含匹配  
- IP / CIDR / `LAN` / `Internet` 等同样支持  
- 引擎层规则本身只有 Allow/Block；Prompt 通过“删除规则”实现，不是第三条规则类型  

### 6. 分支说明（本 fork）

| 分支 | 用途 |
|------|------|
| `development` | 跟踪官方干净基线 |
| `modify` | 仅包含本仓库改动 |
| `main` | 官方基线 + 本仓库改动（默认发布分支） |

同步上游示例：

```bash
git fetch origin
git checkout development && git merge origin/development
git checkout modify && git merge development
git checkout main && git merge modify
```

### 7. Windows 安装与更新

不再需要「先装官方版，再手工替换」。本仓库提供独立安装脚本，自己完成组件下载、服务注册、驱动加载和启动项。

#### 7.1 一次性安装（推荐）

脚本路径：

```text
packaging/windows/dev_helpers/install_portmaster.ps1
```

**请用普通用户运行**（不要以管理员启动 PowerShell）。脚本会自动：

1. 下载官方组件（`portmaster-core.exe`、`portmaster.zip`、`portmaster.exe`、`WebView2Loader.dll`、`portmaster-core.dll`、`assets.zip`、`portmaster-kext.sys`）
2. 弹出 UAC，提权完成服务注册与启动

```powershell
cd packaging\windows\dev_helpers

# 全新安装（默认 D:\app\Portmaster）
.\install_portmaster.ps1

# 指定目录与版本
.\install_portmaster.ps1 -InstallDir "C:\apps\Portmaster" -Version 2.2.9

# 覆盖代理（默认自动探测）
.\install_portmaster.ps1 -Proxy http://127.0.0.1:1086

# 只下载，不注册服务
.\install_portmaster.ps1 -InstallDir "D:\app\Portmaster" -SkipService
```

**为什么分两阶段**：本机 HTTP 代理通常只对普通用户令牌可用。UAC 提权后的进程连接 `127.0.0.1:<代理端口>` 可能被系统拒绝（`socket access permissions`）。因此下载在提权前完成，提权阶段只部署文件和注册服务。

**下载路由**：先实际请求一次探针 URL（`updates.safing.io` 上的小文件），根据结果选择路由，而不是只看端口是否监听。

1. 显式 `-Proxy`：先测该代理
2. 直连：探针成功则直连
3. 自动候选：`HTTPS_PROXY` / `HTTP_PROXY` / `ALL_PROXY` 环境变量，以及 `127.0.0.1:1086`、`7890`、`10809`、`8080`、`1080`
4. 全部失败：在控制台提示手动输入代理 URL（最多 3 次）

`-NoProxy` 强制直连；`-NonInteractive` 关闭手动输入提示。单个文件下载失败时仍会回退直连重试。

常用参数：

| 参数 | 说明 |
|------|------|
| `-InstallDir` | 安装目录，默认 `D:\app\Portmaster` |
| `-Version` | core / UI / kext 版本，默认 `2.2.9` |
| `-AppVersion` | 桌面壳版本，默认 `2.2.8`（通常比 core 慢一版） |
| `-Proxy <url>` | 显式 HTTP 代理 |
| `-NoProxy` | 强制直连，跳过代理探测 |
| `-CorePath` / `-UiZipPath` / `-KextPath` | 用本地编译产物覆盖下载结果 |
| `-SkipDownload` | 不下载，使用目录已有文件 |
| `-SkipService` | 只准备文件，不注册/启动服务 |
| `-Force` | 重新下载已有文件 |

脚本会写入：

- 服务 `PortmasterCore`（`LocalSystem`，自动启动）
- 开机启动项 `HKLM\...\Run\Portmaster`
- 卸载项 `HKLM\...\Uninstall\Portmaster`，卸载脚本为安装目录下 `Uninstall-Portmaster.ps1`

驱动服务 `PortmasterKext` 由 core 启动时自动创建，无需单独注册。

#### 7.2 更新已安装实例

**方式 A：官方新版本**

```powershell
.\install_portmaster.ps1 -InstallDir "D:\app\Portmaster" -Version 2.2.9 -Force
```

**方式 B：本仓库编译产物**（先跑 `build_local_package.ps1`）

```powershell
.\install_portmaster.ps1 -InstallDir "D:\app\Portmaster" -SkipDownload `
  -CorePath ..\..\..\.tmp-build\portmaster-core.exe `
  -UiZipPath ..\..\..\.tmp-build\portmaster-ui.zip `
  -KextPath  ..\..\..\.tmp-build\portmaster-kext_v2-1-2.sys
```

安装完成后 **完全退出并重新打开** 桌面端；只刷新页面可能仍是旧 UI。

#### 7.3 编译打包（可选）

脚本：`packaging/windows/dev_helpers/build_local_package.ps1`

依赖 Go、Node.js/npm。

```powershell
cd packaging\windows\dev_helpers

# production UI
.\build_local_package.ps1

# 开发配置 UI + npm 代理
.\build_local_package.ps1 -Development -Proxy http://127.0.0.1:1086

# 编译后直接调用独立安装脚本
.\build_local_package.ps1 -Install -InstallDir "D:\app\Portmaster"
```

产物：

```text
packaging/windows/dev_helpers/dist/local-package/
  portmaster-core.exe
  portmaster.zip
  REPLACE.txt
```

#### 7.4 组件与数据

| 组件 | 文件 | 来源 |
|------|------|------|
| 核心服务 | `portmaster-core.exe` | 本仓库编译或官方下载 |
| Web UI | `portmaster.zip` | 本仓库编译或官方下载 |
| 桌面壳 | `portmaster.exe` | 官方下载（无需自编） |
| 驱动 | `portmaster-kext.sys` | 官方签名版本（v2.2.9 对应 2.1.2） |
| 资源 / DLL | `assets.zip`、`portmaster-core.dll`、`WebView2Loader.dll` | 官方下载 |

- UI 由 core 从同目录 `portmaster.zip` 加载。
- 数据目录 `C:\ProgramData\Portmaster`，包含 `config.json`、`logs`、`databases`（含 `history.db`）、`intel`。
- 卸载时服务与启动项会移除，程序目录与数据目录保留。

#### 7.5 与官方安装器的区别

| 项目 | 官方安装器 | 本脚本 |
|------|------------|--------|
| 服务注册 | 是 | 是 |
| 驱动加载 | 是 | 是（core 自动创建） |
| 开机启动项 | 是 | 是 |
| 卸载项 | 是（`uninstall.exe`） | 是（`Uninstall-Portmaster.ps1`） |
| 需要先装官方版 | — | **否** |
| 安装包签名 | 有 | 无（脚本） |

若需要正式的 `.exe`/`.msi` 安装包，仍请参考 `packaging/README.md` 与 `earthly +release-prep` 流程。

---

# Get Peace of Mind <br> with [Easy Privacy](https://safing.io/)

Portmaster is a free and open-source application firewall that does the heavy lifting for you.
Restore privacy and take back control over all your computer's network activity.

With great defaults your privacy improves without any effort. And if you want to configure and control everything down to the last detail - Portmaster has you covered too. Developed in the EU 🇪🇺, Austria.

__[Download for Free](https://safing.io/download/)__

__[About Us](https://safing.io/about/)__

![Portmaster User Interface](https://safing.io/assets/img/page-specific/landing/portmaster-thumbnail.png?)

_seen on:_  

[<img src="https://safing.io/assets/img/external/heise_online.svg" height="35">](https://www.heise.de/tests/Datenschutz-Firewall-Portmaster-im-Test-9611687.html)
&nbsp;&nbsp;&nbsp;
[![ghacks.net](https://safing.io/assets/img/external/ghacks.png)](https://www.ghacks.net/2022/11/08/portmaster-1-0-released-open-source-application-firewall/)
&nbsp;&nbsp;&nbsp;
[![Techlore](https://safing.io/assets/img/external/techlore.png)](https://www.youtube.com/watch?v=E8cTRhGtmcM)
&nbsp;&nbsp;&nbsp;
[![Lifehacker](https://safing.io/assets/img/external/logos/lifehacker.webp)](https://lifehacker.com/the-lesser-known-apps-everyone-should-install-on-a-new-1850223434)

## [Features](https://safing.io/features/)

1. Monitor All Network Activity
2. Full Control: Block Anything
3. Automatically Block Trackers & Malware
4. Set Global & Per‑App Settings
5. Secure DNS (Doh/DoT)
6. Record and Search Network Activity（本修改版默认可用；官方为 [$](https://safing.io/pricing/)）
7. Per-App Bandwidth Usage（本修改版默认可用，并增强日/周/月统计；官方为 [$](https://safing.io/pricing/)）
8. [SPN, our Next-Gen Privacy Network](https://safing.io/spn/) ([$$](https://safing.io/pricing/))

# Technical Introduction

Portmaster is a privacy suite for your Windows and Linux desktop.

### Base Technology

- Portmaster integrates into network stack using nfqueue on Linux and a kernel driver (WFP) on Windows.
- Packets are intercepted at the raw packet level - every packet is seen and can be stopped.
- Ownership of connections is found using eBPF and `/proc` on Linux and a kernel driver and the IP Helper API (`iphlpapi.dll`) on Windows.
- Most settings can be defined per app, which can be matched in different ways.
- Support for special processes with weird or concealed paths/actors:
  - Snap, AppImage and Script support on Linux
  - Windows Store apps and svchost.exe system services support on Windows
- Everything is 100% local on your device. (except the SPN, naturally)
  - Updates are fully signed and downloaded automatically.
  - Intelligence data (block lists, geoip) is downloaded and applied automatically.
- The Portmaster Core Service runs as a system service, the UI elements (App, Notifier) run in user context.
- The main UI still uses electron as a wrapper :/ - but this will change in the future. You can also open the UI in the browser

### Feature: Secure DNS

- Portmaster intercepts "astray" DNS queries and reroutes them to itself for seamless integration.
- DNS queries are resolved by the default or configured DoT/DoH resolvers.
- Full support for split horizon and horizon validation to defend against rebinding attacks.

### Feature: Privacy Filter

- Define allowed network scopes: Localhost, LAN, Internet, P2P, Inbound.
- Easy rules based on Internet entities: Domain, IP, Country and more.
- Filter Lists block common malware, ad, tracker domains etc.

### Feature: Network History ($)

- Record connections and their details in a local database and search all of it later
- Auto-delete old history or delete on demand

### Feature: Bandwidth Visibility ($)

- Monitor bandwidth usage per connection and app

### Feature: SPN - Safing Privacy Network ($$)

- A Privacy Network aimed at use cases "between" VPN and Tor.
- Uses onion encryption over multiple hops just like Tor.
- Routes are chosen to cover most distance within the network to increase privacy.
- Exits are chosen near the destination server. This automatically geo-unblocks in many cases.
- Exclude apps and domains/entities from using SPN.
- Change routing algorithm and focus per app.
- Nodes are hosted by Safing (company behind Portmaster) and the community.
- Speeds are pretty decent (>100MBit/s).
- Further Reading: [SPN Whitepaper](https://safing.io/files/whitepaper/Gate17.pdf)

## Documentation

All details and guides in the dedicated [wiki](https://wiki.safing.io/)

- [Getting Started](https://wiki.safing.io/en/Portmaster/App)
- Install
  - [on Windows](https://wiki.safing.io/en/Portmaster/Install/Windows)
  - [on Linux](https://wiki.safing.io/en/Portmaster/Install/Linux)
- [Contribute](https://wiki.safing.io/en/Contribute)
- [VPN Compatibility](https://wiki.safing.io/en/Portmaster/App/Compatibility#vpn-compatibly)
- [Software Compatibility](https://wiki.safing.io/en/Portmaster/App/Compatibility)
- [Architecture](https://wiki.safing.io/en/Portmaster/Architecture)
- [Settings Handbook](https://docs.safing.io/portmaster/settings)
- [Portmaster Developer API](https://docs.safing.io/portmaster/api)

# Build Portmaster Yourself (WIP)

1. [Install Earthly CLI](https://earthly.dev/get-earthly)
2. [Install Docker Engine](https://docs.docker.com/engine/install/)
3. Run `earthly +release`
4. Find artifacts in `./dist`
