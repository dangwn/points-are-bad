package platform

import (
	"net/http"

	"github.com/dangwn/points-are-bad/points-are-bad/internal/db"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/errors"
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

	state map[GlobalStateKey]any

	Client *requests.HTTPClient

	VerificationSender VerificationSender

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
		if len(r.Middleware()) > 0 {
			group := p.engine.Group(r.prefix, r.Middleware()...)
			for _, h := range r.handlers {
				group.Handle(h.method, h.path, partialHandler(p, h.handler))
			}
		} else {
			for _, h := range r.handlers {
				if err := p.addHandler(h.method, r.prefix+h.path, h.handler); err != nil {
					return errors.PABCompileError(err.Error())
				}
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

// GetPredictionCutoffHoursBefore returns the hours-before-kickoff cutoff.
func (p *PABApi) GetPredictionCutoffHoursBefore() int {
	if p.state == nil {
		return 0
	}
	return p.state[PredictionCutoffHoursBefore].(*StateVariable[int]).Get()
}

// SetPredictionCutoffHoursBefore updates the hours-before-kickoff cutoff and flushes the Redis cache.
func (p *PABApi) SetPredictionCutoffHoursBefore(hours int) {
	p.state[PredictionCutoffHoursBefore].(*StateVariable[int]).Set(hours)
	if p.Redis != nil {
		_ = p.Redis.FlushAll()
	}
}

// GetAcceptNewUsers returns whether the system is accepting new user signups.
func (p *PABApi) GetAcceptNewUsers() bool {
	if p.state == nil {
		return false
	}
	return p.state[AcceptNewUsers].(*StateVariable[bool]).Get()
}

// SetAcceptNewUsers updates whether the system accepts new user signups and flushes the Redis cache.
func (p *PABApi) SetAcceptNewUsers(accept bool) {
	p.state[AcceptNewUsers].(*StateVariable[bool]).Set(accept)
	if p.Redis != nil {
		_ = p.Redis.FlushAll()
	}
}

// Run starts the HTTP server.
func (p *PABApi) Run(addr ...string) error {
	if !p.compiled {
		return errors.PABCompileError("could not run as API not compiled")
	}
	return p.engine.Run(addr...)
}

// ServeHTTP implements http.Handler.
func (p *PABApi) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	p.engine.ServeHTTP(w, req)
}
