package middleware

import (
	"fmt"

	"github.com/ducconit/gobase/httputil"
	"github.com/getsentry/sentry-go"
	"github.com/gin-gonic/gin"
)

// Recovery middleware recovers from any panics and writes a 500 if there was one.
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		if err, ok := recovered.(string); ok {
			httputil.InternalServerError(c, fmt.Sprintf("error: %s", err))
		}
		if e, ok := recovered.(error); ok {
			sentry.CaptureException(e)
		}
		httputil.InternalServerError(c, "Internal Server Error")
		c.Abort()
	})
}
