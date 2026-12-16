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

func New(rootDir string) (*Config, error) {
	cfg := &Config{}

	var (
		validate *validator.Validate
		envList  map[string]string = map[string]string{
			"GO_PHDOCBASEDBBZ_MAIN":           "",
			"GO_PHDOCBASEDBBZ_REGIONALOBJECT": "",

			// подключение к IRP
			"GO_PHDOCBASEDBBZ_IRPHOST":     "",
			"GO_PHDOCBASEDBBZ_IRPPORT":     "",
			"GO_PHDOCBASEDBBZ_IRPAPITOKEN": "",

			// подключение к NATS
			"GO_PHDOCBASEDBBZ_NHOST":          "",
			"GO_PHDOCBASEDBBZ_NPORT":          "",
			"GO_PHDOCBASEDBBZ_NCACHETTL":      "",
			"GO_PHDOCBASEDBBZ_NSUBSCRIPTIONS": "",
			"GO_PHDOCBASEDBBZ_NENRICHINGQUER": "",

			// подключение к Kafka
			"GO_PHDOCBASEDBBZ_KHOST":          "",
			"GO_PHDOCBASEDBBZ_KPORT":          "",
			"GO_PHDOCBASEDBBZ_KGROUPID":       "",
			"GO_PHDOCBASEDBBZ_KTOPICS":        "",
			"GO_PHDOCBASEDBBZ_KCACHETTL":      "",
			"GO_PHDOCBASEDBBZ_KAUTHTYPE":      "",
			"GO_PHDOCBASEDBBZ_KSASLMECHANISM": "",
			"GO_PHDOCBASEDBBZ_KSSLUSERNAME":   "",
			"GO_PHDOCBASEDBBZ_KSSLPASSWORD":   "",
			"GO_PHDOCBASEDBBZ_KSSLCAFILE":     "",
			"GO_PHDOCBASEDBBZ_KSSLCERTFILE":   "",
			"GO_PHDOCBASEDBBZ_KSSLKEYFILE":    "",
			"GO_PHDOCBASEDBBZ_KSSLSERVERNAME": "",

			// настройки доступа к БД в которую будут записыватся полученные объекты
			"GO_PHDOCBASEDBBZ_DBSTORAGEHOST":   "",
			"GO_PHDOCBASEDBBZ_DBSTORAGEPORT":   "",
			"GO_PHDOCBASEDBBZ_DBSTORAGENAME":   "",
			"GO_PHDOCBASEDBBZ_DBSTORAGEUSER":   "",
			"GO_PHDOCBASEDBBZ_DBSTORAGEPASSWD": "",
			"GO_PHDOCBASEDBBZ_DBSTORAGETABLES": "",

			// настройки доступа к БД в которую будут записыватся логи
			"GO_PHDOCBASEDBBZ_DBWLOGHOST":        "",
			"GO_PHDOCBASEDBBZ_DBWLOGPORT":        "",
			"GO_PHDOCBASEDBBZ_DBWLOGNAME":        "",
			"GO_PHDOCBASEDBBZ_DBWLOGUSER":        "",
			"GO_PHDOCBASEDBBZ_DBWLOGPASSWD":      "",
			"GO_PHDOCBASEDBBZ_DBWLOGSTORAGENAME": "",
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

		ls := Logs{}
		if ok := viper.IsSet("LOGGING"); ok {
			if err := viper.GetViper().Unmarshal(&ls); err != nil {
				return err
			}

			cfg.Common.Logs = ls.Logging
		}

		return nil
	}

	setSpecial := func(fn string) error {
		viper.SetConfigFile(fn)
		viper.SetConfigType("yml")
		if err := viper.ReadInConfig(); err != nil {
			return err
		}

		// настройка наименования регионального объекта
		if viper.IsSet("COMMONINFO.regional_object") {
			cfg.Common.RegionalObject = viper.GetString("COMMONINFO.regional_object")
		}

		// настройки для модуля подключения к IRP
		if viper.IsSet("IRP.host") {
			cfg.IRP.Host = viper.GetString("IRP.host")
		}
		if viper.IsSet("IRP.port") {
			cfg.IRP.Port = viper.GetInt("IRP.port")
		}
		if viper.IsSet("IRP.connection_timeout") {
			cfg.IRP.ConnectionTimeout = viper.GetInt("IRP.connection_timeout")
		}

		// настройки для модуля подключения к NATS
		if viper.IsSet("NATS.host") {
			cfg.NATS.Host = viper.GetString("NATS.host")
		}
		if viper.IsSet("NATS.port") {
			cfg.NATS.Port = viper.GetInt("NATS.port")
		}
		if viper.IsSet("NATS.cache_ttl") {
			cfg.NATS.CacheTTL = viper.GetInt("NATS.cache_ttl")
		}
		if viper.IsSet("NATS.subscriptions") {
			cfg.NATS.Subscriptions = viper.GetStringMapString("NATS.subscriptions")
		}
		if viper.IsSet("NATS.enriching_queries") {
			cfg.NATS.EnrichingQueries = viper.GetStringMapString("NATS.enriching_queries")
		}

		// настройки для модуля подключения к Kafka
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

		// настройки доступа к БД в которую будет записыватся основная информация
		if viper.IsSet("DATABASESTORAGE.host") {
			cfg.StorageDB.Host = viper.GetString("DATABASESTORAGE.host")
		}
		if viper.IsSet("DATABASESTORAGE.port") {
			cfg.StorageDB.Port = viper.GetInt("DATABASESTORAGE.port")
		}
		if viper.IsSet("DATABASESTORAGE.user") {
			cfg.StorageDB.User = viper.GetString("DATABASESTORAGE.user")
		}
		if viper.IsSet("DATABASESTORAGE.namedb") {
			cfg.StorageDB.NameDB = viper.GetString("DATABASESTORAGE.namedb")
		}
		if viper.IsSet("DATABASESTORAGE.storage_name_db") {
			cfg.StorageDB.Storage = viper.GetStringMapString("DATABASESTORAGE.storage_name_db")
		}

		// настройки доступа к БД в которую будут записыватся логи
		if viper.IsSet("DATABASEWRITELOG.host") {
			cfg.LogDB.Host = viper.GetString("DATABASEWRITELOG.host")
		}
		if viper.IsSet("DATABASEWRITELOG.port") {
			cfg.LogDB.Port = viper.GetInt("DATABASEWRITELOG.port")
		}
		if viper.IsSet("DATABASEWRITELOG.user") {
			cfg.LogDB.User = viper.GetString("DATABASEWRITELOG.user")
		}
		if viper.IsSet("DATABASEWRITELOG.namedb") {
			cfg.LogDB.NameDB = viper.GetString("DATABASEWRITELOG.namedb")
		}
		if viper.IsSet("DATABASEWRITELOG.storage_name_db") {
			cfg.LogDB.StorageNameDB = viper.GetString("DATABASEWRITELOG.storage_name_db")
		}

		// настройки для сервис монитор сервера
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

		// настройки временного хранилища
		if viper.IsSet("TEMPORARYSTORAGE.storage_object_ttl") {
			cfg.TemporaryStorage.StorageObjectTTL = viper.GetInt("TEMPORARYSTORAGE.storage_object_ttl")
		}
		if viper.IsSet("TEMPORARYSTORAGE.storage_delay_to_send_object") {
			cfg.TemporaryStorage.StorageDelayToSendObject = viper.GetInt("TEMPORARYSTORAGE.storage_delay_to_send_object")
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

	// читаем общий конфигурационный файл
	if err := setCommonSettings(fileNameCommon); err != nil {
		return cfg, err
	}

	var fn string
	switch envList["GO_PHDOCBASEDBBZ_MAIN"] {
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

	// настройка наименования регионального объекта
	if envList["GO_PHDOCBASEDBBZ_REGIONALOBJECT"] != "" {
		cfg.Common.RegionalObject = envList["GO_PHDOCBASEDBBZ_REGIONALOBJECT"]
	}

	// настройки для модуля подключения к IRP
	if envList["GO_PHDOCBASEDBBZ_IRPAPITOKEN"] != "" {
		cfg.IRP.ApiToken = envList["GO_PHDOCBASEDBBZ_IRPAPITOKEN"]
	}
	if envList["GO_PHDOCBASEDBBZ_IRPHOST"] != "" {
		cfg.IRP.Host = envList["GO_PHDOCBASEDBBZ_IRPHOST"]
	}
	if envList["GO_PHDOCBASEDBBZ_IRPPORT"] != "" {
		if p, err := strconv.Atoi(envList["GO_PHDOCBASEDBBZ_IRPPORT"]); err == nil {
			cfg.IRP.Port = p
		}
	}

	// настройки для модуля подключения к NATS
	if envList["GO_PHDOCBASEDBBZ_NHOST"] != "" {
		cfg.NATS.Host = envList["GO_PHDOCBASEDBBZ_NHOST"]
	}
	if envList["GO_PHDOCBASEDBBZ_NPORT"] != "" {
		if p, err := strconv.Atoi(envList["GO_PHDOCBASEDBBZ_NPORT"]); err == nil {
			cfg.NATS.Port = p
		}
	}
	if envList["GO_PHDOCBASEDBBZ_NCACHETTL"] != "" {
		if ttl, err := strconv.Atoi(envList["GO_PHDOCBASEDBBZ_NCACHETTL"]); err == nil {
			cfg.NATS.CacheTTL = ttl
		}
	}
	if envList["GO_PHDOCBASEDBBZ_NSUBSCRIPTIONS"] != "" {
		sublistener := envList["GO_PHDOCBASEDBBZ_NSUBSCRIPTIONS"]
		if !strings.Contains(sublistener, ";") {
			if tmp := strings.Split(sublistener, ":"); len(tmp) == 2 {
				cfg.NATS.Subscriptions[tmp[0]] = tmp[1]
			}
		} else {
			for sl := range strings.SplitSeq(sublistener, ";") {
				if tmp := strings.Split(sl, ":"); len(tmp) == 2 {
					cfg.NATS.Subscriptions[tmp[0]] = tmp[1]
				}
			}
		}
	}
	if envList["GO_PHDOCBASEDBBZ_NENRICHINGQUER"] != "" {
		reqlistener := envList["GO_PHDOCBASEDBBZ_NENRICHINGQUER"]
		if !strings.Contains(reqlistener, ";") {
			if tmp := strings.Split(reqlistener, ":"); len(tmp) == 2 {
				cfg.NATS.EnrichingQueries[tmp[0]] = tmp[1]
			}
		} else {
			for sl := range strings.SplitSeq(reqlistener, ";") {
				if tmp := strings.Split(sl, ":"); len(tmp) == 2 {
					cfg.NATS.EnrichingQueries[tmp[0]] = tmp[1]
				}
			}
		}
	}

	// настройки для модуля подключения к Kafka
	if envList["GO_PHDOCBASEDBBZ_KHOST"] != "" {
		cfg.Kafka.Host = envList["GO_PHDOCBASEDBBZ_KHOST"]
	}
	if envList["GO_PHDOCBASEDBBZ_KPORT"] != "" {
		if p, err := strconv.Atoi(envList["GO_PHDOCBASEDBBZ_KPORT"]); err == nil {
			cfg.Kafka.Port = p
		}
	}
	if envList["GO_PHDOCBASEDBBZ_KCACHETTL"] != "" {
		if ttl, err := strconv.Atoi(envList["GO_PHDOCBASEDBBZ_KCACHETTL"]); err == nil {
			cfg.Kafka.CacheTTL = ttl
		}
	}
	if envList["GO_PHDOCBASEDBBZ_KGROUPID"] != "" {
		cfg.Kafka.GroupId = envList["GO_PHDOCBASEDBBZ_KGROUPID"]
	}
	if envList["GO_PHDOCBASEDBBZ_KTOPICS"] != "" {
		sublistener := envList["GO_PHDOCBASEDBBZ_KTOPICS"]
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
	if envList["GO_PHDOCBASEDBBZ_KSASLMECHANISM"] != "" {
		cfg.Kafka.SASLMechanism = envList["GO_PHDOCBASEDBBZ_KSASLMECHANISM"]
	}
	if envList["GO_PHDOCBASEDBBZ_KSSLUSERNAME"] != "" {
		cfg.Kafka.SSLUsername = envList["GO_PHDOCBASEDBBZ_KSSLUSERNAME"]
	}
	if envList["GO_PHDOCBASEDBBZ_KSSLPASSWORD"] != "" {
		cfg.Kafka.SSLPassword = envList["GO_PHDOCBASEDBBZ_KSSLPASSWORD"]
	}
	if envList["GO_PHDOCBASEDBBZ_KSSLCAFILE"] != "" {
		cfg.Kafka.SSLCaFile = envList["GO_PHDOCBASEDBBZ_KSSLCAFILE"]
	}
	if envList["GO_PHDOCBASEDBBZ_KSSLCERTFILE"] != "" {
		cfg.Kafka.SSLCertFile = envList["GO_PHDOCBASEDBBZ_KSSLCERTFILE"]
	}
	if envList["GO_PHDOCBASEDBBZ_KSSLKEYFILE"] != "" {
		cfg.Kafka.SSLKeyFile = envList["GO_PHDOCBASEDBBZ_KSSLKEYFILE"]
	}
	if envList["GO_PHDOCBASEDBBZ_KSSLSERVERNAME"] != "" {
		cfg.Kafka.SSLServerName = envList["GO_PHDOCBASEDBBZ_KSSLSERVERNAME"]
	}
	if envList["GO_PHDOCBASEDBBZ_KGROUPID"] != "" {
		cfg.Kafka.GroupId = envList["GO_PHDOCBASEDBBZ_KGROUPID"]
	}

	// настройки доступа к БД в которую будет добавлятся информация по alert и case
	if envList["GO_PHDOCBASEDBBZ_DBSTORAGEHOST"] != "" {
		cfg.StorageDB.Host = envList["GO_PHDOCBASEDBBZ_DBSTORAGEHOST"]
	}
	if envList["GO_PHDOCBASEDBBZ_DBSTORAGEPORT"] != "" {
		if p, err := strconv.Atoi(envList["GO_PHDOCBASEDBBZ_DBSTORAGEPORT"]); err == nil {
			cfg.StorageDB.Port = p
		}
	}
	if envList["GO_PHDOCBASEDBBZ_DBSTORAGENAME"] != "" {
		cfg.StorageDB.NameDB = envList["GO_PHDOCBASEDBBZ_DBSTORAGENAME"]
	}
	if envList["GO_PHDOCBASEDBBZ_DBSTORAGEUSER"] != "" {
		cfg.StorageDB.User = envList["GO_PHDOCBASEDBBZ_DBSTORAGEUSER"]
	}
	if envList["GO_PHDOCBASEDBBZ_DBSTORAGEPASSWD"] != "" {
		cfg.StorageDB.Passwd = envList["GO_PHDOCBASEDBBZ_DBSTORAGEPASSWD"]
	}
	if envList["GO_PHDOCBASEDBBZ_DBSTORAGETABLES"] != "" {
		sublistener := envList["GO_PHDOCBASEDBBZ_DBSTORAGETABLES"]
		if !strings.Contains(sublistener, ";") {
			if tmp := strings.Split(sublistener, ":"); len(tmp) == 2 {
				cfg.StorageDB.Storage[tmp[0]] = tmp[1]
			}
		} else {
			for sl := range strings.SplitSeq(sublistener, ";") {
				if tmp := strings.Split(sl, ":"); len(tmp) == 2 {
					cfg.StorageDB.Storage[tmp[0]] = tmp[1]
				}
			}
		}
	}

	// настройки доступа к БД в которую будут записыватся логи
	if envList["GO_PHDOCBASEDBBZ_DBWLOGHOST"] != "" {
		cfg.LogDB.Host = envList["GO_PHDOCBASEDBBZ_DBWLOGHOST"]
	}
	if envList["GO_PHDOCBASEDBBZ_DBWLOGPORT"] != "" {
		if p, err := strconv.Atoi(envList["GO_PHDOCBASEDBBZ_DBWLOGPORT"]); err == nil {
			cfg.LogDB.Port = p
		}
	}
	if envList["GO_PHDOCBASEDBBZ_DBWLOGNAME"] != "" {
		cfg.LogDB.NameDB = envList["GO_PHDOCBASEDBBZ_DBWLOGNAME"]
	}
	if envList["GO_PHDOCBASEDBBZ_DBWLOGUSER"] != "" {
		cfg.LogDB.User = envList["GO_PHDOCBASEDBBZ_DBWLOGUSER"]
	}
	if envList["GO_PHDOCBASEDBBZ_DBWLOGPASSWD"] != "" {
		cfg.LogDB.Passwd = envList["GO_PHDOCBASEDBBZ_DBWLOGPASSWD"]
	}
	if envList["GO_PHDOCBASEDBBZ_DBWLOGSTORAGENAME"] != "" {
		cfg.LogDB.StorageNameDB = envList["GO_PHDOCBASEDBBZ_DBWLOGSTORAGENAME"]
	}

	// выполняем проверку заполненой структуры
	if err = validate.Struct(cfg); err != nil {
		return cfg, err
	}

	return cfg, nil
}
