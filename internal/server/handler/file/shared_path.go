package file

import (
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/tcp404/OneTiny/internal/kit/safepath"
	"github.com/tcp404/OneTiny/internal/server/routepath"
)

// ServeSharedPath dispatches GET and HEAD after the file group's access checks.
func ServeSharedPath(c *gin.Context) {
	cfg := currentSnapshot(c)
	rel := c.GetString("filename")
	abs, ok := safepath.ResolveWithinRoot(cfg.RootPath, rel)
	if ok {
		if _, err := os.Lstat(abs); err == nil {
			abs, ok = safepath.ResolveExistingWithinRoot(cfg.RootPath, rel)
		} else if !os.IsNotExist(err) {
			ok = false
		}
	}
	if !ok {
		c.String(http.StatusNotFound, "访问超出允许范围，请返回！")
		c.Abort()
		return
	}
	download := c.Query("action") == "dl"
	switch {
	case rel == routepath.Root || (c.GetBool("isDirectory") && !download):
		renderDirectory(c, abs, rel, cfg.IsAllowUpload)
	case c.GetBool("isDirectory"):
		serveDirectoryArchive(c, abs, rel, cfg.Output)
	default:
		serveRegularFile(c, abs, rel, download, cfg.Output)
	}
}
