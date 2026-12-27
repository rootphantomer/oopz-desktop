# Oopz MyGo

MyGo 重写版，与根目录的 Electron 版本并存。Electron 源码未改动；MyGo 的 CI/发版统一复用 `.github/workflows/mygo-build.yml`：

- `mygo-ci.yml`：push/PR 验证（只构建 `.app`，不打包 DMG）
- `mygo-release.yml`：tag `mygo-v*` 单独发 Go 版
- `release.yml`：Electron 版 tag `v*` 发版时追加构建并上传同一 tag 的 Go 版产物（`oopz-mygo-*`）

## 本地运行

```bash
cd mygo
export PATH="$HOME/.local/go/bin:$PATH"
go tool mygo dev .      # 开发模式（保留默认菜单与 DevTools）
go test ./...           # URL 白名单 / 权限矩阵 / 文件名与徽标测试
go tool mygo vet .      # MyGo 静态检查
go tool mygo build -platform darwin/universal -skip-dmg .   # 仅构建 .app
go tool mygo build -platform darwin/universal .             # macOS 14+ 构建 DMG
./scripts/build-dmg.sh darwin/universal                     # macOS 13 构建 DMG（等价产物）
go tool mygo build -platform linux/amd64,linux/arm64 .      # 构建 deb/rpm/AppImage/tar.gz（可从 macOS 交叉编译）
```

Linux 构建在 `build/linux-amd64/`、`build/linux-arm64/` 各产出可执行文件、`oopz-mygo.desktop`、图标、`install.sh` 以及 `.deb` / `.rpm` / `.AppImage` / `.tar.gz`。Linux 运行需 `libwebkitgtk-6.0-4`、`libgtk-4-1`、`libayatana-appindicator3-1`、`libnotify4`、`libfuse2`（Ubuntu 24.04 CI 已安装）。

macOS 自动更新需要先 `go tool mygo keygen` 生成签名密钥，在 `mygo.json` 配置 `updates.publicKey` 与 `updates.github`，构建时提供 `MYGO_UPDATER_PRIVATE_KEY`；未签名（ad-hoc）构建与 Electron 版一样不能可靠自更新。

## 功能对照与平台差异

| 功能 | Electron 版 | MyGo 版 |
| --- | --- | --- |
| 持久化会话 | `persist:oopz` | 默认 `WKWebsiteDataStore`（按 bundle ID `cn.oopz.app.mygo` 隔离），macOS 13+ 均落盘保留登录态；不能用 `NewSession`，它在 macOS 13 上会退化为内存 store |
| 窗口位置恢复 | 自写 window-state.json + 显示器边界校验 | `WindowOptions.StateKey: "main"`（原生实现，含显示器边界校验） |
| 登录态保持 | 同 partition | 同 WebView 数据目录，重启保留（含 macOS 13） |
| 单实例 | `requestSingleInstanceLock` | `App.RequestSingleInstanceLock` + `OnSecondInstance` |
| 关闭隐藏到托盘 | `app.isQuitting` 标记 | `CloseEvent.Quitting` |
| 未读徽标 | `app.dock.setBadge` | macOS `Dock.SetBadge`，Linux `App.SetBadgeCount` |
| 权限策略 | 默认拒绝，白名单域名 + 权限集合 | `SetPermissionHandler` 仅覆盖 MyGo 的 camera/microphone/notifications 枚举；display-capture、speaker-selection、fullscreen、clipboard-write 由 WebKit/WebView2 原生处理（macOS TCC 仍要求 Info.plist 用途说明，已配置） |
| 屏幕共享 | macOS 13/14 回退共享第一块屏幕 | 由系统选择器原生处理，无自定义回退 |
| 导航 / 外链 | 白名单内导航、白名单协议 `openExternal` | `OnWillNavigate` + `SetWindowOpenHandler` + `SafeOpenExternal`，规则一致 |
| 离线页 | `offline.html` + `loadFile` + 8s 兜底显示 | 同 HTML，经 `App.Path(PathResources)` 加载；`OnDidFailLoad` 忽略 -3 / -999 取消码 |
| 崩溃恢复 | 60s 滑动窗口内最多 3 次 reload | 同逻辑 |
| 下载 | 暂停下载 → 保存对话框 → 取消/恢复 | 直接保存到 Downloads 目录（文件名净化 + 重名避让），下载完成后在文件管理器中定位。MyGo 的 `Dialog.Save` 必须在主线程阻塞等待，无法在 `OnWillDownload` 中同步调用；macOS/Linux 引擎下载也不支持暂停 |
| 自动更新 | electron-updater 延迟 10s 检查，下载后通知 | `Updater.Check` 延迟 10s 检查，通知点击后 `Install` + `Relaunch`（需签名发布） |
| 菜单 | 生产环境隐藏 DevTools / Reload | `App.IsPackaged()` 时安装等价中文菜单 |
| 托盘图标 | macOS 模板图 / Linux 16×16 彩色图 | 相同策略（Linux 端用标准库缩放到 16×16） |

## 资源与配置

- `resources/icon.png`：从 `assets/icon.png` 复制，供应用图标与 Linux 托盘使用。
- `resources/trayTemplate.png`、`trayTemplate@2x.png`：macOS 菜单栏模板图标。
- `resources/offline.html`：与根目录 `offline.html` 相同，重试目标固定为 `https://web.oopz.cn`，无 `online` 自动重连。
- `mygo.json`：`identifier` 为 `cn.oopz.app.mygo`（与 Electron 版 `cn.oopz.app` 区分，避免两者冲突），最低 macOS 13.0。
- MyGo v1.0.0-beta.17 内置 DMG 步骤调用 `ditto --noclone`（macOS 14+ 才有），在 macOS 13 上会失败；`scripts/build-dmg.sh` 用 `tar` 避免 APFS clone 后调用 `hdiutil`，在 macOS 13 上产出同名 DMG（已验证 `hdiutil verify` 与 `codesign --verify --deep --strict`）。CI 的 `macos-latest` 直接用 `mygo build`。
