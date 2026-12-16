package dicontainer

import (
	"context"
	"log"
	"os"

	"github.com/av-belyakov/simplelogger/v2"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/confighandler"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/databasestorageapi"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/elasticsearchapi"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/irpapi"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/kafkaapi"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/logginghandler"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/natsapi"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/prometheusapi"
	"github.com/av-belyakov/placeholder_doc-basedb_bi.zone/internal/supportingfunctions"
)

// Configer чтения конфигурационного файла
func (d *DiContainer) Configer() Configer {
	if d.configer == nil {
		rootPath, err := supportingfunctions.GetPathRoot(d.rootDir)
		if err != nil {
			log.Fatalf("it is impossible to form root path (%s)", err.Error())
		}

		cfg, err := confighandler.New(rootPath)
		if err != nil {
			log.Fatal("module 'confighandler', reading the configuration file ", err)
		}

		d.configer = cfg
	}

	return d.configer
}

// SimpleLogger простое логирование с помощью стороннего пакета
func (d *DiContainer) SimpleLogger(ctx context.Context) SimpleLogger {
	if d.simpleLogger == nil {
		listLog := make([]simplelogger.OptionsManager, 0, len(d.Configer().GetListLogs()))
		for _, v := range d.Configer().GetListLogs() {
			listLog = append(listLog, v)
		}

		opts := simplelogger.CreateOptions(listLog...)
		simpleLogger, err := simplelogger.NewSimpleLogger(ctx, d.rootDir, opts)
		if err != nil {
			log.Fatal("module 'simplelogger' ", err)
		}

		d.simpleLogger = simpleLogger

		//подключение логирования в БД
		simpleLogger.SetDataBaseInteraction(d.DbLogger())
	}

	return d.simpleLogger
}

// Logger основное логирование
func (d *DiContainer) Logger(ctx context.Context) Logger {
	if d.logger == nil {
		logger := logginghandler.New(d.SimpleLogger(ctx))
		logger.Start(ctx)

		d.logger = logger
	}

	return d.logger
}

// DbLogger запись логов в БД
func (d *DiContainer) DbLogger() DbLogger {
	if d.dbLogger == nil {
		var nameRegionalObject = "gcm"
		if os.Getenv("GO_PHMISP_MAIN") == "development" {
			nameRegionalObject = "gcm-test"
		}

		conn, err := elasticsearchapi.New(elasticsearchapi.Settings{
			Port:               d.Configer().GetLogDB().Port,
			Host:               d.Configer().GetLogDB().Host,
			User:               d.Configer().GetLogDB().User,
			Passwd:             d.Configer().GetLogDB().Passwd,
			IndexDB:            d.Configer().GetLogDB().StorageNameDB,
			NameRegionalObject: nameRegionalObject,
		})
		if err != nil {
			log.Fatal("module 'elasticsearchapi' ", err)
		}

		d.dbLogger = conn
	}

	return d.dbLogger
}

// DbConnecter подключение к основной БД
func (d *DiContainer) DbConnecter(ctx context.Context) DBConnecter {
	if d.dbConnecter == nil {
		api, err := databasestorageapi.New(
			d.Logger(ctx),
			databasestorageapi.WithHost(d.Configer().GetStorageDB().Host),
			databasestorageapi.WithPort(d.Configer().GetStorageDB().Port),
			databasestorageapi.WithNameDB(d.Configer().GetStorageDB().NameDB),
			databasestorageapi.WithUser(d.Configer().GetStorageDB().User),
			databasestorageapi.WithPasswd(d.Configer().GetStorageDB().Passwd),
			databasestorageapi.WithStorage(d.Configer().GetStorageDB().Storage),
			databasestorageapi.WithMaxGetDocumentSize(15))
		if err != nil {
			log.Fatal("initialization module 'db' ", err)
		}

		if err := api.Start(ctx, d.prometheusConnecter.GetRegisterer()); err != nil {
			log.Fatal("start module 'db' ", err)
		}

		d.dbConnecter = api
	}

	return d.dbConnecter
}

