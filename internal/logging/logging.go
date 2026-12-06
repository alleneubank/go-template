// Package logging provides the process's zap logger.
package logging

import (
	"io"
	"os"

	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/alleneubank/go-template/internal/config"
)

// New builds a JSON logger on stderr at the configured level.
//
// Stderr is unbuffered, so there is nothing to flush at exit. It is wrapped as a plain io.Writer
// because syncing a terminal, pipe or closed descriptor fails (EINVAL, ENOTTY, EBADF) while losing
// nothing.
func New(cfg config.Config) *zap.Logger {
	encoder := zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig())
	sink := zapcore.AddSync(struct{ io.Writer }{os.Stderr})
	core := zapcore.NewCore(encoder, sink, cfg.LogLevel)
	return zap.New(core, zap.AddCaller(), zap.AddStacktrace(zapcore.ErrorLevel))
}

// Module provides *zap.Logger and routes fx's own events through it.
var Module = fx.Module("logging",
	fx.Provide(New),
	fx.WithLogger(func(logger *zap.Logger) fxevent.Logger { return &fxevent.ZapLogger{Logger: logger} }),
)
