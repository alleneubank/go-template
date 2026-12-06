package main

import (
	"net"
	"net/http"
	"testing"

	"go.uber.org/fx"
	"go.uber.org/fx/fxtest"
	"go.uber.org/goleak"
)

func TestMain(m *testing.M) {
	goleak.VerifyTestMain(m)
}

func freeAddr(t *testing.T) string {
	t.Helper()
	listener, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	return addr
}

func TestAppServesHealthReadinessAndMetrics(t *testing.T) {
	addr := freeAddr(t)
	lookup := func(key string) (string, bool) {
		values := map[string]string{"HTTP_ADDR": addr, "LOG_LEVEL": "error"}
		value, found := values[key]
		return value, found
	}
	app := fxtest.New(t, app(lookup), fx.NopLogger)
	app.RequireStart()
	defer app.RequireStop()

	client := &http.Client{}
	for _, path := range []string{"/healthz", "/readyz", "/metrics"} {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+addr+path, nil)
		if err != nil {
			t.Fatal(err)
		}
		resp, err := client.Do(req)
		if err != nil {
			t.Fatalf("GET %s: %v", path, err)
		}
		if err := resp.Body.Close(); err != nil {
			t.Fatal(err)
		}
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET %s = %d, want 200", path, resp.StatusCode)
		}
	}
	client.CloseIdleConnections()
}

func TestAppRequiresHTTPAddr(t *testing.T) {
	missing := func(string) (string, bool) { return "", false }
	if err := fx.New(app(missing), fx.NopLogger).Err(); err == nil {
		t.Fatal("app started without HTTP_ADDR")
	}
}