// NatsConnecter подключение к NATS
func (d *DiContainer) NatsConnecter(ctx context.Context) NatsConnecter {
	if d.natsConnecter == nil {
		api, err := natsapi.New(
			d.Logger(ctx),
			natsapi.WithHost(d.Configer().GetNATS().Host),
			natsapi.WithPort(d.Configer().GetNATS().Port),
			natsapi.WithCacheTTL(d.Configer().GetNATS().CacheTTL),
			natsapi.WithRequests(d.Configer().GetNATS().EnrichingQueries),
			natsapi.WithSubscriptions(d.Configer().GetNATS().Subscriptions),
			natsapi.WithNameRegionalObject(d.Configer().GetCommon().RegionalObject),
		)
		if err != nil {
			log.Fatal("initialization module 'natsapi' ", err)
		}

		if err = api.Start(ctx); err != nil {
			log.Fatal("start module 'natsapi' ", err)
		}

		d.natsConnecter = api
	}

	return d.natsConnecter
}

// KafkaConnecter подключение к Kafka
func (d *DiContainer) KafkaConnecter(ctx context.Context) KafkaConnecter {
	if d.kafkaConnecter == nil {
		api, err := kafkaapi.New(
			d.Logger(ctx),
			kafkaapi.WithHost(d.Configer().GetKafka().Host),
			kafkaapi.WithPort(d.Configer().GetKafka().Port),
			kafkaapi.WithCacheTTL(d.Configer().GetKafka().CacheTTL),
			kafkaapi.WithClientId(d.Configer().GetKafka().ClientId),
			kafkaapi.WithGroupId(d.Configer().GetKafka().GroupId),
			kafkaapi.WithSASLMechanism(d.Configer().GetKafka().SASLMechanism),
			kafkaapi.WithSSLUserName(d.Configer().GetKafka().SSLUsername),
			kafkaapi.WithSSLPassword(d.Configer().GetKafka().SSLPassword),
			kafkaapi.WithSSLCeFile(d.Configer().GetKafka().SSLCaFile),
			kafkaapi.WithSSLCertFile(d.Configer().GetKafka().SSLCertFile),
			kafkaapi.WithSSLKeyFile(d.Configer().GetKafka().SSLKeyFile),
			kafkaapi.WithSSLServerName(d.Configer().GetKafka().SSLServerName),
			kafkaapi.WithTopicsSubscription(d.Configer().GetKafka().Topics),
			kafkaapi.WithNameRegionalObject(d.Configer().GetCommon().RegionalObject),
		)
		if err != nil {
			log.Fatal("initialization module 'kafkaapi' ", err)
		}

		if err = api.StartConsumer(ctx, d.prometheusConnecter.GetRegisterer()); err != nil {
			log.Fatal("start module 'kafkaapi' ", err)
		}

		d.kafkaConnecter = api
	}

	return d.kafkaConnecter
}

// IRPConnecter получение доступа к IRP
func (d *DiContainer) IRPConnecter() IRPConnecter {
	if d.irpConnecter == nil {
		api, err := irpapi.New(
			d.prometheusConnecter.GetRegisterer(),
			irpapi.WithAPIKey(d.Configer().GetIRP().ApiToken),
			irpapi.WithHost(d.Configer().GetIRP().Host),
			irpapi.WithPort(d.Configer().GetIRP().Port),
			irpapi.WithConnectionTimeout(d.Configer().GetIRP().ConnectionTimeout),
		)
		if err != nil {
			log.Fatal("initialization module 'irpapi' ", err)
		}

		d.irpConnecter = api
	}

	return d.irpConnecter
}

// PrometheusConnecter инициализация модуля взаимодействия с Prometheus
func (d *DiContainer) PrometheusConnecter() PrometheusConnecter {
	if d.prometheusConnecter == nil {
		// константные (неизменяемые) метки Prometheus, которые «приклеиваются» ко всем метрикам, созданным через обёрнутый регистратор
		// разделияют метрики разных сервисов/окружений, даже если они живут в одном процессе (например, sidecar, мультитенантный сервис
		// или несколько клиентов ES в одном бинарнике)
		// без них два клиента будут создавать метрики с одинаковыми именами, при этом второй клиент будет падать с ошибкой -
		// - 'duplicate metrics collector registration'
		labels := prometheus.Labels{
			"cluster": d.Configer().GetServiceMonitor().Lables.Cluster, // имя кластера ES, можно видеть нагрузку на каждый отдельно
			"service": d.Configer().GetServiceMonitor().Lables.Service, // имя сервиса
			"env":     d.Configer().GetServiceMonitor().Lables.Env,     // окружение (prod, dev, test)
		}

		api, err := prometheusapi.New(labels)
		if err != nil {
			log.Fatal("initialization module 'prometheusapi' ", err)
		}

		d.prometheusConnecter = api
	}

	return d.prometheusConnecter
}
