package routes

import (
	"context"
	"html/template"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/tcp404/OneTiny/internal/runtime"
	"github.com/tcp404/OneTiny/internal/scratch"
	"github.com/tcp404/OneTiny/internal/server/handler/file"
	"github.com/tcp404/OneTiny/internal/server/middleware"
	"github.com/tcp404/OneTiny/internal/server/routepath"
	"github.com/tcp404/OneTiny/resource"
)

func Setup(life context.Context, r *gin.Engine, scratchStore *scratch.Store, rt *runtime.Runtime) error {

	t, err := template.ParseFS(resource.FS, "template/*.tpl")
	if err != nil {
		return err
	}
	r.SetHTMLTemplate(t)

	loadIndexRoute(r)
	loadCoreRoute(r)
	file.RegisterUploads(life, r.Group(routepath.UploadSessions, middleware.CheckLogin), rt)
	for _, name := range []string{"sha256.min.js", "resume.js"} {
		data, err := resource.FS.ReadFile("upload/" + name)
		if err != nil {
			return err
		}
		r.GET("/assets/"+name, func(c *gin.Context) { c.Data(http.StatusOK, "application/javascript; charset=utf-8", data) })
	}
	loadScratchRoute(r, scratchStore)
	loadLoginRoute(r)
	load404Route(r)
	loadICORoute(r)
	loadLogoRoute(r)
	return nil
}
