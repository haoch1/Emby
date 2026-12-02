<p align="center">
  <img src="assets/emby.png" width="84" alt="Emby Desktop" />
</p>

<h1 align="center">Emby Desktop</h1>

<p align="center">
  面向 Windows 11 (x64) 的 Emby / Jellyfin 桌面媒体播放器，基于 Go、Wails v3、Svelte 5 与原生 libmpv 内核构建。
</p>

<p align="center">
  <a href="https://github.com/haoch1/Emby/actions/workflows/build.yml"><img src="https://github.com/haoch1/Emby/actions/workflows/build.yml/badge.svg" alt="Build Windows (amd64)" /></a>
  <a href="https://github.com/haoch1/Emby/actions/workflows/release.yml"><img src="https://github.com/haoch1/Emby/actions/workflows/release.yml/badge.svg" alt="Release Windows" /></a>
  <a href="https://github.com/haoch1/Emby/releases"><img src="https://img.shields.io/github/v/release/haoch1/Emby?style=flat-square&color=18181B" alt="Latest Release" /></a>
  <img src="https://img.shields.io/badge/Platform-Windows%2011%20x64-18181B?style=flat-square" alt="Windows 11 x64" />
  <img src="https://img.shields.io/badge/Kernel-libmpv%20v0.42.0-27272A?style=flat-square" alt="libmpv v0.42.0" />
  <img src="https://img.shields.io/badge/Go-1.26%20(no%20CGO)-3F3F46?style=flat-square" alt="Go 1.26" />
</p>

<p align="center">
  <a href="https://github.com/haoch1/Emby/releases">获取发行版</a>
  &nbsp;|&nbsp;
  <a href="#核心特性">核心特性</a>
  &nbsp;|&nbsp;
  <a href="#系统架构">系统架构</a>
  &nbsp;|&nbsp;
  <a href="#部署说明">部署说明</a>
  &nbsp;|&nbsp;
  <a href="#构建与验证">构建与验证</a>
</p>

---

**Emby Desktop** 采用前后端分离的原生桌面架构：Go 后端实现接口调度、安全存储与本地网关，Win32 原生子窗口承载 `libmpv` 视频解码输出，上层通过 WebView2 DirectComposition 合成桌面界面与播放器覆盖层。软件支持浅色、深色与跟随系统三种外观模式，启动后即可添加并切换多个服务器。

## 核心特性

| 模块 | 实现说明 |
| :--- | :--- |
| **媒体库与检索** | 支持首页精选轮播、继续观看、最近入库及收藏视图，支持按类型、年份、排序方式筛选；支持片名与演职员跨服务器检索；首页与通用设置均支持按服务器独立控制媒体库可见性。 |
| **多服务器与线路** | 支持 Emby 与 Jellyfin 服务端接入及剪贴板连接文本解析；同一服务器可配置多条访问线路，线路测试仅执行轻量接口延迟探测，不拉取媒体分片，支持一键并发测延迟与自动选路。 |
| **合规连接策略** | 默认以单连接顺序直传方式请求媒体流，默认禁用多线程 Range 并发预取并禁用服务端转码协商（DirectPlay 优先）；为实例生成并持久化唯一 `DeviceId`，统一携带规范客户端 `User-Agent`，同时限制封面并发抓取频率并降低播放进度上报频次。 |
| **原生播放内核** | 单一集成 `libmpv v0.42.0`（纯 Go 动态库绑定，`CGO_ENABLED=0`），支持 D3D11VA / DXVA2 硬件解码与软件解码回退、HDR 色调映射预设、画面色彩均衡、章节跳转及片头片尾跳过。 |
| **双语字幕与弹幕** | 基于 `libass` 渲染原生主副双字幕，支持单剧集轨道记忆、ASS 样式保护简繁转换、在线与本地字幕加载，以及双字幕同步与可选 FFmpeg 语音端点（VAD）对齐和撤销；弹幕支持 DandanPlay v2 检索匹配、Bilibili XML 导入、关键词与正则过滤及进度条热力图。 |
| **便携运行与更新** | 三文件便携目录结构，服务器凭据使用 Windows DPAPI 加密持久化；支持图片磁盘 LRU 缓存与运行日志诊断；应用内更新采用 Ed25519 签名与 SHA-256 双重校验，原子替换并保留用户数据。 |

## 系统架构

