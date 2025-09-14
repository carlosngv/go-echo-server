package rest

import (
	"github.com/carlosngv/go-echo-server/internal/infrastructure/api/rest/handler"
	"github.com/carlosngv/go-echo-server/internal/infrastructure/api/rest/middleware"
)

func (s *Server) routes(h *handler.Handler, m *middleware.Middleware) {
	s.echo.GET("/hello", h.HelloWorld)
}