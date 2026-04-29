package platform

type routeHandler struct {
	path    string
	method  string
	handler handlerFunc
}

type PABRouter struct {
	prefix   string
	handlers []*routeHandler
}

// Creates new PAB router
// Prefix must start with "/" except if it's ""
func NewRouter(prefix string) *PABRouter {
	return &PABRouter{
		prefix:   prefix,
		handlers: []*routeHandler{},
	}
}

// Add a single router handler to the router
func (r *PABRouter) AddHandler(method, path string, handler handlerFunc) {
	r.handlers = append(r.handlers, &routeHandler{
		path:    path,
		method:  method,
		handler: handler,
	})
}
