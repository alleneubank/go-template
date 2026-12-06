// Package httpserver runs the process's HTTP server on the fx lifecycle.
package httpserver

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/fx"
	"go.uber.org/zap"

	"github.com/alleneubank/go-template/internal/config"
)

// Route is one handler on the server's mux, using Go 1.22+ patterns such as "GET /healthz".
type Route struct {
	Pattern string
	Handler http.Handler
}

const (
	readHeaderTimeout = 5 * time.Second
	readTimeout       = 30 * time.Second
	writeTimeout      = 30 * time.Second
	idleTimeout       = 2 * time.Minute
	maxHeaderBytes    = 64 << 10
)

type params struct {
	fx.In

	Lifecycle  fx.Lifecycle
	Shutdowner fx.Shutdowner
	Config     config.Config
	Logger     *zap.Logger
	Routes     []Route `group:"routes"`
}

// NewRegistry returns a Prometheus registry with the Go runtime and process collectors.
func NewRegistry() *prometheus.Registry {
	registry := prometheus.NewRegistry()
	registry.MustRegister(collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	return registry
}

// NewMux registers every route plus /metrics. A duplicate pattern panics at start, which fx reports.
func NewMux(routes []Route, registry *prometheus.Registry) *http.ServeMux {
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{Registry: registry}))
	for _, route := range routes {
		mux.Handle(route.Pattern, route.Handler)
	}
	return mux
}

func run(p params, registry *prometheus.Registry) {
	server := &http.Server{
		Addr:              p.Config.HTTPAddr,
		Handler:           NewMux(p.Routes, registry),
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
		ErrorLog:          zap.NewStdLog(p.Logger),
	}
	p.Lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			// Listen before returning so a taken port fails the start instead of the background goroutine.
			listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", server.Addr)
			if err != nil {
				return fmt.Errorf("listen on %s: %w", server.Addr, err)
			}
			p.Logger.Info("http server listening", zap.String("addr", listener.Addr().String()))
			go func() {
				if err := server.Serve(listener); !errors.Is(err, http.ErrServerClosed) {
					p.Logger.Error("http server stopped", zap.Error(err))
					_ = p.Shutdowner.Shutdown(fx.ExitCode(1))
				}
			}()
			return nil
		},
		OnStop: func(ctx context.Context) error {
			ctx, cancel := context.WithTimeout(ctx, p.Config.ShutdownTimeout)
			defer cancel()
			return server.Shutdown(ctx)
		},
	})
}

// Module serves the "routes" group and /metrics on Config.HTTPAddr.
var Module = fx.Module("httpserver",
	fx.Provide(NewRegistry),
	fx.Invoke(run),
)
