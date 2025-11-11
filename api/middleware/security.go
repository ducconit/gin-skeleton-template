package middleware

import (
	"github.com/gin-contrib/secure"
	"github.com/gin-gonic/gin"
)

func Security() gin.HandlerFunc {
	config := secure.DefaultConfig()
	config.IsDevelopment = gin.Mode() != gin.ReleaseMode

	return secure.New(config)
}
