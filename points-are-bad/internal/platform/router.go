package platform

import "github.com/gin-gonic/gin"

type routeHandler struct {
	path    string
	method  string
	handler handlerFunc
}

// PABRouter groups route handlers under a common path prefix.
type PABRouter struct {
	prefix     string
	handlers   []*routeHandler
	middleware []gin.HandlerFunc
}

// NewRouter creates a PABRouter with the given path prefix and optional middleware.
func NewRouter(prefix string, middleware ...gin.HandlerFunc) *PABRouter {
	return &PABRouter{
		prefix:     prefix,
		handlers:   []*routeHandler{},
		middleware: middleware,
	}
}

// AddHandler registers a handler for the given HTTP method and path.
func (r *PABRouter) AddHandler(method, path string, handler handlerFunc) {
	r.handlers = append(r.handlers, &routeHandler{
		path:    path,
		method:  method,
		handler: handler,
	})
}

// Middleware returns the middleware functions registered on this router.
func (r *PABRouter) Middleware() []gin.HandlerFunc {
	return r.middleware
}
