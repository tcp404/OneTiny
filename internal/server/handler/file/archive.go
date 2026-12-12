package file

import (
	"io"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/tcp404/OneTiny/internal/accesslog"
	"github.com/tcp404/OneTiny/internal/server/handler"
	"github.com/tcp404/OneTiny/internal/server/middleware"
	"github.com/tcp404/eutil"
)

// The caller owns the completed ZIP and must close and remove it after sending.
func createDirectoryArchive(dir string) (*os.File, error) {
	f, err := os.CreateTemp("", "onetiny-*.zip")
	if err != nil {
		return nil, err
	}
	if err = eutil.Zip(f, dir); err != nil {
		closeArchive(f)
		return nil, err
	}
	return f, nil
}
func closeArchive(f *os.File) { _ = f.Close(); _ = os.Remove(f.Name()) }

func serveDirectoryArchive(c *gin.Context, abs, rel string, output io.Writer) {
	middleware.Report(c, accesslog.EventDownload, accesslog.ResultFailure)
	f, err := createDirectoryArchive(abs)
	if err != nil {
		handler.ErrorHandle(c, "压缩目录失败, "+err.Error())
		return
	}
	defer closeArchive(f)
	info, err := f.Stat()
	if err != nil {
		handler.ErrorHandle(c, "无法读取归档大小")
		return
	}
	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": filepath.Base(rel) + ".zip"}))
	c.Header("Content-Length", strconv.FormatInt(info.Size(), 10))
	if c.Request.Method != http.MethodHead {
		w := newDownloadWriter(c, rel, output)
		if _, err := io.CopyN(w, io.NewSectionReader(f, 0, info.Size()), info.Size()); err != nil {
			writeDownloadError(c)
			return
		}
	}
	middleware.Report(c, accesslog.EventDownload, accesslog.ResultSuccess)
}
