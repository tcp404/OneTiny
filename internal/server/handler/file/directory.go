package file

import (
	"net/http"
	"net/url"
	"path"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/tcp404/OneTiny/internal/server/handler"
	"github.com/tcp404/OneTiny/internal/server/routepath"
	"github.com/tcp404/OneTiny/internal/share"
	"github.com/tcp404/eutil"
)

type listingEntry struct {
	Name, URLRelPath, Size string
	IsDir                  bool
}
type breadcrumb struct {
	Name, URL string
	Current   bool
}

// rel is a native relative path; URLs always use slashes and escape file names.
func sharedURL(rel string, directory bool) string {
	p := path.Join(routepath.FileGroupPrefix, filepath.ToSlash(rel))
	if directory {
		p += "/"
	}
	return (&url.URL{Path: p}).EscapedPath()
}

func buildBreadcrumbs(rel string) []breadcrumb {
	clean := strings.Trim(filepath.ToSlash(rel), "/")
	crumbs := []breadcrumb{{Name: "根目录", URL: sharedURL("", true) + "?action=view"}}
	if clean != "" {
		prefix := ""
		for part := range strings.SplitSeq(clean, "/") {
			prefix = path.Join(prefix, part)
			crumbs = append(crumbs, breadcrumb{Name: part, URL: sharedURL(prefix, true) + "?action=view"})
		}
	}
	crumbs[len(crumbs)-1].Current = true
	return crumbs
}

func renderDirectory(c *gin.Context, abs, rel string, allowUpload bool) {
	entries, err := share.List(abs)
	if err != nil {
		handler.ErrorHandle(c, "目录读取失败！")
		return
	}
	files := make([]listingEntry, 0, len(entries))
	for _, e := range entries {
		files = append(files, listingEntry{Name: e.Name, IsDir: e.IsDir, Size: eutil.SizeFmt(e.Size), URLRelPath: sharedURL(filepath.Join(rel, e.Name), e.IsDir)})
	}
	c.HTML(http.StatusOK, "list.tpl", gin.H{"pathTitle": rel, "breadcrumbs": buildBreadcrumbs(rel), "upload": allowUpload, "files": files})
}
