package irpapi

import (
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

// RoundTrip реализует интерфейс http.RoundTripper
func (t *transport) RoundTrip(req *http.Request) (*http.Response, error) {
	host := req.URL.Host
	labels := prometheus.Labels{"host": host, "method": req.Method}

	t.metrics.requestsInFlight.WithLabelValues(host).Inc()
	defer t.metrics.requestsInFlight.WithLabelValues(host).Dec()

	start := time.Now()
	resp, err := t.base.RoundTrip(req)
	t.metrics.requestDuration.With(labels).Observe(time.Since(start).Seconds())

	// если запрос упал (ошибка сети, таймаут) — пишем код "error"
	code := "error"
	if err == nil {
		code = resp.Status[:3] // первый токен Status — это код, например "200 OK"
	}

	t.metrics.requestsTotal.WithLabelValues(host, req.Method, code).Inc()

	return resp, err
}
