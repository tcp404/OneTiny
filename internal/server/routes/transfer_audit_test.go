package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/tcp404/OneTiny/internal/accesslog"
	"github.com/tcp404/OneTiny/internal/runtime"
	"github.com/tcp404/OneTiny/internal/server/middleware"
	"io"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

type interruptedDownload struct{ *httptest.ResponseRecorder }

func (w interruptedDownload) Write(p []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestInterruptedDownloadDoesNotInventHTTP500(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "sample.txt"), []byte("data"), 0600); err != nil {
		t.Fatal(err)
	}
	logger := accesslog.New(filepath.Join(t.TempDir(), "log"))
	r := gin.New()
	middleware.Setup(r, runtime.New(runtime.Snapshot{RootPath: root, MaxLevel: 1, Output: io.Discard}), logger)
	loadCoreRoute(r)
	w := interruptedDownload{httptest.NewRecorder()}
	r.ServeHTTP(w, httptest.NewRequest("GET", "/file/sample.txt?action=dl", nil))
	rows, err := logger.Read(accesslog.Filter{Event: accesslog.EventDownload})
	if err != nil || len(rows) != 1 || rows[0].Status != w.Code || rows[0].Result != "failure" || rows[0].Kind != "action" {
		t.Fatal(w.Code, rows, err)
	}
}
