<div align="center">
  <p><strong>Oopz Desktop</strong></p>
  <p>把 <a href="https://web.oopz.cn">web.oopz.cn</a> 装进一个 macOS / Linux 原生窗口。语音、屏幕共享、组队广场与登录态留在同一个应用里。</p>
  <p>
    <a href="https://github.com/rootphantomer/oopz-desktop/releases"><img src="https://img.shields.io/github/v/release/rootphantomer/oopz-desktop?style=flat-square" alt="Latest release" /></a>
    <a href="https://github.com/rootphantomer/oopz-desktop/actions/workflows/ci.yml"><img src="https://img.shields.io/github/actions/workflow/status/rootphantomer/oopz-desktop/ci.yml?branch=main&style=flat-square" alt="CI status" /></a>
    <img src="https://img.shields.io/badge/macOS-13%2B-blue?style=flat-square" alt="macOS 13 or newer" />
    <img src="https://img.shields.io/badge/macOS-11%2B%20legacy-orange?style=flat-square" alt="macOS 11+ legacy build" />
    <img src="https://img.shields.io/badge/Linux-x64%20%7C%20arm64-blue?style=flat-square" alt="Linux x64 and arm64" />
    <img src="https://img.shields.io/badge/Electron-45-0a9b8f?style=flat-square" alt="Electron 45" />
    <img src="https://img.shields.io/badge/MyGo-Go%20rewrite-00ADD8?style=flat-square" alt="MyGo rewrite available" />
    <img src="https://img.shields.io/badge/license-MIT-green?style=flat-square" alt="MIT license" />
  </p>
  <p><a href="assets/readme-hero.jpg"><img src="assets/readme-hero.jpg" width="900" alt="Oopz Desktop 显示游戏社区、组队广场与热门推荐" /></a></p>
  <p><sub>真实界面：游戏社区、组队广场、热门推荐与麦克风 / 共享入口都在一个原生窗口里。</sub></p>
</div>

Oopz Desktop 是一个 Electron 壳，只负责窗口、权限、托盘、更新与文件下载；业务界面全部交给 `web.oopz.cn`。本文件覆盖安装、开发、打包、发布与已知限制。

项目同时提供 `mygo/` 下的 Go 重写版（MyGo），与 Electron 版在同一 Release 中发布，产物前缀为 `oopz-mygo-*`；详见下文「MyGo 版」与 [`mygo/README.md`](mygo/README.md)。

## 为什么是 Oopz Desktop？

<table>
  <tr>
    <td width="50%" valign="top">
      <p><strong>登录态是持久的。</strong> 所有窗口与 session 都使用 <code>persist:oopz</code> 分区，Cookie、SessionStorage 与 IndexedDB 跨启动保留。重启应用不会退回登录页。</p>
    </td>
    <td width="50%" valign="top">
      <p><strong>权限按需申请。</strong> 来源必须是 <code>https:</code> 且主机名精确命中 <code>oopz.cn</code> / <code>web.oopz.cn</code>；麦克风、摄像头、屏幕共享等权限由页面使用时触发，不由壳提前弹出。</p>
    </td>
  </tr>
  <tr>
    <td width="50%" valign="top">
      <p><strong>窗口不打扰。</strong> 关闭窗口即隐藏到菜单栏托盘；位置与大小防抖保存并在下次启动时校验屏幕范围；Dock 角标读取标题里的未读数；渲染进程崩溃会在 60 秒内最多自动恢复 3 次。</p>
    </td>
    <td width="50%" valign="top">
      <p><strong>边界写得清楚。</strong> 外链交给系统浏览器且协议白名单只含 http / https / mailto / tel；页面导航只在 Oopz 域名内跳转；断网显示本地离线页，重试固定回首页。</p>
    </td>
  </tr>
</table>

**单窗口。** `setWindowOpenHandler` 一律拒绝新窗口；白名单域名通过 `loadURL()` 留在当前窗口，其他链接才交给系统浏览器。**屏幕共享按系统能力回退：** macOS 15+ 使用系统选择器，macOS 13/14 与 Linux 当前回退为共享第一块屏幕（Linux Wayland 还需要 `xdg-desktop-portal` + PipeWire）。**诚实说明限制：** 应用未签名，自动更新、TCC 授权、entitlements 的实际状态都在下文写明，不做「已签名」的假象。

