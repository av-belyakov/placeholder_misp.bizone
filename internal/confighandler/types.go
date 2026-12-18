package confighandler

// Структуры описывают содержание конфигурационных файлов приложения
// (config_test.yml, config_dev.yml, config_prod.yml имеют одинаковую структуру).

// Config корневая структура конфигурационного файла
type Config struct {
	CommonInfo          CfgCommonInfo          `yaml:"COMMONINFO"`
	Logs                []*CfgLogSet           `yaml:"LOGGING"`
	Orgs                []CfgOrganization      `yaml:"ORGANIZATIONS"`
	RulesProcMsgForMisp CfgRulesProcMsgForMisp `yaml:"RULES_PROC_MSG_FOR_MISP"`
	Irp                 CfgIrp                 `yaml:"IRP"`
	Misp                CfgMisp                `yaml:"MISP"`
	Nats                CfgNats                `yaml:"NATS"`
	Kafka               CfgKafka               `yaml:"KAFKA"`
	Sqlite3             CfgSqlite3             `yaml:"SQLITE3"`
	WriteLogDb          CfgWriteLogDb          `yaml:"DATABASEWRITELOG"`
	ServiceMonitor      CfgServiceMonitor      `yaml:"SERVICEMONITOR"`
	TemporaryStorage    CfgTemporaryStorage    `yaml:"TEMPORARYSTORAGE"`
}

// CfgCommonInfo общие сведения (секция COMMONINFO)
type CfgCommonInfo struct {
	RegionalObject string `validate:"required" yaml:"regional_object"`
}

type CfgLogSet struct {
	MsgTypeName   string `validate:"oneof=error info warning" yaml:"msgTypeName"`
	PathDirectory string `validate:"required" yaml:"pathDirectory"`
	MaxFileSize   int    `validate:"min=1000" yaml:"maxFileSize"`
	WritingStdout bool   `validate:"required" yaml:"writingStdout"`
	WritingFile   bool   `validate:"required" yaml:"writingFile"`
	WritingDB     bool   `validate:"required" yaml:"writingDB"`
}

type CfgOrganization struct {
	OrgName    string `yaml:"orgName"`
	SourceName string `yaml:"sourceName"`
}

// CfgYamlRulesProcMsgForMisp настройки правил обработки сообщений для MISP (секция RULES_PROC_MSG_FOR_MISP)
type CfgRulesProcMsgForMisp struct {
	Directory string `validate:"required" yaml:"directory"`
	File      string `validate:"required" yaml:"file"`
}

// CfgSqlite3 настройки файловой БД SQLite3 (секция SQLITE3)
type CfgSqlite3 struct {
	PathFileDb string `validate:"required" yaml:"path_file_db"`
}

// CfgIrp настройки подключения к IRP (секция IRP)
type CfgIrp struct {
	ApiToken          string `validate:"required"`
	Host              string `validate:"required" yaml:"host"`
	Port              int    `validate:"required,gt=0,lte=65535" yaml:"port"`
	ConnectionTimeout int    `validate:"gt=1,lte=900" yaml:"connection_timeout"`
}

// CfgMisp настройки подключения к MISP (секция MISP)
type CfgMisp struct {
	ApiToken string `validate:"required"`
	Host     string `validate:"required" yaml:"host"`
	Port     int    `validate:"required,gt=0,lte=65535" yaml:"port"`
}

// CfgNats настройки подключения к брокеру сообщений NATS (секция NATS)
type CfgNats struct {
	Subscriptions    map[string]string `yaml:"subscriptions"`
	EnrichingQueries map[string]string `yaml:"enriching_queries"`
	Host             string            `validate:"required" yaml:"host"`
	Port             int               `validate:"gt=0,lte=65535" yaml:"port"`
	CacheTTL         int               `validate:"gt=1,lte=86400" yaml:"cache_ttl"`
}

// CfgKafka настройки подключения к брокеру сообщений Kafka (секция KAFKA)
type CfgKafka struct {
	Topics        map[string]string `yaml:"topics"`
	Host          string            `validate:"required" yaml:"host"`
	GroupId       string            `yaml:"group_id"`
	ClientId      string            `yaml:"client_id"`
	SASLMechanism string            `validate:"oneof=ANONYMOUS PLAIN SCRAM-SHA-256 SCRAM-SHA-512" yaml:"sasl_mechanism"`
	SSLUsername   string            `yaml:"ssl_username"`
	SSLCaFile     string            `yaml:"ssl_ca_file"`
	SSLCertFile   string            `yaml:"ssl_cert_file"`
	SSLKeyFile    string            `yaml:"ssl_key_file"`
	SSLServerName string            `yaml:"ssl_server_name"`
	SSLPassword   string
	Port          int `validate:"gt=0,lte=65535" yaml:"port"`
	CacheTTL      int `validate:"gt=1,lte=86400" yaml:"cache_ttl"`
}

// CfgWriteLogDb настройки БД для записи логов работы модуля (секция DATABASEWRITELOG)
type CfgWriteLogDb struct {
	User          string `yaml:"user"`
	NameDb        string `yaml:"namedb"`
	Password      string `validate:"required"`
	StorageNameDb string `yaml:"storage_name_db"`
	Host          string `yaml:"host"`
	Port          int    `validate:"gt=0,lte=65535" yaml:"port"`
}

// CfgServiceMonitor настройки сервисного монитора (секция SERVICEMONITOR)
type CfgServiceMonitor struct {
	Lables CfgServiceMonitorLables `yaml:"lables"`
	Host   string                  `yaml:"host"`
	Port   int                     `validate:"gt=0,lte=65535" yaml:"port"`
	Enable bool                    `yaml:"enable"`
}

type CfgTemporaryStorage struct {
	StorageObjectTTL         int `validate:"gte=10,lte=43200" yaml:"storage_object_ttl"`
	StorageDelayToSendObject int `validate:"gte=1,lte=600" yaml:"storage_delay_to_send_object"`
}

// CfgServiceMonitorLables метки сервисного монитора
type CfgServiceMonitorLables struct {
	Env     string `yaml:"env"`
	Service string `yaml:"service"`
	Cluster string `yaml:"cluster"`
}
