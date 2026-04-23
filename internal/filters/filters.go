package filters

import (
	"sort"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"

	"github.com/tns/go-foaas/internal/renderers"
)

// NextFn is the continuation passed to a filter's Process. Calling it hands
// control to the next filter, or to the final renderer when the chain is empty.
type NextFn func(c *gin.Context, data *renderers.Data)

type Filter struct {
	Name     string
	Priority int

	// Register lets a filter attach middleware (e.g. i18next language detection).
	// Optional; leave nil if the filter needs no setup.
	Register func(engine *gin.Engine)

	// Applies reports whether the filter should participate in the current request.
	Applies func(c *gin.Context) bool

	// Process runs the filter's work and must eventually invoke next to keep the
	// chain moving; a filter that short-circuits (e.g. on upstream error) may skip it.
	Process func(c *gin.Context, data *renderers.Data, next NextFn)
}

// All returns every configured filter sorted by priority ascending, so the
// server can iterate in a deterministic, lowest-priority-first order.
func All(logger *logrus.Logger) []*Filter {
	fs := make([]*Filter, 0, 1)
	fs = append(fs, newI18nFilter(logger))

	sort.SliceStable(fs, func(i, j int) bool {
		return fs[i].Priority < fs[j].Priority
	})
	return fs
}
