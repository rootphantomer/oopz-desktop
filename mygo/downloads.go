package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
)

// safeSuggestedName strips path components and characters unsafe on macOS,
// Windows and Linux before using a server-suggested download filename.
func safeSuggestedName(name string) string {
	name = strings.TrimSpace(filepath.Base(strings.ReplaceAll(name, `\`, "/")))
	var b strings.Builder
	for _, r := range name {
		if r < 0x20 || r == 0x7f || strings.ContainsRune(`/\:*?"<>|`, r) {
			b.WriteRune('_')
			continue
		}
		b.WriteRune(r)
	}
	out := strings.Trim(b.String(), ". ")
	if out == "" || out == "." || out == ".." {
		return "download"
	}
	return out
}

func uniqueDownloadPath(dir, name string) string {
	candidate := filepath.Join(dir, name)
	if _, err := os.Stat(candidate); os.IsNotExist(err) {
		return candidate
	}
	ext := filepath.Ext(name)
	base := strings.TrimSuffix(name, ext)
	for i := 2; i < 10000; i++ {
		candidate = filepath.Join(dir, fmt.Sprintf("%s (%d)%s", base, i, ext))
		if _, err := os.Stat(candidate); os.IsNotExist(err) {
			return candidate
		}
	}
	return candidate
}

// setupDownloads saves downloads to the user's Downloads directory under a
// sanitized, non-colliding name and reveals the finished file in the file
// manager. Unlike Electron's SaveDialog flow, MyGo's Dialog.Save blocks on the
// main thread and cannot be opened from OnWillDownload without deadlocking;
// WKWebView/WebKitGTK downloads also cannot be paused before choosing a path.
func setupDownloads(win *mygo.Window) {
	win.Page().OnWillDownload(func(e *mygo.DownloadEvent) {
		dir, err := mygo.App.Path(mygo.PathDownloads)
		if err != nil {
			log.Printf("download: downloads path: %v", err)
			e.PreventDefault()
			return
		}
		e.Path = uniqueDownloadPath(dir, safeSuggestedName(e.SuggestedName))
	})
	win.Page().OnDownloadDone(func(d *mygo.Download) {
		if d.Err != nil {
			log.Printf("download failed (%s): %v", d.URL, d.Err)
			return
		}
		log.Printf("download saved: %s", d.Path)
		mygo.Shell.ShowItemInFolder(d.Path)
	})
}
