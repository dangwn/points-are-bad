package platform

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/errors"
	rmq "github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/rabbitmq"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/redis"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/platform/services/requests"
	"github.com/dangwn/points-are-bad/points-are-bad/internal/shared/logging"
	db "github.com/dangwn/points-are-bad/points-are-bad/internal/db"
)

// PAB API Defintion
// Contains a gin engine for handling incoming requests, internal http client
// mainly used for request forwarding, kafka and redis functionalities, and logging
type PABApi struct {
	id       string
	hostname string

	engine  *gin.Engine
	routers []*PABRouter

	config   *PABConfig
	compiled bool

	Client *requests.HTTPClient

	Publisher rmq.AbstractPublisher
	Consumer  rmq.AbstractConsumer

	Redis redis.AbstractRedisClient

	Driver *db.Driver

	Logger *logging.Logger
}

// Method for adding a PAB Router to the routers array
func (p *PABApi) AddRouters(routers ...*PABRouter) {
	p.routers = append(p.routers, routers...)
}

// Compilation method for the PAB API
// API cannot be run without a successful compilation
// Adds the default endpoints to the engine, followed by the endpoints
// from the routers
// Any error causes a failed compile
func (p *PABApi) Compile() error {
	if p.compiled {
		return errors.PABCompileError("api already compiled")
	}

	var err error
	p.addHandler("GET", "/healthz", health)
	p.addHandler("GET", "/config", getConfig)
	p.addHandler("GET", "/info", getInfo)

	for _, r := range p.routers {
		for _, h := range r.handlers {
			if err = p.addHandler(h.method, r.prefix+h.path, h.handler); err != nil {
				return errors.PABCompileError(err.Error())
			}
		}
	}

	p.compiled = true
	return nil
}

// Exposed method for retrieving the config
func (p *PABApi) Config() *PABConfig {
	return p.config
}

// Runs the API at the specified address if successfully compiled
func (p *PABApi) Run(addr ...string) error {
	if !p.compiled {
		return errors.PABCompileError("could not run as API not compiled")
	}

	// Start consumer
	p.Consumer.Run()

	return p.engine.Run(addr...)
}

// For serving single requests locally to the API
func (p *PABApi) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	p.engine.ServeHTTP(w, req)
}
