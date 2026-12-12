package file

import (
	"crypto/sha256"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/tcp404/OneTiny/internal/accesslog"
	"github.com/tcp404/OneTiny/internal/kit/progress"
	"github.com/tcp404/OneTiny/internal/server/handler"
)

func serveRegularFile(c *gin.Context, abs, rel string, download bool, output io.Writer) {
	src, err := os.Open(abs)
	if err != nil {
		handler.ErrorHandle(c, err.Error())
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
		logDownloadFailure(c)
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
	logRequestEvent(c, accesslog.EventDownload, result, status)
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

func logRequestEvent(c *gin.Context, event, result string, status int) {
	logger := accessLogger(c)
	if logger == nil {
		return
	}
	_ = logger.Write(accesslog.Event{ClientIP: clientIP(c), Method: method(c), Event: event, Path: requestPath(c), Status: status, Result: result})
}
func accessLogger(c *gin.Context) *accesslog.Logger {
	if c == nil {
		return nil
	}
	value, _ := c.Get(accesslog.ContextKey)
	logger, _ := value.(*accesslog.Logger)
	return logger
}
func logDownloadFailure(c *gin.Context) {
	logRequestEvent(c, accesslog.EventDownload, accesslog.ResultFailure, http.StatusInternalServerError)
}
func writeDownloadError(c *gin.Context) {
	if c == nil || (c.Writer != nil && c.Writer.Written()) {
		return
	}
	c.Status(http.StatusInternalServerError)
}
func clientIP(c *gin.Context) string {
	if c == nil {
		return ""
	}
	return c.ClientIP()
}
func method(c *gin.Context) string {
	if c == nil || c.Request == nil {
		return ""
	}
	return c.Request.Method
}
func requestPath(c *gin.Context) string {
	if c == nil || c.Request == nil || c.Request.URL == nil {
		return ""
	}
	return c.Request.URL.Path
}
