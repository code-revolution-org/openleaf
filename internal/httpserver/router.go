// Package httpserver builds the application HTTP router.
// Package httpserver 构建应用 HTTP 路由。
package httpserver

import (
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/code-revolution-org/openleaf/internal/httpserver/handler"
)

// NewRouter builds the chi router with the base middleware stack.
// NewRouter 使用基础中间件构建 chi 路由。
func NewRouter() chi.Router {
	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	// 与 server 的 WriteTimeout 对齐 / align with the server WriteTimeout
	r.Use(middleware.Timeout(30 * time.Second))

	r.Get("/", handler.Root)
	return r
}
