package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
	"github.com/tcp404/OneTiny/internal/runtime"
)

func newLoginTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(func(c *gin.Context) {
		c.Set(runtime.ContextKey, runtime.Snapshot{IsSecure: true, SessionVal: "session"})
		c.Next()
	})
	router.Use(sessions.Sessions("SESSIONID", cookie.NewStore([]byte("secret"))))
	router.GET("/file/", CheckLogin, func(c *gin.Context) { c.Status(http.StatusOK) })
	router.POST("/scratch/items", CheckLogin, func(c *gin.Context) { c.Status(http.StatusOK) })
	return router
}

func TestCheckLoginRedirectsPageRequests(t *testing.T) {
	router := newLoginTestRouter()
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/file/", nil))

	if rec.Code != http.StatusTemporaryRedirect {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusTemporaryRedirect)
	}
}

func TestCheckLoginAnswersAsyncRequestsWithUnauthorized(t *testing.T) {
	router := newLoginTestRouter()
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/scratch/items", nil))

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if got := rec.Header().Get("Location"); got != "" {
		t.Fatalf("Location = %q, want no redirect for async requests", got)
	}
}
