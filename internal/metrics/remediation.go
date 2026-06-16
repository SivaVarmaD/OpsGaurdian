package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

var (
	RemediationSuccesses = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "opsguardian_remediation_success_total",
			Help: "Total successful remediations",
		},
	)

	RemediationFailures = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "opsguardian_remediation_failures_total",
			Help: "Total failed remediations",
		},
	)

	DeadLetters = prometheus.NewGauge(
		prometheus.GaugeOpts{
			Name: "opsguardian_dead_letter_total",
			Help: "Current dead letter count",
		},
	)
)

func RegisterRemediationMetrics() {

	prometheus.MustRegister(
		RemediationSuccesses,
		RemediationFailures,
		DeadLetters,
	)
}
