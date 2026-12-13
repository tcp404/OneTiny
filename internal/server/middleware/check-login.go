package middleware

import (
	"net/http"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/tcp404/OneTiny/internal/accesslog"
)

func CheckLogin(c *gin.Context) {
	// 检查 session，
	// 有则放行
	// 无则跳转登录页面
	cfg := currentSnapshot(c)
	if !cfg.IsSecure {
		return
	}

	if session := sessions.Default(c); session.Get("login") == cfg.SessionVal {
		c.Next()
		return
	} else {
		Report(c, accesslog.EventReject, accesslog.ResultReject)
		// Page loads can follow a redirect; scripts and resumable uploads must
		// see the real status instead of a 200 login page.
		async := c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead
		if c.GetHeader("Upload-Token") != "" {
			async = true
		}
		if async {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "登录状态已失效，请刷新页面重新登录"})
		} else {
			c.Redirect(http.StatusTemporaryRedirect, "/login")
		}
		c.Abort()
		return
	}
}
