package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func ErrorHandle(c *gin.Context, msg string) {
	c.String(http.StatusInternalServerError, msg)
}

// ErrorStatus answers with the status the caller should act on, for requests
// the client can fix itself. The message must stay safe for visitors.
func ErrorStatus(c *gin.Context, status int, msg string) {
	c.String(status, msg)
}
