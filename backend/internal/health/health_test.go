package health

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestProbes(t *testing.T) {
	dbError := errors.New("private database error")
	for _, tc := range []struct {
		name, path, body string
		err              error
		status           int
		ping             bool
	}{
		{"liveness", "/healthz", "{\"status\":\"ok\"}\n", dbError, 200, false},
		{"ready", "/readyz", "{\"status\":\"ok\"}\n", nil, 200, true},
		{"not ready", "/readyz", "{\"error\":{\"code\":\"not_ready\",\"message\":\"Service unavailable\"}}\n", dbError, 503, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var called bool
			router := Router(func(ctx context.Context) error {
				called = true
				if _, ok := ctx.Deadline(); !ok {
					t.Fatal("database probe has no deadline")
				}
				return tc.err
			})
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if response.Code != tc.status || response.Body.String() != tc.body || called != tc.ping {
				t.Fatalf("status=%d body=%q ping=%t", response.Code, response.Body.String(), called)
			}
		})
	}
}
