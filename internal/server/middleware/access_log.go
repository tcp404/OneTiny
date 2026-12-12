package middleware

import (
	"crypto/rand"
	"log"
	"net/http"
	"runtime/debug"

	"github.com/gin-gonic/gin"
	"github.com/tcp404/OneTiny/internal/accesslog"
)

const factKey = "onetiny.audit.fact"

type fact struct{ event, result string }

// Report records the business outcome; transport metadata belongs to AccessLog.
func Report(c *gin.Context, event, result string) { c.Set(factKey, fact{event, result}) }
func AccessLog(logger *accesslog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		if logger == nil {
			c.Next()
			return
		}
		id := rand.Text()
		c.Header("X-Request-ID", id)
		defer func() {
			p := recover()
			if p != nil {
				log.Printf("HTTP panic request_id=%s\n%s", id, debug.Stack())
			}
			status := c.Writer.Status()
			if p != nil && !c.Writer.Written() {
				status = http.StatusInternalServerError
				c.Status(status)
			}
			e := accesslog.Event{ClientIP: c.ClientIP(), Method: c.Request.Method, Path: c.Request.URL.Path, Status: status, RequestID: id, Kind: "http"}
			e.Event, e.Result = classifyRequestStatus(status)
			if p != nil {
				e.Event, e.Result = accesslog.EventError, accesslog.ResultFailure
			}
			logger.Record(e)
			if v, ok := c.Get(factKey); ok {
				f := v.(fact)
				e.Kind, e.Event, e.Result = "action", f.event, f.result
				logger.Record(e)
			}
			if p != nil {
				panic(p)
			}
		}()
		c.Next()
	}
}
func classifyRequestStatus(status int) (string, string) {
	switch {
	case status >= 500:
		return accesslog.EventError, accesslog.ResultFailure
	case status >= 400:
		return accesslog.EventReject, accesslog.ResultReject
	case status == http.StatusNotModified:
		return accesslog.EventAccess, "not_modified"
	case status >= 300:
		return accesslog.EventAccess, "redirect"
	default:
		return accesslog.EventAccess, accesslog.ResultSuccess
	}
}
