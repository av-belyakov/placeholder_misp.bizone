package confighandler

// Структуры описывают содержание конфигурационных файлов приложения
// (config_test.yml, config_dev.yml, config_prod.yml имеют одинаковую структуру).

// ConfigYaml корневая структура конфигурационного файла
type ConfigYaml struct {
	CommonInfo          CfgYamlCommonInfo          `yaml:"COMMONINFO"`
	Logs                []CfgLogSet                `yaml:"LOGGING"`
	Orgs                []CfgOrganization          `yaml:"ORGANIZATIONS"`
	RulesProcMsgForMisp CfgYamlRulesProcMsgForMisp `yaml:"RULES_PROC_MSG_FOR_MISP"`
	Sqlite3             CfgYamlSqlite3             `yaml:"SQLITE3"`
	Irp                 CfgYamlIrp                 `yaml:"IRP"`
	Misp                CfgYamlMisp                `yaml:"MISP"`
	Nats                CfgYamlNats                `yaml:"NATS"`
	Kafka               CfgYamlKafka               `yaml:"KAFKA"`
	WriteLogDb          CfgYamlWriteLogDb          `yaml:"DATABASEWRITELOG"`
	ServiceMonitor      CfgYamlServiceMonitor      `yaml:"SERVICEMONITOR"`
}

// CfgYamlCommonInfo общие сведения (секция COMMONINFO)
type CfgYamlCommonInfo struct {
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
type CfgYamlRulesProcMsgForMisp struct {
	Directory string `validate:"required" yaml:"directory"`
	File      string `validate:"required" yaml:"file"`
}

// CfgYamlSqlite3 настройки файловой БД SQLite3 (секция SQLITE3)
type CfgYamlSqlite3 struct {
	PathFileDb string `validate:"required" yaml:"path_file_db"`
}

// CfgYamlIrp настройки подключения к IRP (секция IRP)
type CfgYamlIrp struct {
	Host              string `validate:"required" yaml:"host"`
	Port              int    `validate:"required,gt=0,lte=65535" yaml:"port"`
	ApiToken          string `validate:"required" yaml:"api_token"`
	ConnectionTimeout int    `validate:"gt=1,lte=900" yaml:"connection_timeout"`
}

// CfgYamlMisp настройки подключения к MISP (секция MISP)
type CfgYamlMisp struct {
	Host string `validate:"required" yaml:"host"`
}

// CfgYamlNats настройки подключения к брокеру сообщений NATS (секция NATS)
type CfgYamlNats struct {
	Host             string            `validate:"required" yaml:"host"`
	Port             int               `validate:"gt=0,lte=65535" yaml:"port"`
	CacheTTL         int               `validate:"gt=1,lte=86400" yaml:"cache_ttl"`
	Subscriptions    map[string]string `yaml:"subscriptions"`
	EnrichingQueries map[string]string `yaml:"enriching_queries"`
}

// CfgYamlKafka настройки подключения к брокеру сообщений Kafka (секция KAFKA)
type CfgYamlKafka struct {
	Host          string            `validate:"required" yaml:"host"`
	Port          int               `validate:"gt=0,lte=65535" yaml:"port"`
	CacheTTL      int               `validate:"gt=1,lte=86400" yaml:"cache_ttl"`
	GroupId       string            `yaml:"group_id"`
	ClientId      string            `yaml:"client_id"`
	Topics        map[string]string `yaml:"topics"`
	SASLMechanism string            `validate:"oneof=ANONYMOUS PLAIN SCRAM-SHA-256 SCRAM-SHA-512" yaml:"sasl_mechanism"`
	SSLUsername   string            `yaml:"ssl_username"`
	SSLCaFile     string            `yaml:"ssl_ca_file"`
	SSLCertFile   string            `yaml:"ssl_cert_file"`
	SSLKeyFile    string            `yaml:"ssl_key_file"`
	SSLServerName string            `yaml:"ssl_server_name"`
}

// CfgYamlWriteLogDb настройки БД для записи логов работы модуля (секция DATABASEWRITELOG)
type CfgYamlWriteLogDb struct {
	Host          string `yaml:"host"`
	Port          int    `validate:"gt=0,lte=65535" yaml:"port"`
	User          string `yaml:"user"`
	NameDb        string `yaml:"namedb"`
	StorageNameDb string `yaml:"storage_name_db"`
}

// CfgYamlServiceMonitor настройки сервисного монитора (секция SERVICEMONITOR)
type CfgYamlServiceMonitor struct {
	Enable bool                        `yaml:"enable"`
	Host   string                      `yaml:"host"`
	Port   int                         `validate:"gt=0,lte=65535" yaml:"port"`
	Lables CfgYamlServiceMonitorLables `yaml:"lables"`
}

// CfgYamlServiceMonitorLables метки сервисного монитора
type CfgYamlServiceMonitorLables struct {
	Env     string `yaml:"env"`
	Service string `yaml:"service"`
	Cluster string `yaml:"cluster"`
}
