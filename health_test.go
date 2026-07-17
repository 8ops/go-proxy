package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealthEndpoints(t *testing.T) {
	paths := []string{
		"/actuator/health/liveness",
		"/actuator/health/readiness",
	}

	srv := httptest.NewServer(newHealthMux())
	defer srv.Close()

	for _, path := range paths {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatalf("%s: %v", path, err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s: status = %d, want 200", path, resp.StatusCode)
		}
		if string(body) != "ready" {
			t.Errorf("%s: body = %q, want ready", path, string(body))
		}
	}
}
