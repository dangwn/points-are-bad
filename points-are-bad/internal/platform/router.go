package platform

type routeHandler struct {
	path    string
	method  string
	handler handlerFunc
}

// PABRouter groups route handlers under a common path prefix.
type PABRouter struct {
	prefix   string
	handlers []*routeHandler
}

// NewRouter creates a PABRouter with the given path prefix.
func NewRouter(prefix string) *PABRouter {
	return &PABRouter{
		prefix:   prefix,
		handlers: []*routeHandler{},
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
