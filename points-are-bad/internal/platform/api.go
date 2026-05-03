package platform

import (
	"net/http"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/db"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/errors"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/rabbitmq"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/requests"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"
	"github.com/gin-gonic/gin"
)

type ginRoute struct {
	method  string
	path    string
	handler gin.HandlerFunc
}

// PABApi is the central API server containing the HTTP engine, service clients, and routing.
type PABApi struct {
	id       string
	hostname string

	engine  *gin.Engine
	routers []*PABRouter
	routes  []ginRoute

	config   *PABConfig
	compiled bool

	Client *requests.HTTPClient

	Publisher rabbitmq.AbstractPublisher
	Consumer  rabbitmq.AbstractConsumer

	Redis redis.AbstractRedisClient

	Driver *db.Driver

	Logger *logging.Logger
}

// AddRouters appends one or more routers to the API.
func (p *PABApi) AddRouters(routers ...*PABRouter) {
	p.routers = append(p.routers, routers...)
}

// AddGINHandler registers a raw gin handler to be attached during Compile.
func (p *PABApi) AddGINHandler(method, path string, handler gin.HandlerFunc) {
	p.routes = append(p.routes, ginRoute{
		method:  method,
		path:    path,
		handler: handler,
	})
}

// Compile registers all routes and finalizes the API for serving.
func (p *PABApi) Compile() error {
	if p.compiled {
		return errors.PABCompileError("api already compiled")
	}

	p.addHandler("GET", "/healthz", health)
	p.addHandler("GET", "/config", getConfig)
	p.addHandler("GET", "/info", getInfo)

	for _, r := range p.routers {
		for _, h := range r.handlers {
			if err := p.addHandler(h.method, r.prefix+h.path, h.handler); err != nil {
				return errors.PABCompileError(err.Error())
			}
		}
	}

	for _, route := range p.routes {
		if err := p.addGINHandler(route.method, route.path, route.handler); err != nil {
			return errors.PABCompileError(err.Error())
		}
	}

	p.compiled = true
	return nil
}

// Config returns the API configuration.
func (p *PABApi) Config() *PABConfig {
	return p.config
}

// Run starts the HTTP server and the message consumer.
func (p *PABApi) Run(addr ...string) error {
	if !p.compiled {
		return errors.PABCompileError("could not run as API not compiled")
	}
	p.Consumer.Run()
	return p.engine.Run(addr...)
}

// ServeHTTP implements http.Handler.
func (p *PABApi) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	p.engine.ServeHTTP(w, req)
}
