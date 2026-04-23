package foaas

import (
	"fmt"
	"html"
	"net/http"
	"strings"

	"github.com/gin-contrib/gzip"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/tns/go-foaas/internal/config"
	"github.com/tns/go-foaas/internal/filters"
	"github.com/tns/go-foaas/internal/operations"
	"github.com/tns/go-foaas/internal/renderers"
)

// Version is reported by /version. Pinned here rather than wired through
// build flags because the JS source treats it as a constant in package.json
// and there is no production deploy pipeline that needs to override it.
const Version = "20260316-fd2c3ec"

// httpStatusAllTheFucks is the JS service's signature 622 response code,
// served when no operation route matches.
const httpStatusAllTheFucks = 622

const publicDir = "./public"

// Server bundles the gin engine with the operation/renderer/filter registries
// it routes against. Built via NewServer; do not zero-construct.
type Server struct {
	logger    *logrus.Logger
	config    *config.Config
	engine    *gin.Engine
	ops       []*operations.Operation
	renderers []*renderers.Renderer
	filters   []*filters.Filter
	mimes     []string
	mimeIndex map[string]*renderers.Renderer
	fucksHTML string
}

func NewServer(cfg *config.Config, logger *logrus.Logger) *Server {
	gin.SetMode(ginModeFor(cfg.Env))

	engine := gin.New()
	engine.Use(gin.Recovery())

	rs := renderers.All()
	mimes := make([]string, 0, len(rs))
	mimeIndex := make(map[string]*renderers.Renderer, len(rs))
	for _, r := range rs {
		mimes = append(mimes, r.Mime)
		mimeIndex[r.Mime] = r
	}

	s := &Server{
		logger:    logger,
		config:    cfg,
		engine:    engine,
		ops:       operations.All(),
		renderers: rs,
		filters:   filters.All(logger),
		mimes:     mimes,
		mimeIndex: mimeIndex,
	}

	s.installMiddleware()
	s.installFilterRegistrations()
	s.installRoutes()
	s.fucksHTML = s.buildFucksDoc()

	return s
}

// Run starts the HTTP listener on the configured port. The caller is expected
// to treat a non-nil return as fatal.
func (s *Server) Run() error {
	addr := fmt.Sprintf(":%d", s.config.Port)
	s.logger.WithFields(logrus.Fields{"port": s.config.Port, "version": Version}).Info("Starting FOAAS Go server.")
	if err := s.engine.Run(addr); err != nil {
		return fmt.Errorf("failed to run gin engine for FOAAS: %w", err)
	}
	return nil
}

func (s *Server) installMiddleware() {
	if s.config.Env == config.EnvProd {
		s.engine.Use(s.httpsRedirect)
	}

	s.engine.Use(gzip.Gzip(gzip.DefaultCompression))

	// "A man is not dead while his name is still spoken." -- Pratchett tribute, ported verbatim from the JS server.
	s.engine.Use(func(c *gin.Context) {
		c.Header("X-Clacks-Overhead", "GNU Terry Pratchett")
		c.Next()
	})

	s.engine.Use(s.corsMiddleware)

	if s.config.Debug {
		s.engine.Use(func(c *gin.Context) {
			s.logger.WithField("path", c.Request.URL.Path).Info("Incoming request to FOAAS.")
			c.Next()
		})
	}
}

func (s *Server) installFilterRegistrations() {
	for _, f := range s.filters {
		if f.Register == nil {
			continue
		}
		f.Register(s.engine)
	}
}

func (s *Server) installRoutes() {
	// OPTIONS short-circuits to satisfy CORS preflight without hitting an operation.
	s.engine.OPTIONS("/*any", func(c *gin.Context) { c.Status(http.StatusOK) })

	s.engine.GET("/", s.sendIndex)
	s.engine.GET("/index.html", s.sendIndex)
	s.engine.GET("/favicon.ico", func(c *gin.Context) { c.File(publicDir + "/favicon.ico") })

	s.engine.GET("/fucks", func(c *gin.Context) {
		c.Header("Content-Type", "text/html")
		c.String(http.StatusOK, "%s", s.fucksHTML)
	})

	s.engine.GET("/operations", func(c *gin.Context) {
		c.JSON(http.StatusOK, operations.Descriptors(s.ops))
	})

	for _, op := range s.ops {
		op := op
		s.engine.GET(op.URL, func(c *gin.Context) {
			message, subtitle := op.Generate(c, Version)
			s.Output(c, message, subtitle)
		})
	}

	s.engine.NoRoute(s.noRouteHandler)
}

// noRouteHandler is gin's analogue of Express's terminal app.use(send622): it
// dispatches any path that did not match a registered operation. Two-segment
// GETs become the default /:thing/:from response (what the JS router served as
// a real route) and everything else lands on the 622 sentinel.
func (s *Server) noRouteHandler(c *gin.Context) {
	if c.Request.Method == http.MethodGet {
		if segments := splitPath(c.Request.URL.Path); len(segments) == 2 {
			s.defaultFuck(c, segments[0], segments[1])
			return
		}
	}
	s.sendAllTheFucks(c)
}

// defaultFuck produces the two-segment default response ("Fuck thing. - from")
// that the JS router exposed at /:thing/:from. Pulled out of the NoRoute
// dispatcher so it reads as a first-class handler rather than an inline branch.
func (s *Server) defaultFuck(c *gin.Context, thing, from string) {
	s.Output(c, fmt.Sprintf("Fuck %s.", thing), "- "+from)
}

