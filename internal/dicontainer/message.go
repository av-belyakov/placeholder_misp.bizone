package dicontainer

import (
	"context"
	"log"
	"os"

	"github.com/av-belyakov/simplelogger/v2"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/av-belyakov/placeholder_misp.bizone/constants"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/confighandler"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/elasticsearchapi"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/irpapi"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/kafkaapi"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/logginghandler"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/mispapi"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/natsapi"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/prometheusapi"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/ruleshandler"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/supportingfunctions"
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
		listLog := make([]simplelogger.OptionsManager, 0, len(d.Configer().Get().Logs))
		for _, v := range d.Configer().Get().Logs {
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
			Port:               d.Configer().Get().WriteLogDb.Port,
			Host:               d.Configer().Get().WriteLogDb.Host,
			User:               d.Configer().Get().WriteLogDb.User,
			Passwd:             d.Configer().Get().WriteLogDb.Password,
			IndexDB:            d.Configer().Get().WriteLogDb.StorageNameDb,
			NameRegionalObject: nameRegionalObject,
		})
		if err != nil {
			log.Fatal("module 'elasticsearchapi' ", err)
		}

		d.dbLogger = conn
	}

	return d.dbLogger
}

// NatsConnecter подключение к NATS
func (d *DiContainer) NatsConnecter(ctx context.Context) NatsConnecter {
	if d.natsConnecter == nil {
		api, err := natsapi.New(
			d.Logger(ctx),
			natsapi.WithHost(d.Configer().Get().Nats.Host),
			natsapi.WithPort(d.Configer().Get().Nats.Port),
			natsapi.WithCacheTTL(d.Configer().Get().Nats.CacheTTL),
			natsapi.WithRequests(d.Configer().Get().Nats.EnrichingQueries),
			natsapi.WithSubscriptions(d.Configer().Get().Nats.Subscriptions),
			natsapi.WithNameRegionalObject(d.Configer().Get().CommonInfo.RegionalObject),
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
			kafkaapi.WithHost(d.Configer().Get().Kafka.Host),
			kafkaapi.WithPort(d.Configer().Get().Kafka.Port),
			kafkaapi.WithCacheTTL(d.Configer().Get().Kafka.CacheTTL),
			kafkaapi.WithClientId(d.Configer().Get().Kafka.ClientId),
			kafkaapi.WithGroupId(d.Configer().Get().Kafka.GroupId),
			kafkaapi.WithSASLMechanism(d.Configer().Get().Kafka.SASLMechanism),
			kafkaapi.WithSSLUserName(d.Configer().Get().Kafka.SSLUsername),
			kafkaapi.WithSSLPassword(d.Configer().Get().Kafka.SSLPassword),
			kafkaapi.WithSSLCeFile(d.Configer().Get().Kafka.SSLCaFile),
			kafkaapi.WithSSLCertFile(d.Configer().Get().Kafka.SSLCertFile),
			kafkaapi.WithSSLKeyFile(d.Configer().Get().Kafka.SSLKeyFile),
			kafkaapi.WithSSLServerName(d.Configer().Get().Kafka.SSLServerName),
			kafkaapi.WithTopicsSubscription(d.Configer().Get().Kafka.Topics),
			kafkaapi.WithNameRegionalObject(d.Configer().Get().CommonInfo.RegionalObject),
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
func (d *DiContainer) IrpConnecter() IrpConnecter {
	if d.irpConnecter == nil {
		api, err := irpapi.New(
			d.prometheusConnecter.GetRegisterer(),
			irpapi.WithAPIKey(d.Configer().Get().Irp.ApiToken),
			irpapi.WithHost(d.Configer().Get().Irp.Host),
			irpapi.WithPort(d.Configer().Get().Irp.Port),
			irpapi.WithConnectionTimeout(d.Configer().Get().Irp.ConnectionTimeout),
		)
		if err != nil {
			log.Fatal("initialization module 'irpapi' ", err)
		}

		d.irpConnecter = api
	}

	return d.irpConnecter
}

// MispConnecter подключение к MISP
func (d *DiContainer) MispConnecter(ctx context.Context) MispConnecter {
	if d.mispConnecter == nil {
		apiMisp, err := mispapi.NewModuleMISP(d.Configer().Get().Misp.Host, d.Configer().Get().Misp.ApiToken, d.Configer().Get().Orgs, d.Logger(ctx))
		if err != nil {
			log.Fatalln("error initialization module 'mispapi':", err)
		}

		if err = apiMisp.Start(ctx); err != nil {
			log.Fatal("error start module 'natsapi':", err)
		}

		d.mispConnecter = apiMisp
	}

	return d.mispConnecter
}

// RulesHandler обработчик правил
func (d *DiContainer) Rules(ctx context.Context) RulesHandler {
	if d.rules == nil {
		dir := d.Configer().Get().RulesProcMsgForMisp.Directory
		file := d.Configer().Get().RulesProcMsgForMisp.File

		listRules, warnings, err := ruleshandler.NewListRule(constants.Root_Dir, dir, file)
		if err != nil {
			log.Fatal("error module 'ruleshandler':", err)
		}

		// проверяем наличие правил Pass или Passany которые являются обязательными, а также отсутсвие
		// логических ошибок в файле с правилами
		msgWarning, err := ruleshandler.CheckListRule(listRules, warnings)
		if err != nil {
			log.Fatal("error module 'ruleshandler':", err)
		}

		if msgWarning != "" {
			d.SimpleLogger(ctx).Write("warning", msgWarning)
		}

		d.rules = listRules
	}

	return d.rules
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
