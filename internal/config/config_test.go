package config_test

import (
	"testing"
	"time"

	"go.uber.org/zap/zapcore"

	"github.com/alleneubank/go-template/internal/config"
)

func env(values map[string]string) config.Lookup {
	return func(key string) (string, bool) {
		value, found := values[key]
		return value, found
	}
}

func TestFromEnv(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		values  map[string]string
		want    config.Config
		wantErr bool
	}{
		{
			name:   "defaults",
			values: map[string]string{"HTTP_ADDR": ":8080"},
			want:   config.Config{HTTPAddr: ":8080", ShutdownTimeout: 20 * time.Second, LogLevel: zapcore.InfoLevel},
		},
		{
			name:   "overrides",
			values: map[string]string{"HTTP_ADDR": ":9000", "SHUTDOWN_TIMEOUT": "5s", "LOG_LEVEL": "debug"},
			want:   config.Config{HTTPAddr: ":9000", ShutdownTimeout: 5 * time.Second, LogLevel: zapcore.DebugLevel},
		},
		{name: "missing address", values: map[string]string{}, wantErr: true},
		{name: "unparsable timeout", values: map[string]string{"HTTP_ADDR": ":1", "SHUTDOWN_TIMEOUT": "soon"}, wantErr: true},
		{name: "timeout above bound", values: map[string]string{"HTTP_ADDR": ":1", "SHUTDOWN_TIMEOUT": "1h"}, wantErr: true},
		{name: "unknown level", values: map[string]string{"HTTP_ADDR": ":1", "LOG_LEVEL": "loud"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, err := config.FromEnv(env(tt.values))
			if tt.wantErr {
				if err == nil {
					t.Fatalf("FromEnv() = %+v, want an error", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("FromEnv() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("FromEnv() = %+v, want %+v", got, tt.want)
			}
		})
	}
}
