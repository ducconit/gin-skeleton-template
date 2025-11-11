package api

import (
	"app/api/handler/v1/auth"
	"app/api/handler/v1/system"
)

func (s *APIServer) setupRoutes() {
	apiV1 := s.Router.Group("/api/v1")

	// system
	apiV1.GET("/ping", system.Ping)
	apiV1.GET("/config", system.Config)

	authHandler := auth.NewHandler(s.userService)

	// auth api
	apiV1.POST("/auth/register", authHandler.Register)
}