```mermaid
%%{init: {'theme': 'base', 'themeVariables': {'fontFamily': 'Segoe UI Variable Text, Microsoft YaHei UI, sans-serif', 'fontSize': '13px', 'primaryColor': '#F4F4F5', 'primaryBorderColor': '#D4D4D8', 'primaryTextColor': '#18181B', 'lineColor': '#71717A', 'secondaryColor': '#FAFAFA', 'tertiaryColor': '#FFFFFF'}, 'flowchart': {'curve': 'monotoneY', 'nodeSpacing': 36, 'rankSpacing': 48, 'padding': 16}}}%%
flowchart TB
    classDef ui fill:#FAFAFA,stroke:#D4D4D8,stroke-width:1px,color:#18181B
    classDef core fill:#F4F4F5,stroke:#A1A1AA,stroke-width:1px,color:#18181B
    classDef media fill:#18181B,stroke:#18181B,stroke-width:1px,color:#FFFFFF
    classDef ext fill:#FFFFFF,stroke:#D4D4D8,stroke-dasharray:4 3,color:#3F3F46

    subgraph LayerUI["表示层 · Wails v3 / WebView2 DirectComposition"]
        direction LR
        AppUI["Svelte 5 桌面界面\n媒体库 / 详情 / 跨服检索 / 偏好设置"]:::ui
        Overlay["透明合成覆盖层\n悬浮控制栏 / 双字幕布局 / 60fps 弹幕 / 遥测 HUD"]:::ui
    end

    subgraph LayerGo["应用与内核层 · Go 1.26 (CGO_ENABLED=0)"]
        direction LR
        Service["业务服务层 (66 Wails RPC)\n会话状态 / 播放调度 / 硬件监控 / 签名更新"]:::core
        Gateway["本地回环网关\n单连接流代理 / 302 缓存 / 字幕转码 / 图片限流"]:::core
        Player["原生播放引擎\nWin32 VideoHost + libmpv-2.dll (D3D11VA / HDR / libass)"]:::media
    end

    subgraph LayerData["持久化与外部接口"]
        direction LR
        Store["本地存储\nDPAPI 加密配置 / 观看记录 / 图片磁盘缓存"]:::ui
        MediaServer["Emby / Jellyfin 服务器\nDirectPlay 直连 / 持久化 DeviceId"]:::ext
        AuxTool["扩展接口\nDandanPlay v2 弹幕源 / 本地 FFmpeg (可选)"]:::ext
    end

    AppUI <-- "RPC 调用与状态事件" --> Service
    Overlay <-- "视口几何同步与控制指令" --> Service
    Service --> Player
    Service --> Gateway
    Service --> Store
    Player <-- "媒体流与原始字幕" --> Gateway
    Gateway --> MediaServer
    Service --> MediaServer
    Service --> AuxTool
```

- **单窗口合成机制**：主窗口启用 `WebView2CompositionHosting` 与透明背景。视频帧绘制在底层 `Win32 VideoHost` 子窗口中，前端控制栏与弹幕画布由上层 WebView2 通过 DirectComposition 直接合成，避免多窗口遮挡与全屏层级异常。
- **输入事件收敛**：`VideoHost` 子窗口标记为 `WS_DISABLED`，窗口拖拽、鼠标响应及键盘快捷键全部由主窗口统一路由至前端处理。

## 部署说明

从 [GitHub Releases](https://github.com/haoch1/Emby/releases) 下载 `Emby-windows-amd64-portable.zip`，解压至任意可写目录后运行 `Emby.exe` 即可使用。

```text
Emby/
├── Emby.exe                     # 主程序（内嵌前端资源与应用图标）
└── runtime/
    ├── libmpv-2.dll             # libmpv 0.42.0 原生播放运行时
    └── LICENSES/
        └── LICENSE.LGPL         # 运行时开源许可文本
```

- **系统要求**：Windows 11 x64 及 Microsoft Edge WebView2 Runtime。使用「人声 VAD 字幕对齐」功能时，需系统 `PATH` 中存在 `ffmpeg.exe`。
- **数据目录**：首次启动将在可执行文件同级创建 `data/` 目录，存放加密配置文件、观看记录、封面磁盘缓存与 WebView2 用户数据；当程序所在目录无写入权限时，自动切换至 `%APPDATA%\Emby`。

## 构建与验证

构建环境需具备 Windows x64、Go 1.26.11 及 Node.js 22。在仓库根目录执行：

```powershell
# 运行打包脚本（自动完成前端检查与构建、生成 Windows 资源、校验运行时并输出 dist/）
.\build.ps1

# 静态检查与全量单元测试
$env:CGO_ENABLED = '0'
go vet ./...
go test -v -count=1 ./...
```

发布流程通过 `release.ps1` 为压缩包生成 `SHA256SUMS.txt` 与 Ed25519 签名的 `update-portable-v2.json` 更新清单。

## 第三方许可

随应用分发的开源组件、系统运行时依赖及协议说明见 [THIRD_PARTY.md](THIRD_PARTY.md)。
