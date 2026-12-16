package httpapi

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/stretchr/testify/assert"
)

func TestMetricsMiddleware(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantRoute  string
		wantStatus string
	}{
		{name: "route pattern", path: "/actors/123", wantRoute: "/actors/{id}", wantStatus: "201"},
		{name: "no explicit status", path: "/healthy", wantRoute: "/healthy", wantStatus: "200"},
		{name: "unmatched", path: "/nope", wantRoute: "unmatched", wantStatus: "404"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := NewMetrics(prometheus.NewRegistry())
			r := chi.NewRouter()
			r.Use(m.Middleware)
			r.Get("/actors/{id}", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusCreated) })
			r.Get("/healthy", func(http.ResponseWriter, *http.Request) {})

			r.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, tt.path, http.NoBody))

			assert.InDelta(t, 1, testutil.ToFloat64(m.requests.WithLabelValues(http.MethodGet, tt.wantRoute, tt.wantStatus)), 0)
			assert.Equal(t, 1, testutil.CollectAndCount(m.duration))
		})
	}
}

func TestEndpointMiddleware(t *testing.T) {
	endpoint := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusAccepted) })
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusTeapot) })

	tests := []struct {
		name string
		path string
		want int
	}{
		{name: "endpoint path", path: "/metrics", want: http.StatusAccepted},
		{name: "other path", path: "/actors", want: http.StatusTeapot},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()

			EndpointMiddleware("/metrics", endpoint)(next).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tt.path, http.NoBody))

			assert.Equal(t, tt.want, rec.Code)
		})
	}
}
