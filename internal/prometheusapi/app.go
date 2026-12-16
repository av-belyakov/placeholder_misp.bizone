// Модуль для взаимодействия с API Prome
package prometheusapi

import (
	"regexp"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
)

// New настраивает модуль взаимодействия с API Prometheus
func New(constLabels prometheus.Labels) (*PrometheusApi, error) {
	api := &PrometheusApi{
		settings: ApiSettings{
			connectionTimeout: 10,
		},
	}

	api.registry = prometheus.NewRegistry()
	api.registerer = prometheus.WrapRegistererWith(constLabels, api.registry)

	// регистрируем стандартные гошные метрики
	if err := api.registry.Register(
		collectors.NewGoCollector(
			collectors.WithGoCollectorRuntimeMetrics(
				collectors.GoRuntimeMetricsRule{
					Matcher: regexp.MustCompile("/sched/latencies:seconds"),
				},
			),
		),
	); err != nil {
		return api, err
	}
	if err := api.registry.Register(
		collectors.NewProcessCollector(
			collectors.ProcessCollectorOpts{})); err != nil {
		return api, err
	}

	return api, nil
}
