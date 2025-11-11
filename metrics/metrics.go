package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

const (
	MetricsNamespace     = "app"
	MetricsSubsystemUser = "user"
	MetricsSubsystemHTTP = "http"
)

var (
	Registry *prometheus.Registry
)

var (
	HTTPRequestCounter         *prometheus.CounterVec
	HTTPRequestDurationSeconds *prometheus.HistogramVec
	HTTPRequestsInFlight       *prometheus.GaugeVec
)

var (
	LoginSuccessCounter prometheus.Counter
	LoginFailedCounter  prometheus.Counter
	UserCreatedCounter  prometheus.Counter
)

func New() *prometheus.Registry {
	Registry = prometheus.NewRegistry()

	opt := collectors.ProcessCollectorOpts{
		Namespace: MetricsNamespace,
	}

	Registry.MustRegister(collectors.NewProcessCollector(opt))
	Registry.MustRegister(collectors.NewGoCollector())

	registerSystemMetrics()
	authMetrics()

	UserCreatedCounter = prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: MetricsNamespace,
		Subsystem: MetricsSubsystemUser,
		Name:      "total",
		Help:      "The total number of users created.",
	})
	Registry.MustRegister(UserCreatedCounter)

	return Registry
}

func registerSystemMetrics() {
	HTTPRequestCounter = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: MetricsNamespace,
		Subsystem: MetricsSubsystemHTTP,
		Name:      "requests_total",
		Help:      "The total number of http API requests.",
	}, []string{"method", "path", "status"})
	Registry.MustRegister(HTTPRequestCounter)

	HTTPRequestDurationSeconds = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: MetricsNamespace,
		Subsystem: MetricsSubsystemHTTP,
		Name:      "requests_duration_seconds",
		Help:      "The total duration of http API requests.",
	}, []string{"method", "path"})
	Registry.MustRegister(HTTPRequestDurationSeconds)

	HTTPRequestsInFlight = prometheus.NewGaugeVec(prometheus.GaugeOpts{
		Namespace: MetricsNamespace,
		Subsystem: MetricsSubsystemHTTP,
		Name:      "requests_in_flight",
		Help:      "The number of http API requests in flight.",
	}, []string{"method", "path"})
	Registry.MustRegister(HTTPRequestsInFlight)
}

func authMetrics() {
	LoginSuccessCounter = prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: MetricsNamespace,
		Subsystem: MetricsSubsystemUser,
		Name:      "login_success_total",
		Help:      "The total number of successful logins.",
	})
	Registry.MustRegister(LoginSuccessCounter)

	LoginFailedCounter = prometheus.NewCounter(prometheus.CounterOpts{
		Namespace: MetricsNamespace,
		Subsystem: MetricsSubsystemUser,
		Name:      "login_failed_total",
		Help:      "The total number of failed logins.",
	})
	Registry.MustRegister(LoginFailedCounter)
}
