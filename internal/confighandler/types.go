package confighandler

type Config struct {
	Common           Common
	IRP              CfgIRP
	NATS             CfgNats
	Kafka            CfgKafka
	LogDB            CfgWriteLogDB
	StorageDB        CfgStorageDB
	ServiceMonitor   CfgServiceMonitor
	TemporaryStorage CfgTemporaryStorage
}

type Common struct {
	RegionalObject string
	Logs           []*LogSet
}

type Logs struct {
	Logging []*LogSet
}

type LogSet struct {
	MsgTypeName   string `validate:"oneof=error info warning" yaml:"msgTypeName"`
	PathDirectory string `validate:"required" yaml:"pathDirectory"`
	MaxFileSize   int    `validate:"min=1000" yaml:"maxFileSize"`
	WritingStdout bool   `validate:"required" yaml:"writingStdout"`
	WritingFile   bool   `validate:"required" yaml:"writingFile"`
	WritingDB     bool   `validate:"required" yaml:"writingDB"`
}

type EventType struct {
	EventType  string    `validate:"required" yaml:"eventType"`
	ZabbixKey  string    `validate:"required" yaml:"zabbixKey"`
	Handshake  Handshake `yaml:"handshake"`
	IsTransmit bool      `yaml:"isTransmit"`
}

type Handshake struct {
	Message      string `validate:"required" yaml:"message"`
	TimeInterval int    `yaml:"timeInterval"`
}

type CfgIRP struct {
	ApiToken          string `validate:"required" yaml:"api_token"`
	Host              string `validate:"required" yaml:"host"`
	Port              int    `validate:"required,gt=0,lte=65535" yaml:"port"`
	ConnectionTimeout int    `validate:"gt=1,lte=900" yaml:"connection_timeout"`
}

type CfgNats struct {
	EnrichingQueries map[string]string `yaml:"enriching_queries"`
	Subscriptions    map[string]string `yaml:"subscriptions"`
	Host             string            `validate:"required" yaml:"host"`
	Port             int               `validate:"gt=0,lte=65535" yaml:"port"`
	CacheTTL         int               `validate:"gt=1,lte=86400" yaml:"cache_ttl"`
}

type CfgKafka struct {
	GroupId       string            `yaml:"group_id"`
	ClientId      string            `yaml:"client_id"`
	Topics        map[string]string `yaml:"topics"`
	SASLMechanism string            `validate:"oneof=ANONYMOUS PLAIN SCRAM-SHA-256 SCRAM-SHA-512"`
	SSLUsername   string            `yaml:"ssl_username"`
	SSLPassword   string            `yaml:"ssl_password"`
	SSLCaFile     string            `yaml:"ssl_ca_file"`
	SSLCertFile   string            `yaml:"ssl_cert_file"`
	SSLKeyFile    string            `yaml:"ssl_key_file"`
	SSLServerName string            `yaml:"ssl_server_name"`
	Host          string            `validate:"required" yaml:"host"`
	Port          int               `validate:"gt=0,lte=65535" yaml:"port"`
	CacheTTL      int               `validate:"gt=1,lte=86400" yaml:"cache_ttl"`
}

type CfgStorageDB struct {
	Storage map[string]string `yaml:"storage_name_db"`
	Host    string            `yaml:"host"`
	User    string            `yaml:"user"`
	Passwd  string            `yaml:"passwd"`
	NameDB  string            `yaml:"namedb"`
	Port    int               `validate:"gt=0,lte=65535" yaml:"port"`
}

type CfgWriteLogDB struct {
	Host          string `yaml:"host"`
	User          string `yaml:"user"`
	Passwd        string `yaml:"passwd"`
	NameDB        string `yaml:"namedb"`
	StorageNameDB string `yaml:"storage_name_db"`
	Port          int    `validate:"gt=0,lte=65535" yaml:"port"`
}

type CfgServiceMonitor struct {
	Host   string                  `yaml:"host"`
	Port   int                     `validate:"gt=0,lte=65535" yaml:"port"`
	Enable bool                    `yaml:"enabled"`
	Lables CfgServiceMonitorLables `yaml:"lables"`
}

type CfgServiceMonitorLables struct {
	Env     string `yaml:"env"`
	Service string `yaml:"service"`
	Cluster string `yaml:"cluster"`
}

type CfgTemporaryStorage struct {
	StorageObjectTTL         int `validate:"gte=10,lte=43200" yaml:"storage_object_ttl"`
	StorageDelayToSendObject int `validate:"gte=1,lte=600" yaml:"storage_delay_to_send_object"`
}