// sendAllTheFucks emits the FOAAS signature 622 response for anything the
// router cannot satisfy. Mirrors send622 in the JS implementation.
func (s *Server) sendAllTheFucks(c *gin.Context) {
	s.outputWithStatus(c, httpStatusAllTheFucks,
		"622 - All The Fucks",
		"Server invites you to consider the truly monumental amount of fucks it couldn't give about your request.",
	)
}

func (s *Server) outputWithStatus(c *gin.Context, status int, message, subtitle string) {
	data := &renderers.Data{Message: message, Subtitle: subtitle, Status: status}
	s.runPipeline(c, data)
}

// Output is the Go analogue of FOAAS#output: it stashes the render payload on
// the gin context, walks the applicable filter chain in priority order, and
// hands off to the final renderer when the chain is exhausted. Public so that
// any future external operation can drive the same pipeline.
func (s *Server) Output(c *gin.Context, message, subtitle string) {
	s.runPipeline(c, &renderers.Data{Message: message, Subtitle: subtitle})
}

func (s *Server) runPipeline(c *gin.Context, data *renderers.Data) {
	c.Set(renderers.ContextKey, data)

	pending := make([]*filters.Filter, 0, len(s.filters))
	for _, f := range s.filters {
		if f.Applies(c) {
			pending = append(pending, f)
		}
	}

	var step func(c *gin.Context, d *renderers.Data)
	step = func(c *gin.Context, d *renderers.Data) {
		if len(pending) == 0 {
			s.process(c, d)
			return
		}
		// JS pops from the end so highest-index (and therefore highest-priority) filter runs first; mirror that.
		next := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		next.Process(c, d, step)
	}
	step(c, data)
}

// process performs content negotiation and dispatches to the matched renderer,
// or returns 406 if the client demanded a format we do not support.
func (s *Server) process(c *gin.Context, data *renderers.Data) {
	s.logger.WithFields(logrus.Fields{
		"method":     c.Request.Method,
		"url":        c.Request.URL.RequestURI(),
		"statusCode": c.Writer.Status(),
	}).Info("Handled FOAAS request.")

	mime := s.negotiateMime(c)
	if mime == "" {
		c.Status(http.StatusNotAcceptable)
		return
	}
	s.mimeIndex[mime].Render(c, data)
}

// negotiateMime mimics Express's req.accepts(formats): if the client provided
// an Accept header we return the best-matching offered mime, otherwise we fall
// back to the first registered renderer (HTML in our setup).
func (s *Server) negotiateMime(c *gin.Context) string {
	accept := c.GetHeader("Accept")
	if accept == "" {
		return s.mimes[0]
	}
	if best := c.NegotiateFormat(s.mimes...); best != "" {
		return best
	}
	if strings.Contains(accept, "*/*") {
		return s.mimes[0]
	}
	return ""
}

func (s *Server) corsMiddleware(c *gin.Context) {
	c.Header("Access-Control-Allow-Origin", "*")
	c.Header("Access-Control-Allow-Methods", "GET, OPTIONS")
	c.Header("Access-Control-Allow-Headers", "Content-Type")
	c.Next()
}

// httpsRedirect honours an upstream load balancer's X-Forwarded-Proto so the
// server only emits a redirect when traffic is actually arriving over plain HTTP.
func (s *Server) httpsRedirect(c *gin.Context) {
	proto := c.GetHeader("X-Forwarded-Proto")
	if proto == "" || proto == "https" {
		c.Next()
		return
	}
	target := fmt.Sprintf("https://%s%s", c.Request.Host, c.Request.URL.RequestURI())
	c.Redirect(http.StatusMovedPermanently, target)
	c.Abort()
}

func (s *Server) sendIndex(c *gin.Context) {
	c.File(publicDir + "/index.html")
}

// buildFucksDoc generates the documentation table the JS server produces by
// hitting itself at startup. We avoid the self-request by directly invoking
// each operation's Generate with placeholder param values that mirror the
// "literal :from" the JS code accidentally produces (the route values are
// the unsubstituted URL pattern segments).
func (s *Server) buildFucksDoc() string {
	var b strings.Builder
	for _, op := range s.ops {
		path, message, subtitle := renderExampleFor(op)
		row := fmt.Sprintf(
			"<tr><td>%s</td><td> Will return content of the form '%s %s'</td></tr>",
			html.EscapeString(path),
			html.EscapeString(message),
			html.EscapeString(subtitle),
		)
		b.WriteString(row)
	}
	return b.String()
}

// renderExampleFor invokes the operation against a synthetic gin context whose
// params are the literal URL placeholders (":from", ":name", etc). This matches
// the JS bootstrap behaviour where it issues HTTP requests to the unsubstituted
// URLs and renders whatever comes back.
func renderExampleFor(op *operations.Operation) (string, string, string) {
	c := &gin.Context{}
	params := make(gin.Params, 0, len(op.Fields))
	for _, f := range op.Fields {
		params = append(params, gin.Param{Key: f.Field, Value: ":" + f.Field})
	}
	c.Params = params
	message, subtitle := op.Generate(c, Version)
	return op.URL, message, subtitle
}

func splitPath(p string) []string {
	trimmed := strings.Trim(p, "/")
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "/")
}

func ginModeFor(env config.Env) string {
	switch env {
	case config.EnvProd:
		return gin.ReleaseMode
	case config.EnvTest:
		return gin.TestMode
	default:
		return gin.DebugMode
	}
}
