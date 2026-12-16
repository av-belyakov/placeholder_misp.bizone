// Модуль для взаимодействия с API IRP
package irpapi

import (
	"errors"
	"net"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// New настраивает модуль взаимодействия с API IRP
func New(reg prometheus.Registerer, opts ...options) (*IrpApi, error) {
	baseTransport := &http.Transport{
		MaxIdleConns:          10,              //число открытых TCP-соединений, которые в данный момент не используются
		IdleConnTimeout:       1 * time.Second, //время, через которое закрываются такие неактивные соединения
		MaxIdleConnsPerHost:   10,              //число неактивных TCP-соединений, которые допускается устанавливать на один хост
		ResponseHeaderTimeout: 2 * time.Second, //время в течении которого сервер ожидает получение ответа после записи заголовка запроса
		DialContext: (&net.Dialer{
			Timeout: 3 * time.Second,
			//KeepAlive: 1 * time.Second,
		}).DialContext,
	}

	api := &IrpApi{
		settings: ApiSettings{
			connectionTimeout: 10,
		},
	}

	for _, opt := range opts {
		if err := opt(api); err != nil {
			return api, err
		}
	}

	api.client = &http.Client{
		Timeout:   time.Duration(api.settings.connectionTimeout) * time.Second,
		Transport: newEsTransportWrapper(baseTransport, newEsMetrics(reg)),
	}

	return api, nil
}

func newEsTransportWrapper(rt http.RoundTripper, metrics *metrics) http.RoundTripper {
	if rt == nil {
		rt = http.DefaultTransport
	}

	tt := &transport{
		base:    rt,
		metrics: *metrics,
	}

	return tt
}

func newEsMetrics(reg prometheus.Registerer) *metrics {
	mFactory := promauto.With(reg)
	metrics := metrics{
		requestsTotal: mFactory.NewCounterVec(
			prometheus.CounterOpts{
				Name: "http_client_requests_total",
				Help: "Общее количество исходящих HTTP-запросов",
			},
			[]string{"host", "method", "code"},
		),
		requestDuration: mFactory.NewHistogramVec(
			prometheus.HistogramOpts{
				Name:    "http_client_request_duration_seconds",
				Help:    "Продолжительность исходящих HTTP-запросов",
				Buckets: prometheus.DefBuckets, // 0.005 ... 10
			},
			[]string{"host", "method"},
		),
		requestsInFlight: mFactory.NewGaugeVec(
			prometheus.GaugeOpts{
				Name: "http_client_requests_in_flight",
				Help: "Количество исходящих HTTP-запросов, выполняемых в данный момент",
			},
			[]string{"host"},
		),
	}

	return &metrics
}

// WithAPIKey идентификатор-ключ для API
func WithAPIKey(v string) options {
	return func(th *IrpApi) error {
		if v == "" {
			return errors.New("the value of 'apiKey' cannot be empty")
		}

		th.settings.apiKey = v

		return nil
	}
}

// WithHost имя или ip адрес хоста API
func WithHost(v string) options {
	return func(th *IrpApi) error {
		if v == "" {
			return errors.New("the value of 'host' cannot be empty")
		}

		th.settings.host = v

		return nil
	}
}

// WithPort сетевой порт API
func WithPort(v int) options {
	return func(th *IrpApi) error {
		if v <= 0 || v > 65535 {
			return errors.New("an incorrect network port value was received")
		}

		th.settings.port = v

		return nil
	}
}

// WithConnectionTimeout время ожидания до разрыва сетевого соединения с API IRP
// в секундах в диапазоне от 1 секунды до 900 (15 минут)
func WithConnectionTimeout(v int) options {
	return func(th *IrpApi) error {
		if v <= 0 || v > 900 {
			return errors.New("an incorrect network port value was received")
		}

		th.settings.connectionTimeout = v

		return nil
	}
}
