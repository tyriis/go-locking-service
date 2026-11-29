package metrics

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

// promauto registers every collector in the default Prometheus registry and
// panics when the same metric is registered twice, so the service under test is
// created once per test binary instead of once per test.
var (
	testService     *PrometheusMetricsService
	testServiceOnce sync.Once
)

func newTestService() *PrometheusMetricsService {
	testServiceOnce.Do(func() {
		testService = NewPrometheusMetricsService()
	})
	return testService
}

// TestNewPrometheusMetricsServiceInitialisesAllCounters guards the regression
// where userActionCounter and errorCounter were left nil by the constructor, so
// recording a user action or an error dereferenced a nil *prometheus.CounterVec
// and crashed the process.
func TestNewPrometheusMetricsServiceInitialisesAllCounters(t *testing.T) {
	svc := newTestService()

	assert.NotNil(t, svc.httpRequestDuration)
	assert.NotNil(t, svc.httpRequestCounter)
	assert.NotNil(t, svc.userActionCounter)
	assert.NotNil(t, svc.errorCounter)
	assert.NotNil(t, svc.locksCounter)
}

func TestRecordUserActionAndIncrementErrorCountDoNotPanic(t *testing.T) {
	svc := newTestService()

	assert.NotPanics(t, func() {
		svc.RecordUserAction("test")
	}, "RecordUserAction must not dereference a nil counter")

	assert.NotPanics(t, func() {
		svc.IncrementErrorCount("test")
	}, "IncrementErrorCount must not dereference a nil counter")
}