## 安装

| 平台 | 包 | 说明 |
| --- | --- | --- |
| macOS 13+（Apple Silicon） | `Oopz-*-arm64.dmg` | M1 / M2 / M3 / M4，现版 Electron 45 |
| macOS 13+（Intel） | `Oopz-*-x64.dmg` | Intel Mac，现版 Electron 45 |
| macOS 11 / 12（Apple Silicon） | `Oopz-*-arm64-macos11.dmg` | Electron 37 legacy 包 |
| macOS 11 / 12（Intel） | `Oopz-*-x64-macos11.dmg` | Electron 37 legacy 包 |
| Linux x64 | `Oopz-*-linux-x86_64.AppImage` | 免安装 AppImage，适用 x64 桌面 Linux |
| Linux arm64 | `Oopz-*-linux-arm64.AppImage` | 免安装 AppImage，适用 arm64 桌面 Linux |
| Linux x64（Debian 系） | `Oopz-*-linux-amd64.deb` | Debian / Ubuntu 的 `.deb` 安装包 |
| Linux arm64（Debian 系） | `Oopz-*-linux-arm64.deb` | Debian / Ubuntu 的 `.deb` 安装包 |

从 [Releases](https://github.com/rootphantomer/oopz-desktop/releases) 下载对应架构和系统版本的 DMG，双击打开后把 Oopz 拖进「应用程序」。现版最低系统版本来自 Electron 45 的 `LSMinimumSystemVersion = 13.0`；legacy 包由 Electron 37.10.3 构建，`LSMinimumSystemVersion = 11.0`。macOS 10.15 及更早系统仍请使用 [v1.2.2](https://github.com/rootphantomer/oopz-desktop/releases/tag/v1.2.2)。

Linux 使用方式：

```sh
# AppImage（免安装）
chmod +x Oopz-*-linux-x86_64.AppImage   # arm64 架构请换成对应文件名
./Oopz-*-linux-x86_64.AppImage

# Ubuntu / Debian 的 .deb
sudo apt install ./Oopz-*-linux-amd64.deb
```

Ubuntu 24.04 的 AppImage 需要 FUSE 2 运行时（`sudo apt install libfuse2t64`）；装不了时也可以 `./Oopz-*-linux-x86_64.AppImage --appimage-extract-and-run`。Linux 包在 Ubuntu 24.04 CI 上构建与验证；Wayland 屏幕共享需要系统的 `xdg-desktop-portal` + PipeWire。

macOS 现版与 legacy 包共用 `cn.oopz.app` 作为 appId，同时安装会互相覆盖，请按系统版本二选一；Linux 安装包沿用同一 appId。

> **macOS 安全提示**
> 本应用**未签名**，也没有 Apple 公证。打包配置里的 `hardenedRuntime` 与 `entitlements` 因缺少 Developer ID 证书被 electron-builder 跳过，实际并未生效；隐私授权（TCC）按 cdhash 记录，换构建后可能重新弹窗。
>
> 1. 推荐：右键 `Oopz.app` → 「打开」→ 弹窗中再次「打开」。
> 2. 或进入「系统设置 → 隐私与安全性」，找到被阻止的 Oopz 提示并点「仍要打开」。

### MyGo 版（Go 重写）

`mygo/` 是用 [MyGo](https://github.com/egoist/mygo) 重写的同一桌面壳，与 Electron 版共用同一套域名 / 权限 / 导航 / 下载 / 离线页规则。它使用独立的 bundle ID `cn.oopz.app.mygo`，可与 Electron 版并存安装；登录态保存在默认 `WKWebsiteDataStore`，macOS 13+ 均跨启动保留。

| 平台 | 包（Release 内 `oopz-mygo-*`） | 说明 |
| --- | --- | --- |
| macOS 13+（universal） | `oopz-mygo-*.dmg` | arm64 + x64 通用包，登录态持久化 |
| Linux x64 / arm64 | `oopz-mygo-*-linux-x86_64.AppImage` / `oopz-mygo-*-linux-arm64.AppImage` | 免安装 AppImage |
| Linux x64 / arm64（Debian 系） | `oopz-mygo-*_amd64.deb` / `oopz-mygo-*_arm64.deb` | 另有 `.rpm` 与 `.tar.gz` |

Linux 运行需 `libwebkitgtk-6.0-4`、`libgtk-4-1`、`libayatana-appindicator3-1`、`libnotify4`、`libfuse2`。本地构建（Go 1.27+，可从 macOS 交叉编译 Linux）：

```sh
cd mygo
go tool mygo build -platform darwin/universal .              # macOS 14+ 打 DMG
./scripts/build-dmg.sh darwin/universal                      # macOS 13 打 DMG
go tool mygo build -platform linux/amd64,linux/arm64 .       # Linux deb / rpm / AppImage / tar.gz
```

差异（权限枚举、下载保存、屏幕共享、自动更新等）与 macOS 13 适配细节见 [`mygo/README.md`](mygo/README.md)。

### 关于自动更新

`electron-updater` 在 macOS 上依赖 Squirrel.Mac，而 Squirrel 要求更新包满足当前应用的签名要求。ad-hoc / 未签名构建的 cdhash 每次都会变，因此「下载完成 → 重启安装」可能停在最后一步，且错误只写入日志。若重启后版本号没变，请直接到 [Releases](https://github.com/rootphantomer/oopz-desktop/releases) 手动下载覆盖安装。

macOS 11 / 12 的 legacy 包**明确禁用自动更新**：它与现版共用同一个 release，但最低系统不同，自动拉取 `latest-mac.yml` 会下到 macOS 13 现版。升级 legacy 包需手动下载新的 `-macos11.dmg`。

Linux 首版同样**不启用自动更新**（electron-updater 的 AppImage 替换与 deb 提权安装都尚未验证）：请到 Releases 手动下载新版覆盖安装。

## 快速开始

1. macOS 下载与机型匹配的 DMG，安装到「应用程序」；Linux 用 AppImage 或 `.deb`（命令见上）。
2. macOS 首次打开按上面的安全提示放行 Gatekeeper；Linux 的 AppImage 记得先 `chmod +x`。
3. 登录 Oopz；麦克风、摄像头、屏幕共享由网页按需申请，macOS 上首次使用会弹系统授权框。
4. 关闭窗口只是隐藏到托盘；需要真正退出时使用应用菜单或托盘菜单的「退出」。
5. 断开网络时会看到本地离线页；点「重试」回到 `https://web.oopz.cn/`。

## 功能

### 语音、视频与屏幕共享

权限判定集中在 `lib/security.js`，是纯函数并由 `scripts/check-permissions.js` 断言。来源必须精确匹配 Oopz 域名；放行项为 `media`、`display-capture`、`speaker-selection`、`notifications`、`clipboard-sanitized-write`、`fullscreen`，其余一律拒绝。`setPermissionRequestHandler` 与 `setPermissionCheckHandler` 同时挂载，避免出现「检查通过、请求被拒」。Electron 层放行不等于拿到硬件，麦克风 / 摄像头 / 录屏仍由 macOS TCC 把关。Linux 上没有 TCC，硬件授权由桌面环境的门户（PipeWire / portal）处理。

### 窗口与托盘

窗口位置写入 `app.getPath('userData')/window-state.json`（macOS 为 `~/Library/Application Support/Oopz/window-state.json`，Linux 通常为 `~/.config/Oopz/window-state.json`；路径在 `app.whenReady()` 后才求值）；尺寸需 ≥ 400×300，坐标必须用 `screen.getAllDisplays()` 校验仍落在某块显示器内。macOS 托盘使用 `assets/trayTemplate.png` + `setTemplateImage(true)`，随深浅模式自动反色；Linux 托盘使用缩小的彩色 `assets/icon.png`（StatusNotifierItem 不支持模板图语义，GNOME 需安装 AppIndicator 扩展才显示托盘）。标题里的 `(3)`、`[12+]`、`（3）`、`【12+】` 在 macOS 会转成 Dock 未读角标。

### 下载、通知与离线

下载走 `will-download`，弹出系统保存对话框，不静默丢弃。更新检查在非 development 模式延迟 10 秒启动（Linux 首版不检查更新），下载完成后发系统通知，点击通知触发安装。离线页由 `loadFile()` 加载真实的 `offline.html`，重试目标是页面内常量，不接收外部参数；`file://` 加载失败时回退到 `loadURL()`，并由 `offlinePageBroken` 标志避免死循环。

## 从源码构建

要求：macOS 13+（打包 DMG）或 Ubuntu 24.04（CI 验证的 Linux 环境）、Node 22（CI 使用 22）、npm。

```sh
git clone https://github.com/rootphantomer/oopz-desktop
cd oopz-desktop
npm ci
npm install-scripts approve electron   # 若 npm 拦截了安装脚本
node node_modules/electron/install.js  # 上面未执行时补下载 Electron 二进制
npm start
```

常用命令：

```sh
npm run check          # main.js / preload.js 语法 + offline.html 内联脚本 + 权限矩阵断言
npm run test:smoke     # Electron 内跑离线页冒烟测试
npm run build          # electron-builder --mac dir，最快自测
npm run build:dmg      # 输出 x64 + arm64 DMG（实际发布用）
npm run build:linux    # 输出 AppImage + deb（x64 + arm64，Linux 发布用）
npm run test:fuses     # 校验打包产物的 Electron Fuses
npm run test:boot      # 启动打包产物 8 秒，确认不崩
npm run clean          # 清理 node_modules 与 dist
```

> Linux 无头环境下 `test:smoke` / `test:boot` 需要 X 显示，用 `xvfb-run -a npm run test:smoke`；CI 的 Linux job 里 `test:boot` 通过 `OOPZ_BOOT_ARGS='--no-sandbox --disable-gpu'` 调参（runner 的 chrome-sandbox 没有 root setuid，只影响 CI 测试）。`OOPZ_ARCH=arm64 npm run test:fuses` 可校验 arm64 产物。

> `npm run build` 只做验证，不作为常规检查的一部分；所有需求完成并明确确认后再执行。

### 发布

```sh
git tag v1.x.y
git push origin v1.x.y
```

tag push 触发 `.github/workflows/release.yml`，分为三个 job：`release` 在 `macos-latest` 上先构建现版 Electron 45 双架构 DMG，再临时切到 Electron 37.10.3 构建 macOS 11 legacy 双架构 DMG（产物带 `-macos11` 后缀，自动更新关闭）并创建 Release；`release-linux` 在 `ubuntu-24.04` 上构建 Electron 版 Linux AppImage + deb（x64/arm64）并追加到同一个 Release；`mygo` 复用 `.github/workflows/mygo-build.yml` 构建 Go 版 macOS DMG 与 Linux 产物（`oopz-mygo-*`）并追加到同一 Release。

`mygo-ci.yml`（push / PR 验证）、`mygo-release.yml`（tag `mygo-v*` 单独发 Go 版）与 `release.yml` 的 `mygo` job 共用 `mygo-build.yml`，避免重复的工具链、依赖与构建步骤。`ci.yml` 在任意分支 push / PR 上分别跑 macOS 与 Ubuntu 24.04 的 `check → test:smoke → build → test:fuses → test:boot`，只验证不发版。所有 `actions/*` 都 pin 到 commit SHA，改动时须同步注释。

## 安全

- 默认拒绝：来源必须是 `https:` + `oopz.cn` / `web.oopz.cn`，精确匹配主机名，`web.oopz.cn.evil.com` 一类会被拒。
- 外部协议白名单：`http:` / `https:` / `mailto:` / `tel:`；不要改成「非白名单就 openExternal」，`file:`、`smb:`、自定义 scheme 都不能交给系统执行。
- Electron Fuses 关闭 `runAsNode`、`NODE_OPTIONS`、`--inspect`，并开启 `onlyLoadAppFromAsar` + `enableEmbeddedAsarIntegrityValidation`；asar 被篡改会启动失败。`enableCookieEncryption` 是单向迁移，刻意未开。
- 渲染进程崩溃按 60 秒滑动窗口计数，超过 3 次停止重试并显示离线页；不要在 `did-finish-load` 里重置计数器。
- 未签名是已知风险：没有 Developer ID + 公证，Squirrel.Mac 的更新安装和 TCC 授权稳定性都受影响。彻底修复需要签名与公证，否则只能把更新降级为「提示 + 打开 Release 页」。

## 项目结构

| 路径 | 内容 |
| --- | --- |
| `main.js` | 主进程：窗口、托盘、权限、更新、离线页、下载、Dock 徽标、窗口状态 |
| `lib/security.js` | URL / 权限判定纯函数 |
| `preload.js` | 预加载脚本，当前为空，保留 contextBridge 扩展位 |
| `offline.html` | 本地离线页，重试目标写死在页面内 |
| `package.json` | npm scripts 与 electron-builder 配置 |
| `build/entitlements.mac.plist` | hardened runtime entitlement；未签名时实际不生效 |
| `scripts/` | 图标生成、语法 / 权限断言、离线页冒烟、fuses 与启动校验 |
| `mygo/` | MyGo 版主进程源码、资源、配置与构建脚本，详见 `mygo/README.md` |
| `.github/workflows/` | push / PR 验证与 tag 发布；`mygo-build.yml` 为 Go 版可复用构建流程 |
| `assets/icon-source.png` | App 图标源文件，取自 oopz.cn 站点 favicon |
| `assets/icon.png`, `assets/icon.icns`, `assets/icon.iconset/` | 由源文件生成的应用图标（`icon.png` 也用作 Linux 图标和 Linux 托盘图标） |
| `assets/trayTemplate*.png` | macOS 菜单栏模板图标，保持 O 环 |
| `assets/readme-hero.jpg` | 本页界面截图 |

窗口状态文件位于 `app.getPath('userData')/window-state.json`（macOS 是 `~/Library/Application Support/Oopz/`，Linux 通常是 `~/.config/Oopz/`），删除后可恢复默认窗口大小与位置。

## 自定义图标

App 图标与 [oopz.cn](https://oopz.cn/) 站点 favicon 同款，源文件 `assets/icon-source.png` 为 `https://staticcdn.oopz.cn/images/logo2.png`（108×108）。macOS 托盘图标保持原有 O 环，不随 App 图标更换——小尺寸下字标不可辨；Linux 托盘使用缩小的彩色 App 图标。

替换 `assets/icon-source.png` 后运行：

```sh
python3 scripts/gen_icons.py
```

脚本只依赖 macOS 自带的 `sips` 与 `iconutil`，重新生成 `icon.png`（512×512）、整套 `icon.iconset/` 和 `icon.icns`。

## 故障排查

- **Gatekeeper 拦截**：见上文「macOS 安全提示」；未签名应用没有「任何来源」以外的绕过方式，右键打开即可。
- **更新后版本没变**：Squirrel.Mac 因签名不匹配拒绝安装，去 Releases 手动覆盖。
- **麦克风 / 共享反复弹窗**：TCC 按 cdhash 记录，重新构建会换 cdhash；在系统设置里删除旧授权后重新允许。
- **断网页面循环跳转**：不要给 `offline.html` 加 `window.online` 自动重连；`navigator.onLine` 是弱指示，会误触发并和 `did-fail-load` 形成死循环。
- **本地 `npm run build` 启动日志出现 `app-update.yml` ENOENT**：`--mac dir` 不生成更新元数据，不影响启动；只有 release 流水线产出 `latest-mac.yml`。
- **窗口跑出屏幕**：删除 `app.getPath('userData')/window-state.json`（macOS `~/Library/Application Support/Oopz/`，Linux 通常 `~/.config/Oopz/`），下次启动会重置到默认位置。
- **Linux AppImage 提示 FUSE 错误**：Ubuntu 24.04 安装 `libfuse2t64`，或加 `--appimage-extract-and-run` 直接解包运行。
- **Linux 托盘图标不显示**：GNOME 需安装 AppIndicator 扩展；再次启动 Oopz 会通过单实例锁唤起已有窗口。Linux 首版请到 Releases 手动下载新版。
- **Linux 屏幕共享**：当前回退为共享 `desktopCapturer` 返回的第一块屏幕（`useSystemPicker` 目前仅支持 macOS 15+）；Wayland 需要系统的 `xdg-desktop-portal` 与 PipeWire 才能捕获。

## 参与贡献

Issues 与 PR 欢迎。大改动先开 issue 讨论方案；提交前运行：

```sh
npm run check
npm run test:smoke
```

涉及 `main.js` 时再跑 `npm run build` 与 `npm run test:fuses` / `npm run test:boot`，但只在改动完成并确认后执行。

## 许可证

MIT，见 [LICENSE](LICENSE)。
