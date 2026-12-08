package server

import (
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/AndrewMeleka/codeweight/internal/report"
)

func handler() http.Handler {
	ui := fstest.MapFS{
		"index.html":    {Data: []byte("<html>shell</html>")},
		"assets/app.js": {Data: []byte("console.log(1)")},
	}
	return Handler(&report.Report{Project: "demo", SuggestedIgnore: "yarn.lock\n", Root: "/nonexistent"}, ui)
}

func get(t *testing.T, h http.Handler, path, host string) *http.Response {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	req.Host = host
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec.Result()
}

func body(r *http.Response) string {
	b, _ := io.ReadAll(r.Body)
	return string(b)
}

func TestRoutes(t *testing.T) {
	h := handler()
	tests := []struct {
		path, host string
		code       int
		contains   string
	}{
		{"/api/report", "localhost:7777", 200, `"project":"demo"`},
		{"/api/ignore", "127.0.0.1:7777", 200, "yarn.lock"},
		{"/api/history", "localhost", 200, "[]"},
		{"/", "localhost:7777", 200, "shell"},
		{"/files/deep/link", "localhost:7777", 200, "shell"},
		{"/assets/app.js", "[::1]:7777", 200, "console.log"},
		{"/api/report", "evil.example.com", 403, "forbidden"},
		{"/api/report", "192.168.1.5:7777", 403, "forbidden"},
	}
	for _, tt := range tests {
		res := get(t, h, tt.path, tt.host)
		b := body(res)
		if res.StatusCode != tt.code || !strings.Contains(b, tt.contains) {
			t.Errorf("%s (host %s): %d %q", tt.path, tt.host, res.StatusCode, b)
		}
		if res.Header.Get("Content-Security-Policy") == "" && tt.code == 200 {
			t.Errorf("%s: missing CSP", tt.path)
		}
	}
	res := get(t, h, "/api/report", "localhost")
	var r report.Report
	if err := json.NewDecoder(res.Body).Decode(&r); err != nil || r.Project != "demo" {
		t.Errorf("report json: %v %+v", err, r)
	}
}

func TestListenFallsBack(t *testing.T) {
	a, err := Listen("", 0)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	busy := a.Addr().(*net.TCPAddr).Port
	b, err := Listen("", busy)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	if b.Addr().(*net.TCPAddr).Port == busy {
		t.Error("expected a different port")
	}
}

func TestAllowHost(t *testing.T) {
	ui := fstest.MapFS{"index.html": {Data: []byte("<html>shell</html>")}}
	h := Handler(&report.Report{Project: "demo", Root: "/nonexistent"}, ui, "dash.example.com")
	for host, code := range map[string]int{
		"dash.example.com":     200,
		"DASH.example.com:443": 200,
		"localhost:7777":       200,
		"evil.example.com":     403,
	} {
		if res := get(t, h, "/api/report", host); res.StatusCode != code {
			t.Errorf("host %s: got %d, want %d", host, res.StatusCode, code)
		}
	}
}

func TestListenHost(t *testing.T) {
	ln, err := Listen("0.0.0.0", 0)
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	if ip := ln.Addr().(*net.TCPAddr).IP; !ip.IsUnspecified() {
		t.Errorf("bound to %s, want all interfaces", ip)
	}
}
