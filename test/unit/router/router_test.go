package router

import (
	"net/http"
	"testing"

	"github.com/prasanga/ai-gateway/test/helpers"
)

func TestHealthEndpoints(t *testing.T) {
	e := helpers.NewTestEnv(t)
	for _, path := range []string{"/api/v1/health", "/api/v1/live", "/api/v1/ready"} {
		status, body := helpers.Do(t, http.MethodGet, e.URL(path), nil, nil)
		helpers.AssertStatus(t, http.StatusOK, status, body)
	}
}

func TestMetricsEndpoint(t *testing.T) {
	e := helpers.NewTestEnv(t)
	status, body := helpers.Do(t, http.MethodGet, e.URL("/metrics"), nil, nil)
	helpers.AssertStatus(t, http.StatusOK, status, body)
}

func TestStubEndpointsReturn501(t *testing.T) {
	e := helpers.NewTestEnv(t)
	for _, path := range []string{
		"/api/v1/models",
		"/api/v1/providers",
		"/api/v1/billing/plans",
		"/api/v1/usage",
	} {
		status, body := helpers.Do(t, http.MethodGet, e.URL(path), nil, nil)
		helpers.AssertStatus(t, http.StatusNotImplemented, status, body)
		helpers.AssertErrorCode(t, body, "not_implemented")
	}
}

func TestUnknownRouteReturns404(t *testing.T) {
	e := helpers.NewTestEnv(t)
	status, _ := helpers.Do(t, http.MethodGet, e.URL("/api/v1/does-not-exist"), nil, nil)
	helpers.AssertStatus(t, http.StatusNotFound, status, nil)
}

func TestMethodNotAllowed(t *testing.T) {
	e := helpers.NewTestEnv(t)
	// /api/v1/health is registered for GET only.
	status, _ := helpers.Do(t, http.MethodPost, e.URL("/api/v1/health"), nil, nil)
	helpers.AssertStatus(t, http.StatusMethodNotAllowed, status, nil)
}
