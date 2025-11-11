package system

import (
	"github.com/ducconit/gobase/httputil"
	"github.com/gin-gonic/gin"
)

func Ping(c *gin.Context) {
	httputil.Success[any](c, nil, "Pong")
}
