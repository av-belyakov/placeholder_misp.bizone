package kafkaapi

import (
	"errors"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"

	"github.com/av-belyakov/placeholder_misp.bizone/interfaces"
)

// New настраивает модуль взаимодействия с API Kafka
func New(logger interfaces.Logger, opts ...KafkaApiOptions) (*kafkaApiModule, error) {
	api := &kafkaApiModule{

		logger: logger,
		settings: kafkaApiSettings{
			cachettl: 15,
		},
		chFromModule: make(chan SettingsChanOutput),
		chToModule:   make(chan SettingsChanInput),
	}

	for _, opt := range opts {
		if err := opt(api); err != nil {
			return api, err
		}
	}

	return api, nil
}

func newMetrics(reg prometheus.Registerer) *metrics {
	mFactory := promauto.With(reg)
	metrics := metrics{
		// ---------- потребление: счётчики из Reader.Stats() ----------
		fetches: mFactory.NewCounter(prometheus.CounterOpts{
			Name: "reader_fetches_total",
			Help: "Количество запросов на выборку, выполненных потребителем",
		}),
		messages: mFactory.NewCounter(prometheus.CounterOpts{
			Name: "reader_messages_total",
			Help: "Количество прочитанных сообщений",
		}),
		bytes: mFactory.NewCounter(prometheus.CounterOpts{
			Name: "reader_bytes_total",
			Help: "Количество прочитанных байт",
		}),
		errors: mFactory.NewCounter(prometheus.CounterOpts{
			Name: "reader_errors_total",
			Help: "Количество ошибок, с которыми столкнулся потребитель",
		}),
		timeouts: mFactory.NewCounter(prometheus.CounterOpts{
			Name: "reader_timeouts_total",
			Help: "Количество тайм-аутов чтения",
		}),
		rebalances: mFactory.NewCounter(prometheus.CounterOpts{
			Name: "reader_rebalances_total",
			Help: "Количество перебалансировок по группам потребителей",
		}),
		// ---------- потребление: тайминги из Reader.Stats() ----------
		dialTimeAvg: mFactory.NewGaugeVec(prometheus.GaugeOpts{
			Name: "reader_dial_seconds_avg",
			Help: "Среднее ежедневное время",
		}, []string{"topic"}),
		readTimeAvg: mFactory.NewGaugeVec(prometheus.GaugeOpts{
			Name: "reader_read_seconds_avg",
			Help: "Среднее время считывания",
		}, []string{"topic"}),
		// ---------- потребление: состояние reader'а ----------
		readerOffset: mFactory.NewGaugeVec(prometheus.GaugeOpts{
			Name: "reader_offset",
			Help: "Текущее смещение считывателя",
		}, []string{"topic"}),
		readerLag: mFactory.NewGaugeVec(prometheus.GaugeOpts{
			Name: "reader_lag",
			Help: "Задержка чтения (обновляется в фоновом режиме в зависимости от интервала задержки чтения)",
		}, []string{"topic"}),
		// ---------- обработка сообщений ----------
		messagesConsumed: mFactory.NewCounterVec(prometheus.CounterOpts{
			Name: "consumer_messages_total",
			Help: "Общее количество использованных сообщений",
		}, []string{"topic", "partition"}),
		consumedBytes: mFactory.NewCounterVec(prometheus.CounterOpts{
			Name: "consumer_bytes_total",
			Help: "Общее количество полученных байт",
		}, []string{"topic"}),

		consumeErrors: mFactory.NewCounter(prometheus.CounterOpts{
			Name: "consumer_errors_total",
			Help: "Количество ошибок потребителя/обработки",
		}),
		processingDuration: mFactory.NewHistogram(prometheus.HistogramOpts{
			Name:    "consumer_processing_seconds",
			Help:    "Время обработки сообщения",
			Buckets: prometheus.ExponentialBuckets(0.001, 2, 10),
		}),
		// ???????? ---------- лаг по партициям (из kafka.Client.ReadLag) ---------- ????????
		/*partitionHighWatermark: mFactory.NewGaugeVec(prometheus.GaugeOpts{
			Name: "partition_highwatermark",
			Help: "Last offset available on the broker",
		}, []string{"topic", "partition"}),
		partitionCommitted: mFactory.NewGaugeVec(prometheus.GaugeOpts{
			Name: "partition_committed_offset",
			Help: "Last committed offset of the consumer group",
		}, []string{"topic", "partition", "group"}),
		consumerLag: mFactory.NewGaugeVec(prometheus.GaugeOpts{
			Name: "consumer_lag",
			Help: "Consumer lag per partition",
		}, []string{"topic", "partition", "group"}),
		// ???????? ---------- продюсер ---------- ????????
		messagesProduced: mFactory.NewCounterVec(prometheus.CounterOpts{
			Name: "producer_messages_total",
			Help: "Total messages produced",
		}, []string{"topic"}),
		produceDuration: mFactory.NewHistogram(prometheus.HistogramOpts{
			Name:    "producer_write_seconds",
			Help:    "Time to send a batch/message",
			Buckets: prometheus.ExponentialBuckets(0.001, 2, 10),
		}),
		produceErrors: mFactory.NewCounter(prometheus.CounterOpts{
			Name: "producer_errors_total",
			Help: "Producer write errors",
		}),*/
	}

	return &metrics
}

