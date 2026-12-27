package main

import (
	"log"
	"net/url"
	"regexp"
	"strings"

	"github.com/egoist/mygo"
)

const appURL = "https://web.oopz.cn"

var allowedAppHosts = map[string]bool{
	"web.oopz.cn": true,
	"oopz.cn":     true,
}

var allowedExternalProtocols = map[string]bool{
	"http":   true,
	"https":  true,
	"mailto": true,
	"tel":    true,
}

var grantedPermissions = map[mygo.Permission]bool{
	mygo.PermissionCamera:        true,
	mygo.PermissionMicrophone:    true,
	mygo.PermissionNotifications: true,
}

var unreadBadgeRe = regexp.MustCompile(`[(（\[【]\s*(\d+\+?)\s*[)）\]】]`)

// isTrustedOrigin reports whether raw is an HTTPS origin of the Oopz web app.
// Host matching is exact: web.oopz.cn.evil.com is never trusted.
func isTrustedOrigin(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil {
		return false
	}
	if !allowedAppHosts[u.Hostname()] {
		return false
	}
	return u.Port() == "" || u.Port() == "443"
}

// isSafeExternalURL limits shell.openExternal to protocols that cannot execute
// local code or arbitrary system handlers.
func isSafeExternalURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	return allowedExternalProtocols[strings.ToLower(u.Scheme)]
}

func safeOpenExternal(raw string) {
	if !isSafeExternalURL(raw) {
		log.Printf("security: refused external URL %q", raw)
		return
	}
	if err := mygo.Shell.OpenExternal(raw); err != nil {
		log.Printf("security: shell.OpenExternal(%q): %v", raw, err)
	}
}

// isAllowedPermission mirrors lib/security.js: default deny, allow only the
// permissions the web app actually uses, and only on a trusted origin.
func isAllowedPermission(req mygo.PermissionRequest) bool {
	if !isTrustedOrigin(req.Origin) {
		return false
	}
	for _, p := range req.Permissions {
		if !grantedPermissions[p] {
			return false
		}
	}
	return true
}

// notificationUnreadCount extracts "(3)", "[12+]", "（3）" or "【12+】" from a
// window title, matching the Electron app's Dock badge regex.
func notificationUnreadCount(title string) string {
	m := unreadBadgeRe.FindStringSubmatch(title)
	if len(m) < 2 {
		return ""
	}
	return m[1]
}
