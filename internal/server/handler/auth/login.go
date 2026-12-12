package auth

import (
	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/tcp404/OneTiny/internal/accesslog"
	"github.com/tcp404/OneTiny/internal/runtime"
	"github.com/tcp404/OneTiny/internal/security"
	"github.com/tcp404/OneTiny/internal/server/middleware"
	"net/http"
)

func LoginGet(c *gin.Context) { c.HTML(http.StatusOK, "login.tpl", nil) }
func LoginPost(c *gin.Context) {
	v, _ := c.Get(runtime.ContextKey)
	cfg, _ := v.(runtime.Snapshot)
	if c.PostForm("username") != cfg.Username || security.VerifyPassword(cfg.PasswordHash, c.PostForm("password")) != nil {
		middleware.Report(c, accesslog.EventLogin, accesslog.ResultFailure)
		c.JSON(http.StatusOK, gin.H{"code": 0, "message": "登录失败"})
		return
	}
	session := sessions.Default(c)
	session.Set("login", cfg.SessionVal)
	if err := session.Save(); err != nil {
		middleware.Report(c, accesslog.EventLogin, accesslog.ResultFailure)
		c.JSON(http.StatusInternalServerError, gin.H{"code": 0, "message": "无法保存登录会话"})
		return
	}
	middleware.Report(c, accesslog.EventLogin, accesslog.ResultSuccess)
	c.JSON(http.StatusOK, gin.H{"code": 1, "message": "登录成功"})
}
