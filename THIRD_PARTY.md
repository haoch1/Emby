# 第三方组件与开源许可

## 随应用分发的开源组件

- **libmpv 0.42.0**　动态加载官方 Windows x64 LGPL 构建的 `runtime/libmpv-2.dll`，负责音视频解码、渲染输出及 `libass` 字幕绘制，完整许可文本随包附带于 `runtime/LICENSES/LICENSE.LGPL`。 [mpv 发布页](https://github.com/mpv-player/mpv/releases/tag/v0.42.0)
- **Wails v3**　提供 Go 桌面应用生命周期管理、RPC 通信绑定及 WebView2 DirectComposition 宿主封装。 [Wails](https://github.com/wailsapp/wails)
- **Svelte 5 与 Bits UI**　提供响应式桌面用户界面框架及无障碍弹出层、对话框原语。 [Svelte](https://github.com/sveltejs/svelte) · [Bits UI](https://github.com/huntabyte/bits-ui)
- **Go 扩展库**　`golang.org/x/sys` 用于调用 Windows 底层 API，`golang.org/x/text` 用于本地与远程字幕字符编码识别与转换。 [x/sys](https://github.com/golang/sys) · [x/text](https://github.com/golang/text)

具体依赖版本以仓库根目录的 `go.mod`、`go.sum` 及 `frontend/package-lock.json` 为准，所有组件均遵循其各自开源协议。

## 系统运行时与可选工具

- **Microsoft Edge WebView2 Runtime**　由 Windows 系统提供，负责渲染桌面界面及叠加控制层。 [Microsoft WebView2](https://learn.microsoft.com/microsoft-edge/webview2/)
- **FFmpeg**　可选外部工具，仅在触发音频与字幕语音端点（VAD）自动对齐时通过系统 `PATH` 调用。 [FFmpeg](https://ffmpeg.org/)

## 兼容协议与接口

- **Emby / Jellyfin HTTP API**　媒体库索引、流媒体信息查询及观看进度同步协议。 [Emby](https://emby.media/) · [Jellyfin](https://jellyfin.org/)
- **DandanPlay v2 API**　弹幕检索与时间轴评论加载兼容协议。 [弹弹Play](https://www.dandanplay.com/)
