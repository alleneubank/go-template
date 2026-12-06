// Command example is a minimal HTTP service: health, readiness and metrics on the fx lifecycle.
package main

import (
	"os"

	"go.uber.org/fx"

	"github.com/alleneubank/go-template/internal/config"
	"github.com/alleneubank/go-template/internal/health"
	"github.com/alleneubank/go-template/internal/httpserver"
	"github.com/alleneubank/go-template/internal/logging"
)

func app(lookup config.Lookup) fx.Option {
	return fx.Options(
		config.Module(lookup),
		logging.Module,
		httpserver.Module,
		health.Module,
	)
}

func main() {
	fx.New(app(os.LookupEnv)).Run()
}
