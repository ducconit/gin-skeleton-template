package common

import (
	"app/api/middleware"

	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
)

func SetupMiddleware(router *gin.Engine) {
	router.Use(gin.Recovery())
	router.Use(requestid.New())
	router.Use(middleware.Security())
	router.Use(middleware.CORS())
}
