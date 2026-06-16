package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
)

var IncidentsCreated = prometheus.NewCounter(
	prometheus.CounterOpts{
		Name: "opsguardian_incidents_created_total",
		Help: "Total incidents created",
	},
)

func Register() {

	prometheus.MustRegister(
		IncidentsCreated,
	)
}