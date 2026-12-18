// Пакет confighandler формирует конфигурационные настройки приложения
package confighandler

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/go-playground/validator/v10"
	"github.com/spf13/viper"

	"github.com/av-belyakov/placeholder_misp.bizone/internal/supportingfunctions"
)

// New — конструктор конфигурации для структуры ConfigYaml (см. cfgtype.go),
// заполняющий ConfigYaml из конфигурационных файлов
// config_dev.yml / config_test.yml / config_prod.yml.
func New(rootDir string) (*Config, error) {
	cfg := &Config{}

	var (
		validate *validator.Validate
		envList  map[string]string = map[string]string{
			"GO_PHMBZ_MAIN": "",

			// региональный объект
			"GO_PHMBZ_REGIONALOBJECT": "",

			// правила
			"GO_PHMBZ_RULES_DIR":  "",
			"GO_PHMBZ_RULES_FILE": "",

			// подключение к MISP
			"GO_PHMBZ_MHOST":     "",
			"GO_PHMBZ_MPORT":     "",
			"GO_PHMBZ_MAPITOKEN": "",

			// подключение к IRP
			"GO_PHMBZ_IRPHOST":     "",
			"GO_PHMBZ_IRPPORT":     "",
			"GO_PHMBZ_IRPAPITOKEN": "",

			// подключение к NATS
			"GO_PHMBZ_NHOST":          "",
			"GO_PHMBZ_NPORT":          "",
			"GO_PHMBZ_NCACHETTL":      "",
			"GO_PHMBZ_NSUBSCRIPTIONS": "",
			"GO_PHMBZ_NENRICHINGQUER": "",

			// подключение к Kafka
			"GO_PHMBZ_KHOST":          "",
			"GO_PHMBZ_KPORT":          "",
			"GO_PHMBZ_KGROUPID":       "",
			"GO_PHMBZ_KTOPICS":        "",
			"GO_PHMBZ_KCACHETTL":      "",
			"GO_PHMBZ_KSASLMECHANISM": "",
			"GO_PHMBZ_KSSLUSERNAME":   "",
			"GO_PHMBZ_KSSLCAFILE":     "",
			"GO_PHMBZ_KSSLCERTFILE":   "",
			"GO_PHMBZ_KSSLKEYFILE":    "",
			"GO_PHMBZ_KSSLPASSWORD":   "",
			"GO_PHMBZ_KSSLSERVERNAME": "",

			// доступ к БД, в которую будут записываться логи
			"GO_PHMBZ_DBWLOGHOST":        "",
			"GO_PHMBZ_DBWLOGPORT":        "",
			"GO_PHMBZ_DBWLOGNAME":        "",
			"GO_PHMBZ_DBWLOGUSER":        "",
			"GO_PHMBZ_DBWLOGPASSWD":      "",
			"GO_PHMBZ_DBWLOGSTORAGENAME": "",
		}
	)

	getFileName := func(sf, confPath string, lfs []fs.DirEntry) (string, error) {
		for _, v := range lfs {
			if v.Name() == sf && !v.IsDir() {
				return filepath.Join(confPath, v.Name()), nil
			}
		}

		return "", fmt.Errorf("file '%s' is not found", sf)
	}

	setCommonSettings := func(fn string) error {
		viper.SetConfigFile(fn)
		viper.SetConfigType("yml")
		if err := viper.ReadInConfig(); err != nil {
			return err
		}

		if ok := viper.IsSet("LOGGING"); ok {
			// UnmarshalKey, а не Unmarshal: Unmarshal передаёт в mapstructure всю
			// карту настроек, которая при WeaklyTypedInput поднимается в срез
			// одним пустым элементом, а не данные секции LOGGING
			if err := viper.GetViper().UnmarshalKey("LOGGING", &cfg.Logs); err != nil {
				return err
			}
		}

		if ok := viper.IsSet("ORGANIZATIONS"); ok {
			if err := viper.GetViper().UnmarshalKey("ORGANIZATIONS", &cfg.Orgs); err != nil {
				return err
			}
		}

		return nil
	}

	setSpecial := func(fn string) error {
		viper.SetConfigFile(fn)
		viper.SetConfigType("yml")
		if err := viper.ReadInConfig(); err != nil {
			return err
		}

		// общие сведения
		if viper.IsSet("COMMONINFO.regional_object") {
			cfg.CommonInfo.RegionalObject = viper.GetString("COMMONINFO.regional_object")
		}

		// правила обработки сообщений для MISP
		if viper.IsSet("RULES_PROC_MSG_FOR_MISP.directory") {
			cfg.RulesProcMsgForMisp.Directory = viper.GetString("RULES_PROC_MSG_FOR_MISP.directory")
		}
		if viper.IsSet("RULES_PROC_MSG_FOR_MISP.file") {
			cfg.RulesProcMsgForMisp.File = viper.GetString("RULES_PROC_MSG_FOR_MISP.file")
		}

		// файловая БД SQLite3
		if viper.IsSet("SQLITE3.path_file_db") {
			cfg.Sqlite3.PathFileDb = viper.GetString("SQLITE3.path_file_db")
		}

		// подключение к IRP
		if viper.IsSet("IRP.host") {
			cfg.Irp.Host = viper.GetString("IRP.host")
		}
		if viper.IsSet("IRP.port") {
			cfg.Irp.Port = viper.GetInt("IRP.port")
		}
		if viper.IsSet("IRP.connection_timeout") {
			cfg.Irp.ConnectionTimeout = viper.GetInt("IRP.connection_timeout")
		}

		// подключение к MISP
		if viper.IsSet("MISP.host") {
			cfg.Misp.Host = viper.GetString("MISP.host")
		}
		if viper.IsSet("MISP.port") {
			cfg.Misp.Port = viper.GetInt("MISP.port")
		}

		// подключение к NATS
		if viper.IsSet("NATS.host") {
			cfg.Nats.Host = viper.GetString("NATS.host")
		}
		if viper.IsSet("NATS.port") {
			cfg.Nats.Port = viper.GetInt("NATS.port")
		}
		if viper.IsSet("NATS.cache_ttl") {
			cfg.Nats.CacheTTL = viper.GetInt("NATS.cache_ttl")
		}
		if viper.IsSet("NATS.subscriptions") {
			cfg.Nats.Subscriptions = viper.GetStringMapString("NATS.subscriptions")
		}
		if viper.IsSet("NATS.enriching_queries") {
			cfg.Nats.EnrichingQueries = viper.GetStringMapString("NATS.enriching_queries")
		}

		// подключение к Kafka
		if viper.IsSet("KAFKA.host") {
			cfg.Kafka.Host = viper.GetString("KAFKA.host")
		}
		if viper.IsSet("KAFKA.port") {
			cfg.Kafka.Port = viper.GetInt("KAFKA.port")
		}
		if viper.IsSet("KAFKA.cache_ttl") {
			cfg.Kafka.CacheTTL = viper.GetInt("KAFKA.cache_ttl")
		}
		if viper.IsSet("KAFKA.group_id") {
			cfg.Kafka.GroupId = viper.GetString("KAFKA.group_id")
		}
		if viper.IsSet("KAFKA.client_id") {
			cfg.Kafka.ClientId = viper.GetString("KAFKA.client_id")
		}
		if viper.IsSet("KAFKA.topics") {
			cfg.Kafka.Topics = viper.GetStringMapString("KAFKA.topics")
		}
		if viper.IsSet("KAFKA.sasl_mechanism") {
			cfg.Kafka.SASLMechanism = viper.GetString("KAFKA.sasl_mechanism")
		}
		if viper.IsSet("KAFKA.ssl_username") {
			cfg.Kafka.SSLUsername = viper.GetString("KAFKA.ssl_username")
		}
		if viper.IsSet("KAFKA.ssl_ca_file") {
			cfg.Kafka.SSLCaFile = viper.GetString("KAFKA.ssl_ca_file")
		}
		if viper.IsSet("KAFKA.ssl_cert_file") {
			cfg.Kafka.SSLCertFile = viper.GetString("KAFKA.ssl_cert_file")
		}
		if viper.IsSet("KAFKA.ssl_key_file") {
			cfg.Kafka.SSLKeyFile = viper.GetString("KAFKA.ssl_key_file")
		}
		if viper.IsSet("KAFKA.ssl_server_name") {
			cfg.Kafka.SSLServerName = viper.GetString("KAFKA.ssl_server_name")
		}

		// доступ к БД, в которую будут записываться логи
		if viper.IsSet("DATABASEWRITELOG.host") {
			cfg.WriteLogDb.Host = viper.GetString("DATABASEWRITELOG.host")
		}
		if viper.IsSet("DATABASEWRITELOG.port") {
			cfg.WriteLogDb.Port = viper.GetInt("DATABASEWRITELOG.port")
		}
		if viper.IsSet("DATABASEWRITELOG.namedb") {
			cfg.WriteLogDb.NameDb = viper.GetString("DATABASEWRITELOG.namedb")
		}
		if viper.IsSet("DATABASEWRITELOG.user") {
			cfg.WriteLogDb.User = viper.GetString("DATABASEWRITELOG.user")
		}
		if viper.IsSet("DATABASEWRITELOG.storage_name_db") {
			cfg.WriteLogDb.StorageNameDb = viper.GetString("DATABASEWRITELOG.storage_name_db")
		}

		// настройки временного хранилища
		if viper.IsSet("TEMPORARYSTORAGE.storage_object_ttl") {
			cfg.TemporaryStorage.StorageObjectTTL = viper.GetInt("TEMPORARYSTORAGE.storage_object_ttl")
		}
		if viper.IsSet("TEMPORARYSTORAGE.storage_delay_to_send_object") {
			cfg.TemporaryStorage.StorageDelayToSendObject = viper.GetInt("TEMPORARYSTORAGE.storage_delay_to_send_object")
		}

		// сервис монитор
		if viper.IsSet("SERVICEMONITOR.enable") {
			cfg.ServiceMonitor.Enable = viper.GetBool("SERVICEMONITOR.enable")
		}
		if viper.IsSet("SERVICEMONITOR.host") {
			cfg.ServiceMonitor.Host = viper.GetString("SERVICEMONITOR.host")
		}
		if viper.IsSet("SERVICEMONITOR.port") {
			cfg.ServiceMonitor.Port = viper.GetInt("SERVICEMONITOR.port")
		}
		if viper.IsSet("SERVICEMONITOR.lables.env") {
			cfg.ServiceMonitor.Lables.Env = viper.GetString("SERVICEMONITOR.lables.env")
		}
		if viper.IsSet("SERVICEMONITOR.lables.service") {
			cfg.ServiceMonitor.Lables.Service = viper.GetString("SERVICEMONITOR.lables.service")
		}
		if viper.IsSet("SERVICEMONITOR.lables.cluster") {
			cfg.ServiceMonitor.Lables.Cluster = viper.GetString("SERVICEMONITOR.lables.cluster")
		}

		return nil
	}

	validate = validator.New(validator.WithRequiredStructEnabled())

	for v := range envList {
		if env, ok := os.LookupEnv(v); ok {
			envList[v] = env
		}
	}

	rootPath, err := supportingfunctions.GetPathRoot(rootDir)
	if err != nil {
		return cfg, err
	}

	confPath := filepath.Join(rootPath, "config")
	list, err := os.ReadDir(confPath)
	if err != nil {
		return cfg, err
	}

	fileNameCommon, err := getFileName("config.yml", confPath, list)
	if err != nil {
		return cfg, err
	}

	//читаем общий конфигурационный файл
	if err := setCommonSettings(fileNameCommon); err != nil {
		return cfg, err
	}

	var fn string
	switch envList["GO_PHMBZ_MAIN"] {
	case "development":
		fn, err = getFileName("config_dev.yml", confPath, list)
		if err != nil {
			return cfg, err
		}
	case "test":
		fn, err = getFileName("config_test.yml", confPath, list)
		if err != nil {
			return cfg, err
		}
	default:
		fn, err = getFileName("config_prod.yml", confPath, list)
		if err != nil {
			return cfg, err
		}
	}

	if err := setSpecial(fn); err != nil {
		return cfg, err
	}

	// общие сведения
	if envList["GO_PHMBZ_REGIONALOBJECT"] != "" {
		cfg.CommonInfo.RegionalObject = envList["GO_PHMBZ_REGIONALOBJECT"]
	}

	// расположение правил
	if envList["GO_PHMBZ_RULES_DIR"] != "" {
		cfg.RulesProcMsgForMisp.Directory = envList["GO_PHMBZ_RULES_DIR"]
	}
	if envList["GO_PHMBZ_RULES_FILE"] != "" {
		cfg.RulesProcMsgForMisp.File = envList["GO_PHMBZ_RULES_FILE"]
	}

	// подключение к IRP
	if envList["GO_PHMBZ_IRPHOST"] != "" {
		cfg.Irp.Host = envList["GO_PHMBZ_IRPHOST"]
	}
	if envList["GO_PHMBZ_IRPPORT"] != "" {
		if p, err := strconv.Atoi(envList["GO_PHMBZ_IRPPORT"]); err == nil {
			cfg.Irp.Port = p
		}
	}
	if envList["GO_PHMBZ_IRPAPITOKEN"] != "" {
		cfg.Irp.ApiToken = envList["GO_PHMBZ_IRPAPITOKEN"]
	}

	// подключение к MISP
	if envList["GO_PHMBZ_MHOST"] != "" {
		cfg.Misp.Host = envList["GO_PHMBZ_MHOST"]
	}
	if envList["GO_PHMBZ_MPORT"] != "" {
		if p, err := strconv.Atoi(envList["GO_PHMBZ_MPORT"]); err == nil {
			cfg.Misp.Port = p
		}
	}
	if envList["GO_PHMBZ_MAPITOKEN"] != "" {
		cfg.Misp.ApiToken = envList["GO_PHMBZ_MAPITOKEN"]
	}

	// подключение к NATS
	if envList["GO_PHMBZ_NHOST"] != "" {
		cfg.Nats.Host = envList["GO_PHMBZ_NHOST"]
	}
	if envList["GO_PHMBZ_NPORT"] != "" {
		if p, err := strconv.Atoi(envList["GO_PHMBZ_NPORT"]); err == nil {
			cfg.Nats.Port = p
		}
	}
	if envList["GO_PHMBZ_NCACHETTL"] != "" {
		if ttl, err := strconv.Atoi(envList["GO_PHMBZ_NCACHETTL"]); err == nil {
			cfg.Nats.CacheTTL = ttl
		}
	}
	if envList["GO_PHMBZ_NSUBSCRIPTIONS"] != "" {
		sublistener := envList["GO_PHMBZ_NSUBSCRIPTIONS"]
		if cfg.Nats.Subscriptions == nil {
			cfg.Nats.Subscriptions = map[string]string{}
		}
		if !strings.Contains(sublistener, ";") {
			if tmp := strings.Split(sublistener, ":"); len(tmp) == 2 {
				cfg.Nats.Subscriptions[tmp[0]] = tmp[1]
			}
		} else {
			for sl := range strings.SplitSeq(sublistener, ";") {
				if tmp := strings.Split(sl, ":"); len(tmp) == 2 {
					cfg.Nats.Subscriptions[tmp[0]] = tmp[1]
				}
			}
		}
	}
	if envList["GO_PHMBZ_NENRICHINGQUER"] != "" {
		reqlistener := envList["GO_PHMBZ_NENRICHINGQUER"]
		if cfg.Nats.EnrichingQueries == nil {
			cfg.Nats.EnrichingQueries = map[string]string{}
		}
		if !strings.Contains(reqlistener, ";") {
			if tmp := strings.Split(reqlistener, ":"); len(tmp) == 2 {
				cfg.Nats.EnrichingQueries[tmp[0]] = tmp[1]
			}
		} else {
			for sl := range strings.SplitSeq(reqlistener, ";") {
				if tmp := strings.Split(sl, ":"); len(tmp) == 2 {
					cfg.Nats.EnrichingQueries[tmp[0]] = tmp[1]
				}
			}
		}
	}

	// подключение к Kafka
	if envList["GO_PHMBZ_KHOST"] != "" {
		cfg.Kafka.Host = envList["GO_PHMBZ_KHOST"]
	}
	if envList["GO_PHMBZ_KPORT"] != "" {
		if p, err := strconv.Atoi(envList["GO_PHMBZ_KPORT"]); err == nil {
			cfg.Kafka.Port = p
		}
	}
	if envList["GO_PHMBZ_KCACHETTL"] != "" {
		if ttl, err := strconv.Atoi(envList["GO_PHMBZ_KCACHETTL"]); err == nil {
			cfg.Kafka.CacheTTL = ttl
		}
	}
	if envList["GO_PHMBZ_KGROUPID"] != "" {
		cfg.Kafka.GroupId = envList["GO_PHMBZ_KGROUPID"]
	}
	if envList["GO_PHMBZ_KTOPICS"] != "" {
		sublistener := envList["GO_PHMBZ_KTOPICS"]
		if cfg.Kafka.Topics == nil {
			cfg.Kafka.Topics = map[string]string{}
		}
		if !strings.Contains(sublistener, ";") {
			if tmp := strings.Split(sublistener, ":"); len(tmp) == 2 {
				cfg.Kafka.Topics[tmp[0]] = tmp[1]
			}
		} else {
			for sl := range strings.SplitSeq(sublistener, ";") {
				if tmp := strings.Split(sl, ":"); len(tmp) == 2 {
					cfg.Kafka.Topics[tmp[0]] = tmp[1]
				}
			}
		}
	}
	if envList["GO_PHMBZ_KSASLMECHANISM"] != "" {
		cfg.Kafka.SASLMechanism = envList["GO_PHMBZ_KSASLMECHANISM"]
	}
	if envList["GO_PHMBZ_KSSLUSERNAME"] != "" {
		cfg.Kafka.SSLUsername = envList["GO_PHMBZ_KSSLUSERNAME"]
	}
	if envList["GO_PHMBZ_KSSLCAFILE"] != "" {
		cfg.Kafka.SSLCaFile = envList["GO_PHMBZ_KSSLCAFILE"]
	}
	if envList["GO_PHMBZ_KSSLCERTFILE"] != "" {
		cfg.Kafka.SSLCertFile = envList["GO_PHMBZ_KSSLCERTFILE"]
	}
	if envList["GO_PHMBZ_KSSLKEYFILE"] != "" {
		cfg.Kafka.SSLKeyFile = envList["GO_PHMBZ_KSSLKEYFILE"]
	}
	if envList["GO_PHMBZ_KSSLPASSWORD"] != "" {
		cfg.Kafka.SSLPassword = envList["GO_PHMBZ_KSSLPASSWORD"]
	}
	if envList["GO_PHMBZ_KSSLSERVERNAME"] != "" {
		cfg.Kafka.SSLServerName = envList["GO_PHMBZ_KSSLSERVERNAME"]
	}

	// доступ к БД, в которую будут записываться логи
	if envList["GO_PHMBZ_DBWLOGHOST"] != "" {
		cfg.WriteLogDb.Host = envList["GO_PHMBZ_DBWLOGHOST"]
	}
	if envList["GO_PHMBZ_DBWLOGPORT"] != "" {
		if p, err := strconv.Atoi(envList["GO_PHMBZ_DBWLOGPORT"]); err == nil {
			cfg.WriteLogDb.Port = p
		}
	}
	if envList["GO_PHMBZ_DBWLOGNAME"] != "" {
		cfg.WriteLogDb.NameDb = envList["GO_PHMBZ_DBWLOGNAME"]
	}
	if envList["GO_PHMBZ_DBWLOGUSER"] != "" {
		cfg.WriteLogDb.User = envList["GO_PHMBZ_DBWLOGUSER"]
	}
	if envList["GO_PHMBZ_DBWLOGPASSWD"] != "" {
		cfg.WriteLogDb.Password = envList["GO_PHMBZ_DBWLOGPASSWD"]
	}
	if envList["GO_PHMBZ_DBWLOGSTORAGENAME"] != "" {
		cfg.WriteLogDb.StorageNameDb = envList["GO_PHMBZ_DBWLOGSTORAGENAME"]
	}

	// выполняем проверку заполненной структуры
	if err = validate.Struct(cfg); err != nil {
		return cfg, err
	}

	return cfg, nil
}
