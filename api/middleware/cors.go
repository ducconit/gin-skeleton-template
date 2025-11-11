package middleware

import (
	"app/config"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func CORS() gin.HandlerFunc {
	cfg := cors.DefaultConfig()
	c := config.GetStore()
	origins := c.GetStringSlice("api.allow_origins")
	cfg.AllowOrigins = origins
	// Nếu không có origin nào được chỉ định, thì cho phép tất cả để tránh panic
	cfg.AllowAllOrigins = c.GetBool("api.allow_all_origin") || len(origins) == 0
	cfg.AllowCredentials = c.GetBool("api.allow_credentials")
	cfg.AllowMethods = []string{http.MethodGet, http.MethodHead, http.MethodPut, http.MethodPatch, http.MethodPost, http.MethodDelete}

	cfg.AddAllowHeaders("Authorization", "X-Request-ID")

	return cors.New(cfg)
}
