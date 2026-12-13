package file

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"

	"github.com/gin-gonic/gin"
	"github.com/tcp404/OneTiny/internal/accesslog"
	"github.com/tcp404/OneTiny/internal/kit/safepath"
	"github.com/tcp404/OneTiny/internal/server/handler"
	"github.com/tcp404/OneTiny/internal/server/middleware"
	"github.com/tcp404/OneTiny/internal/server/routepath"
	"github.com/tcp404/OneTiny/internal/share"
)

func Uploader(c *gin.Context) {
	cfg := currentSnapshot(c)
	if !cfg.IsAllowUpload {
		middleware.Report(c, accesslog.EventUpload, accesslog.ResultReject)
		c.String(http.StatusForbidden, "当前未开启上传")
		return
	}

	middleware.Report(c, accesslog.EventUpload, accesslog.ResultFailure)
	f, err := c.FormFile("upload_file")
	if err != nil {
		c.String(http.StatusBadRequest, "请选择要上传的文件")
		return
	}

	currPath := c.PostForm("path")
	filename, ok := share.SafeUploadFilename(f.Filename)
	if !ok {
		c.String(http.StatusBadRequest, "文件名不合法，请改名后重试")
		return
	}
	target, ok := safepath.ResolveCreateWithinRoot(cfg.RootPath, currPath, filename)
	if !ok {
		c.String(http.StatusBadRequest, "保存位置不合法，请返回上一级后重试")
		return
	}
	src, err := f.Open()
	if err != nil {
		handler.ErrorHandle(c, "文件上传失败！")
		return
	}
	defer src.Close()
	if err = publishUpload(src, target); err != nil {
		handler.ErrorHandle(c, uploadFailureMessage(err))
		return
	}
	middleware.Report(c, accesslog.EventUpload, accesslog.ResultSuccess)
	c.Redirect(http.StatusMovedPermanently, path.Join(routepath.FileGroupPrefix, currPath))
}

func uploadFailureMessage(err error) string {
	if errors.Is(err, fs.ErrPermission) {
		return "文件保存失败：共享目录不可写"
	}
	return "文件保存失败！"
}

// publishUpload writes the upload to a sibling temporary file and replaces the
// target only after every write, sync and close succeeded. A failed upload
// therefore never truncates or partially overwrites the existing file.
func publishUpload(src io.Reader, target string) (err error) {
	dir := filepath.Dir(target)
	temp, err := os.CreateTemp(dir, "."+filepath.Base(target)+".upload-*")
	if err != nil {
		return fmt.Errorf("create upload temp file: %w", err)
	}
	tempPath := temp.Name()
	defer func() {
		if err != nil {
			_ = temp.Close()
			_ = os.Remove(tempPath)
		}
	}()
	if _, err = io.Copy(temp, src); err != nil {
		return fmt.Errorf("write upload temp file: %w", err)
	}
	if err = temp.Sync(); err != nil {
		return fmt.Errorf("sync upload temp file: %w", err)
	}
	if err = temp.Close(); err != nil {
		return fmt.Errorf("close upload temp file: %w", err)
	}
	// CreateTemp opens the file with 0600; published shares keep regular file
	// permissions so other accounts on the same machine can still read them.
	if err = os.Chmod(tempPath, 0o644); err != nil {
		return fmt.Errorf("set upload file mode: %w", err)
	}
	if err = os.Rename(tempPath, target); err != nil {
		return fmt.Errorf("publish upload: %w", err)
	}
	return nil
}
