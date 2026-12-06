package health_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alleneubank/go-template/internal/health"
)

type fakeCheck struct {
	name string
	err  error
}

func (f fakeCheck) Name() string                { return f.name }
func (f fakeCheck) Check(context.Context) error { return f.err }

func TestReadiness(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		checks []health.Check
		want   int
	}{
		{name: "no checks", want: http.StatusOK},
		{name: "all pass", checks: []health.Check{fakeCheck{name: "db"}}, want: http.StatusOK},
		{
			name:   "one fails",
			checks: []health.Check{fakeCheck{name: "db"}, fakeCheck{name: "queue", err: errors.New("down")}},
			want:   http.StatusServiceUnavailable,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			rec := httptest.NewRecorder()
			health.NewReadiness(tt.checks).ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/readyz", nil))
			if rec.Code != tt.want {
				t.Fatalf("status = %d, want %d", rec.Code, tt.want)
			}
		})
	}
}
