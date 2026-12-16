package kafkaapi

import (
	"cmp"
	"context"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"log"
	"maps"
	"os"
	"strings"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/segmentio/kafka-go"
	"github.com/segmentio/kafka-go/sasl/plain"
	"github.com/segmentio/kafka-go/sasl/scram"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/constants"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/supportingfunctions"
)

// StartConsumer инициализирует новый модуль-потребитель Kafka,
// при инициализации возращается канал для взаимодействия с модулем, все запросы к модулю выполняются через него
func (api *kafkaApiModule) StartConsumer(ctx context.Context, reg prometheus.Registerer) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}

	api.metrics = *newMetrics(reg)

	var topics []string
	mapTopics := maps.Values(api.topics)
	for topic := range mapTopics {
		topics = append(topics, topic)
	}

	dialer := &kafka.Dialer{
		//ClientID: fmt.Sprintf("test-group-%s", uuid.New().String()), // изменение ClientID на произвольный к сожалению не стимулирует kafka отправлять сообщения повторно
		ClientID:  cmp.Or(api.settings.clientId, "placeholder-doc-basedb-bizone"),
		Timeout:   10 * time.Second,
		DualStack: true, // использовать или IPv4 или IPv6
	}

	if strings.ToUpper(api.settings.saslMechanism) != "ANONYMOUS" {
		tlsCfg, err := api.createTLSConfig()
		if err != nil {
			return err
		}

		dialer.TLS = tlsCfg
	}

	switch strings.ToUpper(api.settings.saslMechanism) {
	case "PLAIN":
		dialer.SASLMechanism = plain.Mechanism{
			Username: api.settings.sslUsername,
			Password: api.settings.sslPassword,
		}

	case "SCRAM-SHA-256", "SCRAM-SHA-512":
		mechanism, err := scram.Mechanism(scram.SHA512, api.settings.sslUsername, api.settings.sslPassword)
		if err != nil {
			return err
		}

		dialer.SASLMechanism = mechanism
	}

	kafkaReaderCfg := kafka.ReaderConfig{
		Brokers: []string{fmt.Sprintf("%s:%d", api.settings.host, api.settings.port)},
		// параметр 'StartOffset' не работает, для тестов лучше менять GroupId на произвольный
		GroupID:     api.settings.groupId,
		GroupTopics: topics,
		Dialer:      dialer,
		// ниже параметр только для тестов, он сообщает Kafka что потребитель готов принимать
		// все данные повторно, с самого начала
		//StartOffset: kafka.FirstOffset,

		// инициализация записи логов соединения, лучше использовать только для отладки
		//Logger: kafka.LoggerFunc(func(msg string, a ...any) {
		//	api.logger.Send("info", fmt.Sprintf(msg, a...))
		//}), // logFunc запись информационных логов
		//ErrorLogger: kafka.LoggerFunc(func(msg string, a ...any) {
		//	api.logger.Send("error", fmt.Sprintf(msg, a...))
		//}), // logFuncErr запись логов ош
	}

	if err := kafkaReaderCfg.Validate(); err != nil {
		return err
	}

	api.consumer = kafka.NewReader(kafkaReaderCfg)

	api.wg.Add(1)
	// обработчик подписок
	go api.topicsHandler(ctx)

	api.wg.Add(1)
	// сборщик метрик
	go api.metricsLoop(ctx)

	api.logger.Send("info", fmt.Sprintf("start kafka consumer clientId '%s', groupId '%s'", dialer.ClientID, kafkaReaderCfg.GroupID))

	return nil
}

func (api *kafkaApiModule) StopConsumer(ctx context.Context) error {
	var err error

	api.stopOnce.Do(func() {
		log.Printf("%vkafka consumer stopped%v\n", constants.Ansi_Dark_Red, constants.Ansi_Reset)

		done := make(chan struct{})
		go func() {
			api.wg.Wait()
			close(done)
		}()

		if api.consumer != nil {
			if err := api.consumer.Close(); err != nil {
				err = fmt.Errorf("consumer Kafka closure error: %w", supportingfunctions.CustomError(err))
			}
		}

		select {
		case <-done:
			log.Println("kafka consumer was successfully stopped")

		case <-ctx.Done():
			err = ctx.Err()

		}

		close(api.chFromModule)
	})

	return err
}

// GetChannelFromModule канал для приёма данных из модуля
func (api *kafkaApiModule) GetChannelFromModule() <-chan SettingsChanOutput {
	return api.chFromModule
}

// GetChannelToModule канал для передачи данных в модуль
func (api *kafkaApiModule) GetChannelToModule() chan<- SettingsChanInput {
	return api.chToModule
}

// GetConsumer потребитель для kafka
func (api *kafkaApiModule) GetConsumer() *kafka.Reader {
	return api.consumer
}

