package file

import (
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestServeRegularFileHidesMissingFileDetail(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "missing.txt")

	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/file/missing.txt", nil)

	serveRegularFile(c, target, "missing.txt", false, io.Discard)

	if got := c.Writer.Status(); got != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", got, http.StatusNotFound)
	}
	body := rec.Body.String()
	if strings.Contains(body, dir) || strings.Contains(body, "no such file") {
		t.Fatalf("response leaks filesystem detail: %q", body)
	}
}
