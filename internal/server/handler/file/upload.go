package file

import (
	"net/http"
	"path"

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
		handler.ErrorHandle(c, "当前未开启上传")
		return
	}

	middleware.Report(c, accesslog.EventUpload, accesslog.ResultFailure)
	f, err := c.FormFile("upload_file")
	if err != nil {
		handler.ErrorHandle(c, "文件上传失败！")
		return
	}

	currPath := c.PostForm("path")
	filename, ok := share.SafeUploadFilename(f.Filename)
	if !ok {
		handler.ErrorHandle(c, "文件保存失败！")
		return
	}
	target, ok := safepath.ResolveCreateWithinRoot(cfg.RootPath, currPath, filename)
	if !ok {
		handler.ErrorHandle(c, "文件保存失败！")
		return
	}
	err = c.SaveUploadedFile(f, target)
	if err != nil {
		handler.ErrorHandle(c, "文件保存失败！")
		return
	}
	middleware.Report(c, accesslog.EventUpload, accesslog.ResultSuccess)
	c.Redirect(http.StatusMovedPermanently, path.Join(routepath.FileGroupPrefix, currPath))
}
