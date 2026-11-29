package service

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/gorilla/mux"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/tyriis/go-locking-service/internal/domain"
	"github.com/tyriis/go-locking-service/internal/infrastructure"
	"github.com/tyriis/go-locking-service/internal/metrics"
)

// newTestHandler returns a handler with no use case: the paths under test fail
// validation before the use case is ever reached.
func newTestHandler() *WebserviceHandler {
	return NewWebserviceHandler(nil, infrastructure.NewMockLogger())
}

// promauto panics on duplicate metric registration, so the metrics service is
// created once per test binary.
var (
	testMetricsService     *metrics.PrometheusMetricsService
	testMetricsServiceOnce sync.Once
)

func newTestMetricsMiddleware() *metrics.MetricsMiddleware {
	testMetricsServiceOnce.Do(func() {
		testMetricsService = metrics.NewPrometheusMetricsService()
	})
	return metrics.NewMetricsMiddleware(testMetricsService)
}

func TestHandleErrorMapsValidationErrorToBadRequest(t *testing.T) {
	h := newTestHandler()
	rec := httptest.NewRecorder()

	h.handleError(rec, domain.NewValidationError("LOCK_REQUIRES_OWNER", "owner is required"))

	assert.Equal(t, http.StatusBadRequest, rec.Code)

	var apiErr domain.APIError
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &apiErr))
	assert.Equal(t, http.StatusBadRequest, apiErr.Status)
	assert.Equal(t, "LOCK_REQUIRES_OWNER: owner is required", apiErr.Message)
}

// TestCreateLockWithMissingOwnerReturnsBadRequest drives the same route wiring
// as cmd/app/main.go: the handler behind the metrics middleware, which records a
// server error for any 5xx response. A validation error that fell through to the
// default case returned 500 and then crashed on the nil error counter.
func TestCreateLockWithMissingOwnerReturnsBadRequest(t *testing.T) {
	h := newTestHandler()
	router := mux.NewRouter()
	router.Handle("/api/v1/locks",
		newTestMetricsMiddleware().Middleware(http.HandlerFunc(h.CreateLock)),
	).Methods(http.MethodPost)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/locks",
		strings.NewReader(`{"key":"bad-request-test"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusBadRequest, rec.Code)

	var apiErr domain.APIError
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &apiErr))
	assert.Equal(t, http.StatusBadRequest, apiErr.Status)
	assert.Equal(t, "LOCK_REQUIRES_OWNER: owner is required", apiErr.Message)
}