// WithHost имя или ip адрес хоста API
func WithHost(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		if v == "" {
			return errors.New("the value of 'host' cannot be empty")
		}

		api.settings.host = v

		return nil
	}
}

// WithPort порт API
func WithPort(v int) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		if v <= 0 || v > 65535 {
			return errors.New("an incorrect network port value was received")
		}

		api.settings.port = v

		return nil
	}
}

// WithCacheTTL время жизни для кэша хранящего функции-обработчики запросов к модулю
func WithCacheTTL(v int) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		if v <= 10 || v > 86400 {
			return errors.New("the lifetime of a cache entry should be between 10 and 86400 seconds")
		}

		api.settings.cachettl = v

		return nil
	}
}

// WithNameRegionalObject наименование которое будет отображатся в статистике
func WithNameRegionalObject(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.nameRegionalObject = v

		return nil
	}
}

// WithGroupId GroupId потребителя Kafka
func WithGroupId(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.groupId = v

		return nil
	}
}

// WithClientId имя потребителя Kafka
func WithClientId(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.clientId = v

		return nil
	}
}

// WithTopicsSubscription 'слушатель' разных топиков
func WithTopicsSubscription(v map[string]string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		if len(v) == 0 {
			return errors.New("the value of 'topics' cannot be empty")
		}

		api.topics = v

		return nil
	}
}

// WithSASLMechanism SASL механизм передачи секретов
func WithSASLMechanism(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.saslMechanism = v

		return nil
	}
}

// WithSSLUserName имя клиента
func WithSSLUserName(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.sslUsername = v

		return nil
	}
}

// WithSSLPassword пароль для доступа к Kafka
func WithSSLPassword(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.sslPassword = v

		return nil
	}
}

// WithSSLCeFile файл ca.crt или truststore.jks хранилище набора корневых центров сертификации, которые клиенты используют при проверке сертификатов сервера
func WithSSLCeFile(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.sslCeFile = v

		return nil
	}
}

// WithSSLCertFile открытый сертификат клиента
func WithSSLCertFile(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.sslCertFile = v

		return nil
	}
}

// WithSSLKeyFile закрытый ключ для сертификата клиента
func WithSSLKeyFile(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.sslKeyFile = v

		return nil
	}
}

// WithSSLServerName имя сервера kafka указанное в сертификате клиента
func WithSSLServerName(v string) KafkaApiOptions {
	return func(api *kafkaApiModule) error {
		api.settings.sslServerName = v

		return nil
	}
}
