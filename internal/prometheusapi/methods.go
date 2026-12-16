package prometheusapi

import "github.com/prometheus/client_golang/prometheus"

// GetRegisterer
func (p *PrometheusApi) GetRegisterer() prometheus.Registerer {
	return p.registerer
}

// GetRegistry
func (p *PrometheusApi) GetRegistry() *prometheus.Registry {
	return p.registry
}
