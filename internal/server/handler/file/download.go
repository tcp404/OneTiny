package file

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/tcp404/OneTiny/internal/accesslog"
	"github.com/tcp404/OneTiny/internal/kit/progress"
	"github.com/tcp404/OneTiny/internal/server/middleware"
)

func serveRegularFile(c *gin.Context, abs, rel string, download bool, output io.Writer) {
	middleware.Report(c, accesslog.EventDownload, accesslog.ResultFailure)
	src, err := os.Open(abs)
	if err != nil {
		// The visitor gets a status, never the local path or permission detail.
		switch {
		case errors.Is(err, fs.ErrNotExist):
			c.Status(http.StatusNotFound)
		case errors.Is(err, fs.ErrPermission):
			c.Status(http.StatusForbidden)
		default:
			c.Status(http.StatusInternalServerError)
		}
		return
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil || !info.Mode().IsRegular() {
		c.Status(http.StatusNotFound)
		return
	}
	// Hash the same open file: size and mtime alone do not distinguish replacements.
	hash := sha256.New()
	if n, err := io.Copy(hash, io.NewSectionReader(src, 0, info.Size())); err != nil || n != info.Size() {
		c.Status(http.StatusInternalServerError)
		return
	}
	c.Header("ETag", fmt.Sprintf(`"%x"`, hash.Sum(nil)))
	if download {
		c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filepath.Base(rel)}))
	}
	w := newDownloadWriter(c, rel, output)
	http.ServeContent(w, c.Request, info.Name(), info.ModTime(), src)
	status := c.Writer.Status()
	result := accesslog.ResultSuccess
	if status >= 400 || w.failed || (w.expected > 0 && w.sent != w.expected) {
		result = accesslog.ResultFailure
	}
	middleware.Report(c, accesslog.EventDownload, result)
}

// Count only bytes actually written, not seeks and MIME sniffing by ServeContent.
type downloadWriter struct {
	http.ResponseWriter
	name           string
	output, bar    io.Writer
	expected, sent int64
	failed         bool
}

func newDownloadWriter(c *gin.Context, name string, output io.Writer) *downloadWriter {
	if output == nil {
		output = os.Stderr
	}
	return &downloadWriter{ResponseWriter: c.Writer, name: name, output: output}
}
func (w *downloadWriter) Write(p []byte) (int, error) {
	if w.bar == nil {
		w.expected, _ = strconv.ParseInt(w.Header().Get("Content-Length"), 10, 64)
		if w.expected > 0 {
			w.bar = progress.GetBar(w.name, w.expected, w.output)
		} else {
			w.bar = io.Discard
		}
	}
	n, err := w.ResponseWriter.Write(p)
	w.sent += int64(n)
	_, _ = w.bar.Write(p[:n])
	w.failed = w.failed || err != nil
	return n, err
}

func writeDownloadError(c *gin.Context) {
	if c == nil || (c.Writer != nil && c.Writer.Written()) {
		return
	}
	c.Status(http.StatusInternalServerError)
}
