// Package health serves liveness and readiness endpoints.
package health

import (
	"context"
	"net/http"
	"time"

	"go.uber.org/fx"

	"github.com/alleneubank/go-template/internal/httpserver"
)

// Check reports whether one dependency is ready to serve.
type Check interface {
	Name() string
	Check(ctx context.Context) error
}

const checkTimeout = 2 * time.Second

// Readiness answers 200 only when every check passes within checkTimeout.
type Readiness struct {
	checks []Check
}

// NewReadiness serves the given checks.
func NewReadiness(checks []Check) *Readiness {
	return &Readiness{checks: checks}
}

func (r *Readiness) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	ctx, cancel := context.WithTimeout(req.Context(), checkTimeout)
	defer cancel()
	for _, check := range r.checks {
		if err := check.Check(ctx); err != nil {
			http.Error(w, check.Name()+": "+err.Error(), http.StatusServiceUnavailable)
			return
		}
	}
	w.WriteHeader(http.StatusOK)
}

type readinessParams struct {
	fx.In

	Checks []Check `group:"readiness"`
}

func routes(p readinessParams) []httpserver.Route {
	return []httpserver.Route{
		{Pattern: "GET /healthz", Handler: http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})},
		{Pattern: "GET /readyz", Handler: NewReadiness(p.Checks)},
	}
}

// Module registers /healthz and /readyz. Provide a Check into group "readiness" to gate readiness on it.
var Module = fx.Module("health",
	fx.Provide(fx.Annotate(routes, fx.ResultTags(`group:"routes,flatten"`))),
)
