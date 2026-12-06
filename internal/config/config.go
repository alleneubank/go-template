// Package config reads the process configuration from the environment once, at start.
package config

import (
	"errors"
	"fmt"
	"time"

	"go.uber.org/fx"
	"go.uber.org/zap/zapcore"
)

// Config is everything the operator chooses for one process.
type Config struct {
	// HTTPAddr is the listen address for the HTTP server, for example ":8080".
	HTTPAddr string
	// ShutdownTimeout bounds how long in-flight requests may finish after SIGTERM.
	ShutdownTimeout time.Duration
	// LogLevel is the minimum zap level that is written.
	LogLevel zapcore.Level
}

// Lookup reads one environment variable; os.LookupEnv satisfies it.
type Lookup func(key string) (string, bool)

const (
	shutdownTimeoutMax = 5 * time.Minute
)

// FromEnv parses the configuration and reports every missing or invalid variable at once.
func FromEnv(lookup Lookup) (Config, error) {
	var cfg Config
	var errs []error

	addr, found := lookup("HTTP_ADDR")
	if found && addr != "" {
		cfg.HTTPAddr = addr
	} else {
		errs = append(errs, errors.New("HTTP_ADDR is required"))
	}

	cfg.ShutdownTimeout = 20 * time.Second
	if raw, found := lookup("SHUTDOWN_TIMEOUT"); found {
		timeout, err := time.ParseDuration(raw)
		switch {
		case err != nil:
			errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT: %w", err))
		case timeout <= 0 || timeout > shutdownTimeoutMax:
			errs = append(errs, fmt.Errorf("SHUTDOWN_TIMEOUT must be in (0, %s], got %s", shutdownTimeoutMax, timeout))
		default:
			cfg.ShutdownTimeout = timeout
		}
	}

	cfg.LogLevel = zapcore.InfoLevel
	if raw, found := lookup("LOG_LEVEL"); found {
		level, err := zapcore.ParseLevel(raw)
		if err != nil {
			errs = append(errs, fmt.Errorf("LOG_LEVEL: %w", err))
		} else {
			cfg.LogLevel = level
		}
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, fmt.Errorf("configuration: %w", err)
	}
	return cfg, nil
}

// Module provides Config from the process environment.
func Module(lookup Lookup) fx.Option {
	return fx.Module("config", fx.Provide(func() (Config, error) { return FromEnv(lookup) }))
}
