package middleware

import (
	"regexp"
	"strconv"
	"time"

	"app/metrics"

	"github.com/gin-gonic/gin"
)

func Metrics(ignorePaths []string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		path := ctx.FullPath()
		for _, pattern := range ignorePaths {
			// pattern có thể là regex
			if regexp.MustCompile(pattern).MatchString(path) {
				ctx.Next()
				return
			}
		}

		method := ctx.Request.Method
		if method == "OPTIONS" {
			ctx.Next()
			return
		}

		start := time.Now()

		metrics.HTTPRequestsInFlight.WithLabelValues(method, path).Inc()
		defer metrics.HTTPRequestsInFlight.WithLabelValues(method, path).Dec()

		ctx.Next()

		duration := time.Since(start).Seconds()
		status := strconv.Itoa(ctx.Writer.Status())

		if path == "" {
			path = ctx.Request.URL.Path
		}

		metrics.HTTPRequestCounter.WithLabelValues(method, path, status).Inc()
		metrics.HTTPRequestDurationSeconds.WithLabelValues(method, path).Observe(duration)
	}
}
