package main

import (
	"log"
	"path/filepath"
	"sync"
	"time"

	"github.com/egoist/mygo"
)

const (
	crashWindowMS      = 60 * 1000
	maxRendererRetries = 3
)

// appState holds the single window and the guards around failure recovery.
// The crash counter uses a 60s sliding window, matching main.js: resetting it
// on did-finish-load would defeat the retry cap because reloads also fire that.
type appState struct {
	win *mygo.Window

	mu                sync.Mutex
	offlinePageBroken bool
	crashTimestamps   []time.Time
}

func (s *appState) showOfflinePage() {
	if s.offlinePageBroken {
		return
	}
	dir, err := mygo.App.Path(mygo.PathResources)
	if err != nil {
		log.Printf("offline: resources path: %v", err)
	} else if err := s.win.Page().LoadFile(filepath.Join(dir, "offline.html")); err == nil {
		return
	} else {
		log.Printf("offline: loadFile failed: %v", err)
	}
	// loadFile can fail without triggering OnDidFailLoad; fall back to the app
	// URL so the window never stays blank, and stop trying the offline page to
	// avoid a load -> fail -> offline loop.
	s.offlinePageBroken = true
	if err := s.win.Page().LoadURL(appURL); err != nil {
		log.Printf("offline: fallback loadURL failed: %v", err)
	}
}

// handleDidFailLoad ignores aborted loads (-3 Chromium/WebView2, -999 Cocoa)
// and shows the self-contained offline page for real failures.
func (s *appState) handleDidFailLoad(err *mygo.LoadError) {
	if err.Code == -3 || err.Code == -999 {
		return
	}
	log.Printf("page load failed (%d): %s: %s", err.Code, err.URL, err.Description)
	s.showOfflinePage()
}

func (s *appState) handleRenderProcessGone(reason string) {
	log.Printf("render process gone: %s", reason)
	now := time.Now()
	s.mu.Lock()
	cutoff := now.Add(-time.Duration(crashWindowMS) * time.Millisecond)
	kept := s.crashTimestamps[:0]
	for _, ts := range s.crashTimestamps {
		if !ts.Before(cutoff) {
			kept = append(kept, ts)
		}
	}
	s.crashTimestamps = append(kept, now)
	count := len(s.crashTimestamps)
	s.mu.Unlock()

	if count > maxRendererRetries {
		s.showOfflinePage()
		return
	}
	s.win.Page().Reload()
}
