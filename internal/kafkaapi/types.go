package kafkaapi

import (
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/segmentio/kafka-go"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/interfaces"
)

// kafkaApiModule настройки для API Kafka
type kafkaApiModule struct {
	topics       map[string]string
	settings     kafkaApiSettings
	logger       interfaces.Logger
	metrics      metrics
	consumer     *kafka.Reader
	stopOnce     sync.Once
	wg           sync.WaitGroup
	chFromModule chan SettingsChanOutput
	chToModule   chan SettingsChanInput
}

type kafkaApiSettings struct {
	nameRegionalObject string
	command            string
	groupId            string
	clientId           string
	saslMechanism      string
	sslUsername        string
	sslPassword        string
	sslCeFile          string
	sslCertFile        string
	sslKeyFile         string
	sslServerName      string
	host               string
	port               int
	cachettl           int
}

// KafkaApiOptions функциональные опции
type KafkaApiOptions func(*kafkaApiModule) error

// SettingsChanOutput канал вывода данных из модуля
type SettingsChanOutput struct {
	Data        []byte
	TaskId      string
	SubjectType string
}

// SettingsChanInput канал для приема данных в модуль
type SettingsChanInput struct {
	Data    []byte
	Command string
	TaskId  string
	CaseId  string
	RootId  string
}

type metrics struct {
	// потребление: счётчики из Reader.Stats()
	fetches    prometheus.Counter //+
	messages   prometheus.Counter //+
	bytes      prometheus.Counter //+
	errors     prometheus.Counter //+
	timeouts   prometheus.Counter //+
	rebalances prometheus.Counter //+

	// потребление: тайминги из Reader.Stats()
	dialTimeAvg *prometheus.GaugeVec //+
	readTimeAvg *prometheus.GaugeVec //+

	// потребление: состояние reader'а
	readerOffset *prometheus.GaugeVec //+
	readerLag    *prometheus.GaugeVec //+

	// лаг по партициям (из kafka.Client.ReadLag)
	partitionHighWatermark *prometheus.GaugeVec //  ?
	partitionCommitted     *prometheus.GaugeVec //  ?
	consumerLag            *prometheus.GaugeVec //  ?

	// обработка сообщений
	messagesConsumed   *prometheus.CounterVec //+
	consumedBytes      *prometheus.CounterVec //+
	consumeErrors      prometheus.Counter     //+
	processingDuration prometheus.Histogram   //+

	// продюсер
	messagesProduced *prometheus.CounterVec //  ?
	produceDuration  prometheus.Histogram   //  ?
	produceErrors    prometheus.Counter     //  ?
}
