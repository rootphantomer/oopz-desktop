package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/egoist/mygo"
)

func TestIsTrustedOrigin(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://web.oopz.cn", true},
		{"https://web.oopz.cn/room/123?a=1#b", true},
		{"https://oopz.cn/", true},
		{"https://web.oopz.cn:443/room/1", true},
		{"http://web.oopz.cn", false},
		{"https://web.oopz.cn:8443", false},
		{"https://web.oopz.cn.evil.com", false},
		{"https://evil.com/?web.oopz.cn", false},
		{"https://evil@web.oopz.cn", false},
		{"file:///Users/me/offline.html", false},
		{"javascript:alert(1)", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := isTrustedOrigin(tc.url); got != tc.want {
			t.Errorf("isTrustedOrigin(%q) = %v, want %v", tc.url, got, tc.want)
		}
	}
}

func TestIsSafeExternalURL(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://example.com/a", true},
		{"http://example.com", true},
		{"mailto:test@example.com", true},
		{"tel:+8610000", true},
		{"file:///etc/passwd", false},
		{"smb://host/share", false},
		{"javascript:alert(1)", false},
		{"oopz://room/1", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := isSafeExternalURL(tc.url); got != tc.want {
			t.Errorf("isSafeExternalURL(%q) = %v, want %v", tc.url, got, tc.want)
		}
	}
}

func TestIsAllowedPermission(t *testing.T) {
	granted := []mygo.Permission{
		mygo.PermissionCamera,
		mygo.PermissionMicrophone,
		mygo.PermissionNotifications,
	}
	trusted := []string{"https://web.oopz.cn", "https://oopz.cn", "https://web.oopz.cn/room/1"}
	for _, origin := range trusted {
		for _, p := range granted {
			if !isAllowedPermission(mygo.PermissionRequest{Origin: origin, Permissions: []mygo.Permission{p}}) {
				t.Errorf("%s @ %s should be allowed", p, origin)
			}
		}
		if isAllowedPermission(mygo.PermissionRequest{
			Origin: origin, Permissions: []mygo.Permission{mygo.PermissionGeolocation},
		}) {
			t.Errorf("geolocation @ %s should be denied", origin)
		}
	}

	untrusted := []string{
		"http://web.oopz.cn", "https://web.oopz.cn.evil.com", "https://example.com",
		"file:///Users/me/offline.html", "",
	}
	for _, origin := range untrusted {
		for _, p := range granted {
			if isAllowedPermission(mygo.PermissionRequest{Origin: origin, Permissions: []mygo.Permission{p}}) {
				t.Errorf("%s @ %s should be denied", p, origin)
			}
		}
	}
}

func TestNotificationUnreadCount(t *testing.T) {
	cases := []struct{ title, want string }{
		{"Oopz", ""},
		{"(3) Oopz", "3"},
		{"[12+] Oopz", "12+"},
		{"（5）Oopz", "5"},
		{"【99+】Oopz", "99+"},
		{"Oopz (0) 3", "0"},
	}
	for _, tc := range cases {
		if got := notificationUnreadCount(tc.title); got != tc.want {
			t.Errorf("notificationUnreadCount(%q) = %q, want %q", tc.title, got, tc.want)
		}
	}
}

func TestSafeSuggestedName(t *testing.T) {
	cases := []struct{ in, want string }{
		{"report.pdf", "report.pdf"},
		{"../../etc/passwd", "passwd"},
		{`..\..\Windows\system32\evil.exe`, "evil.exe"},
		{"a/b/c:d.txt", "c_d.txt"},
		{"..", "download"},
		{"", "download"},
	}
	for _, tc := range cases {
		if got := safeSuggestedName(tc.in); got != tc.want {
			t.Errorf("safeSuggestedName(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestUniqueDownloadPath(t *testing.T) {
	dir := t.TempDir()
	first := uniqueDownloadPath(dir, "a.txt")
	if first != filepath.Join(dir, "a.txt") {
		t.Fatalf("first = %q", first)
	}
	if err := os.WriteFile(first, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	second := uniqueDownloadPath(dir, "a.txt")
	if !strings.HasPrefix(second, filepath.Join(dir, "a (")) || !strings.HasSuffix(second, ").txt") {
		t.Fatalf("second = %q", second)
	}
}