// GetTopics топики Kafka
func (api *kafkaApiModule) GetTopics() map[string]string {
	return api.topics
}

// createTLSConfig создает TLS конфигурацию
func (api *kafkaApiModule) createTLSConfig() (*tls.Config, error) {
	cfg := &tls.Config{
		MinVersion:         tls.VersionTLS13,
		ServerName:         api.settings.sslServerName,
		InsecureSkipVerify: true,
	}

	if api.settings.sslCeFile != "" {
		caCert, err := os.ReadFile(api.settings.sslCertFile)
		if err != nil {
			return cfg, fmt.Errorf("reading CA: %w", err)
		}

		caCertPool := x509.NewCertPool()
		if !caCertPool.AppendCertsFromPEM(caCert) {
			return cfg, fmt.Errorf("parsing CA")
		}

		cfg.RootCAs = caCertPool
	}

	if api.settings.sslCertFile != "" && api.settings.sslKeyFile != "" {
		cert, err := tls.LoadX509KeyPair(api.settings.sslCertFile, api.settings.sslKeyFile)
		if err != nil {
			return nil, fmt.Errorf("failed to load client certificate: %w", supportingfunctions.CustomError(err))
		}

		cfg.Certificates = []tls.Certificate{cert}
	}

	return cfg, nil
}

// metricsLoop сборка метрик
func (api *kafkaApiModule) metricsLoop(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer func() {
		ticker.Stop()
		api.wg.Done()
	}()

	for {
		select {
		case <-ctx.Done():
			return

		case <-ticker.C:
			api.updateStats() // r.Stats() — без ctx
			//api.updateLag(ctx) // client.ReadLag — с ctx
		}
	}
}

func (api *kafkaApiModule) updateStats() {
	s := api.consumer.Stats()

	// счётчики — дельты, поэтому Add
	api.metrics.fetches.Add(float64(s.Fetches))
	api.metrics.messages.Add(float64(s.Messages))
	api.metrics.bytes.Add(float64(s.Bytes))
	api.metrics.errors.Add(float64(s.Errors))
	api.metrics.timeouts.Add(float64(s.Timeouts))
	api.metrics.rebalances.Add(float64(s.Rebalances))

	// тайминги — как gauge по агрегатам
	api.metrics.dialTimeAvg.WithLabelValues(s.Topic).Set(s.DialTime.Avg.Seconds())
	api.metrics.readTimeAvg.WithLabelValues(s.Topic).Set(s.ReadTime.Avg.Seconds())

	// состояние reader'а
	api.metrics.readerOffset.WithLabelValues(s.Topic).Set(float64(s.Offset))
	api.metrics.readerLag.WithLabelValues(s.Topic).Set(float64(s.Lag))
}

/*
func (api *kafkaApiModule) updateLag(ctx context.Context) {
	// 1. High watermark: last offset каждой партиции
	offs, err := api.consumer.ListOffsets(ctx, &kafka.ListOffsetsRequest{
		Addr: kafka.TCP(lr.brokers...),
		Topics: map[string][]kafka.OffsetRequest{
			topic: {kafka.LastOffsetOf(0), kafka.LastOffsetOf(1)}, // подставьте свои партиции
		},
	})
	if err != nil {
		log.Printf("list offsets: %v", err)
		return
	}

	// 2. Committed offsets группы
	fetch, err := lr.client.OffsetFetch(ctx, &kafka.OffsetFetchRequest{
		Addr:    kafka.TCP(lr.brokers...),
		GroupID: lr.groupID,
		Topics:  map[string][]int{topic: {0, 1}}, // пустой map — все партиции группы
	})
	if err != nil {
		log.Printf("offset fetch: %v", err)
		return
	}

	// 3. Складываем в метрики
	for _, po := range offs.Topics[topic] {
		if po.Error != nil {
			continue
		}
		p := strconv.Itoa(po.Partition)
		metrics.PartitionHighWatermark.
			WithLabelValues(topic, p).
			Set(float64(po.Last))
	}

	for _, fp := range fetch.Topics[topic] {
		if fp.Error != nil {
			continue
		}
		p := strconv.Itoa(fp.Partition)
		metrics.PartitionCommitted.
			WithLabelValues(topic, p, lr.groupID).
			Set(float64(fp.CommittedOffset))

		// лаг считаем только если high watermark по этой партиции известен
		if po := findPartition(offs.Topics[topic], fp.Partition); po != nil {
			metrics.ConsumerLag.
				WithLabelValues(topic, p, lr.groupID).
				Set(float64(po.Last - fp.CommittedOffset))
		}
	}
}

func findPartition(list []kafka.PartitionOffsets, id int) *kafka.PartitionOffsets {
	for i := range list {
		if list[i].Partition == id {
			return &list[i]
		}
	}
	return nil
}
*/
