package routes

import (
	"bytes"
	"github.com/gin-gonic/gin"
	"github.com/tcp404/OneTiny/internal/accesslog"
	"github.com/tcp404/OneTiny/internal/runtime"
	"github.com/tcp404/OneTiny/internal/server/middleware"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestAuditFailedLoginAndRedirect(t *testing.T) {
	var terminal bytes.Buffer
	l := accesslog.New(filepath.Join(t.TempDir(), "access.log"))
	r := gin.New()
	middleware.Setup(r, runtime.New(runtime.Snapshot{RootPath: t.TempDir(), IsSecure: true, Username: "admin", SessionVal: "test", Output: &terminal}), l)
	loadLoginRoute(r)
	loadCoreRoute(r)
	for _, tc := range []struct {
		method, path, event, result string
		status                      int
	}{{"POST", "/login", "login", "failure", 200}, {"GET", "/file/x", "reject", "reject", 307}} {
		req := httptest.NewRequest(tc.method, tc.path+"?note=private-query", strings.NewReader("username=other&password=private-form"))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		req.Header.Set("Cookie", "custom=private-cookie")
		req.Header.Set("X-Forwarded-For", "192.0.2.99")
		req.RemoteAddr = "127.0.0.1:54321"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		id := w.Header().Get("X-Request-ID")
		var kinds []string
		rows, err := l.Read(accesslog.Filter{})
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range rows {
			if e.RequestID != id {
				continue
			}
			kinds = append(kinds, e.Kind)
			if e.Status != tc.status || e.Path != tc.path || e.ClientIP != "127.0.0.1" {
				t.Fatal(e)
			}
			if e.Kind == "action" && (e.Event != tc.event || e.Result != tc.result) {
				t.Fatal(e)
			}
		}
		if id == "" || w.Code != tc.status || strings.Join(kinds, ",") != "http,action" {
			t.Fatal(id, w.Code, rows)
		}
	}
	if strings.Contains(terminal.String(), "private-") || strings.Contains(terminal.String(), "192.0.2.99") {
		t.Fatal(terminal.String())
	}
}
