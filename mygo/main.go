package main

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/egoist/mygo"
)

const (
	windowTitle      = "Oopz"
	defaultWidth     = 1280
	defaultHeight    = 820
	minWidth         = 800
	minHeight        = 600
	readyShowTimeout = 8 * time.Second
)

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	mygo.App.WhenReady(func() {
		state := &appState{}

		win := mygo.NewWindow(mygo.WindowOptions{
			Title:     windowTitle,
			URL:       appURL,
			Width:     defaultWidth,
			Height:    defaultHeight,
			MinWidth:  minWidth,
			MinHeight: minHeight,
			Hidden:    true,
			// Native persistence with display-bounds validation, replacing
			// Electron's window-state.json load/save logic.
			StateKey: "main",
			Page: mygo.PageOptions{
				// Use the default WKWebsiteDataStore: on macOS 13, MyGo's
				// named sessions (+dataStoreForIdentifier:, macOS 14+) fall
				// back to a non-persistent store and lose login on quit.
				// The default store persists on macOS 13+ and is isolated by
				// this app's bundle identifier (cn.oopz.app.mygo).
				TrustedOrigins: []string{"https://web.oopz.cn", "https://oopz.cn"},
			},
		})
		state.win = win

		show := func() {
			if win.IsDestroyed() {
				return
			}
			win.Show()
			win.Focus()
		}

		// Guard against a page that never becomes ready to show.
		timer := time.AfterFunc(readyShowTimeout, func() {
			if !win.IsDestroyed() && !win.IsVisible() {
				log.Printf("ready-to-show timeout: showing window")
				win.Show()
			}
		})
		win.OnReadyToShow(func() {
			if timer.Stop() {
				win.Show()
			}
		})

		// Close hides to the tray; quitting (Cmd+Q, App.Quit, OS shutdown)
		// closes the window for real.
		win.OnClose(func(e *mygo.CloseEvent) {
			if !e.Quitting {
				e.PreventDefault()
				win.Hide()
			}
		})

		page := win.Page()
		page.SetPermissionHandler(isAllowedPermission)
		page.SetWindowOpenHandler(func(req mygo.WindowOpenRequest) *mygo.WindowOptions {
			// Single window: whitelisted app URLs navigate in place; anything
			// else goes to the system browser and no popup is created.
			if isTrustedOrigin(req.URL) {
				if err := page.LoadURL(req.URL); err != nil {
					log.Printf("in-app navigation failed: %v", err)
				}
			} else {
				safeOpenExternal(req.URL)
			}
			return nil
		})
		page.OnWillNavigate(func(e *mygo.NavigateEvent) {
			if isTrustedOrigin(e.URL) {
				return
			}
			e.PreventDefault()
			safeOpenExternal(e.URL)
		})
		page.OnPageTitleUpdated(func(e *mygo.TitleEvent) {
			mygo.App.Dock.SetBadge(notificationUnreadCount(e.Title))
		})
		page.OnDidFailLoad(state.handleDidFailLoad)
		page.OnRenderProcessGone(state.handleRenderProcessGone)
		setupDownloads(win)

		// No DevTools / Reload in packaged builds; keep the default menu in dev.
		if mygo.App.IsPackaged() {
			setupMenu()
		}

		tray, err := newTray(show)
		if err != nil {
			log.Printf("tray: %v", err)
		} else {
			tray.OnClick(func() {
				if win.IsDestroyed() {
					return
				}
				if win.IsVisible() {
					win.Hide()
				} else {
					show()
				}
			})
		}

		mygo.App.OnSecondInstance(func(args []string, workingDir string) {
			show()
		})
		mygo.App.OnActivate(func(hasVisibleWindows bool) {
			if !hasVisibleWindows {
				show()
			}
		})
		// Keep running when the last window closes (CloseEvent hides it first).
		mygo.App.OnWindowAllClosed(func() {})

		setupUpdater()
	})

	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func setupMenu() {
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{
			Label: "Oopz",
			Submenu: []*mygo.MenuItem{
				{Label: "关于 Oopz", Role: mygo.RoleAbout},
				{Role: mygo.RoleHide},
				{Role: mygo.RoleHideOthers},
				{Role: mygo.RoleUnhide},
				mygo.Separator(),
				{Label: "退出 Oopz", Role: mygo.RoleQuit},
			},
		},
		{
			Label: "编辑",
			Submenu: []*mygo.MenuItem{
				{Role: mygo.RoleUndo},
				{Role: mygo.RoleRedo},
				mygo.Separator(),
				{Role: mygo.RoleCut},
				{Role: mygo.RoleCopy},
				{Role: mygo.RolePaste},
				{Role: mygo.RoleSelectAll},
			},
		},
		{
			Label: "窗口",
			Submenu: []*mygo.MenuItem{
				{Role: mygo.RoleMinimize},
				{Role: mygo.RoleZoom},
				mygo.Separator(),
				{Role: mygo.RoleClose},
			},
		},
	})
	mygo.App.SetMenu(menu)
}

func newTray(show func()) (*mygo.Tray, error) {
	dir, err := mygo.App.Path(mygo.PathResources)
	if err != nil {
		return nil, err
	}
	isMac := runtime.GOOS == "darwin"
	name := "trayTemplate.png"
	if !isMac {
		name = "icon.png"
	}
	data, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return nil, err
	}
	if !isMac {
		data, err = resizePNG(data, 16)
		if err != nil {
			return nil, err
		}
	}
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: "打开 Oopz", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { show() }},
		{Label: "退出 Oopz", Click: func(_ *mygo.MenuItem, _ *mygo.Window) { mygo.App.Quit() }},
	})
	return mygo.NewTray(mygo.TrayOptions{
		ID:             "oopz",
		Icon:           data,
		IconIsTemplate: isMac,
		ToolTip:        windowTitle,
		Menu:           menu,
	})
}

func resizePNG(data []byte, size int) ([]byte, error) {
	src, err := png.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	bounds := src.Bounds()
	if bounds.Empty() {
		return nil, image.ErrFormat
	}
	dst := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := range size {
		sy := bounds.Min.Y + y*bounds.Dy()/size
		for x := range size {
			sx := bounds.Min.X + x*bounds.Dx()/size
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// setupUpdater checks for signed releases 10 seconds after launch (packaged,
// non-Linux builds only) and prompts before installing, matching autoUpdater's
// notify-then-quitAndInstall flow.
func setupUpdater() {
	if runtime.GOOS == "linux" || !mygo.App.IsPackaged() || !mygo.Updater.Enabled() {
		return
	}
	go func() {
		time.Sleep(10 * time.Second)
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		update, err := mygo.Updater.Check(ctx)
		if err != nil {
			log.Printf("updater: check failed: %v", err)
			return
		}
		if update == nil {
			return
		}
		n := mygo.NewNotification(mygo.NotificationOptions{
			Title: "Oopz 更新",
			Body:  "新版本 " + update.Version + " 已就绪，点击重启安装",
		})
		n.OnClick(func() {
			installCtx, installCancel := context.WithTimeout(context.Background(), 5*time.Minute)
			defer installCancel()
			if err := update.Install(installCtx, nil); err != nil {
				log.Printf("updater: install failed: %v", err)
				return
			}
			mygo.App.Relaunch()
		})
		if err := n.Show(); err != nil {
			log.Printf("updater: notification failed: %v", err)
		}
	}()
}
