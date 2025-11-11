package api

import (
	"app/api/middleware"
	"app/services"
	"app/validator"
	"context"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/ducconit/gobase/utils"
	"golang.org/x/text/language"

	"github.com/gin-contrib/requestid"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	validatorV10 "github.com/go-playground/validator/v10"
)

type APIServer struct {
	*http.Server

	Router *gin.Engine

	CallbackOnShutdown []func(context.Context)

	userService *services.UserService
}

func NewServer(opts ...Option) (*APIServer, error) {
	srv := &APIServer{
		Router: gin.New(),
	}
	srv.Server = &http.Server{
		Addr:    ":3000",
		Handler: srv.Router,
	}

	srv.Router.Use(gin.Recovery())
	srv.Router.Use(requestid.New())
	srv.Router.Use(middleware.Security())
	srv.Router.Use(middleware.CORS())
	srv.Router.Use(middleware.Metrics([]string{"/metrics", "/api/v1/ping"}))

	service := services.New()

	if err := validator.Setup(validator.Option{
		Language:  language.Vietnamese,
		Validator: binding.Validator.Engine().(*validatorV10.Validate),
	}); err != nil {
		return nil, err
	}

	// Services
	srv.userService = service.UserService

	for _, opt := range opts {
		opt(srv)
	}

	return srv, nil
}

func (s *APIServer) GracefulRun(ctx context.Context, addr ...string) {
	if len(addr) > 0 && addr[0] != "" {
		if strings.Contains(addr[0], ":") {
			s.Server.Addr = addr[0]
		} else {
			s.Server.Addr = ":" + addr[0]
		}
	}

	s.setupRoutes()

	go func() {
		if err := s.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Println(err)
		}
	}()

	utils.WaitOSSignalGracefulShutdown(ctx, func(ctx context.Context) {
		log.Println("Shutting down server...")

		if err := s.Shutdown(ctx); err != nil {
			log.Println(err, "Server forced to shutdown")
		}

		for _, callback := range s.CallbackOnShutdown {
			callback(ctx)
		}

		log.Println("Server stopped properly")
	}, 5*time.Second)
}

func (s *APIServer) OnShutdown(callback func(context.Context)) {
	s.CallbackOnShutdown = append(s.CallbackOnShutdown, callback)
}
