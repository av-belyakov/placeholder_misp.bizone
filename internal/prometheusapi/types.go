package prometheusapi

import "github.com/prometheus/client_golang/prometheus"

type PrometheusApi struct {
	registerer prometheus.Registerer
	settings   ApiSettings
	registry   *prometheus.Registry
}

// settings настройки модуля
type ApiSettings struct {
	apiKey            string
	host              string
	port              int
	connectionTimeout int
}
