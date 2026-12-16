package confighandler

import "errors"

func (c *Config) Get() Config {
	return *c
}

// GetCommon общие настройки
func (c *Config) GetCommon() Common {
	return c.Common
}

// GetIRP настройки доступа к IRP
func (c *Config) GetIRP() CfgIRP {
	return c.IRP
}

// GetNATS настройки брокера сообщений NATS
func (c *Config) GetNATS() CfgNats {
	return c.NATS
}

// GetKafka настройки для брокера сообщений Kafka
func (c *Config) GetKafka() CfgKafka {
	return c.Kafka
}

// GetStorageDB настройки для БД отвечающей за хранение данных
func (c *Config) GetStorageDB() CfgStorageDB {
	return c.StorageDB
}

// GetTemporaryStorage настройки для временного хранилища
func (c *Config) GetTemporaryStorage() CfgTemporaryStorage {
	return c.TemporaryStorage
}

// GetLogDB настройки для БД обеспечивающей логирование данных
func (c *Config) GetLogDB() CfgWriteLogDB {
	return c.LogDB
}

// GetListLogs список типов логирования (error, info и т.д.)
func (c *Config) GetListLogs() []*LogSet {
	return c.Common.Logs
}

// GetServiceMonitor настройки сервисного монитора
func (cfg *Config) GetServiceMonitor() CfgServiceMonitor {
	return cfg.ServiceMonitor
}

// SetNameMessageType наименование типа логирования
func (l *LogSet) SetNameMessageType(v string) error {
	if v == "" {
		return errors.New("the value 'MsgTypeName' must not be empty")
	}

	return nil
}

// SetMaxLogFileSize максимальный размер файла для логирования
func (l *LogSet) SetMaxLogFileSize(v int) error {
	if v < 1000 {
		return errors.New("the value 'MaxFileSize' must not be less than 1000")
	}

	return nil
}

// SetPathDirectory путь к директории логирования
func (l *LogSet) SetPathDirectory(v string) error {
	if v == "" {
		return errors.New("the value 'PathDirectory' must not be empty")
	}

	return nil
}

// SetWritingStdout запись логов на вывод stdout
func (l *LogSet) SetWritingStdout(v bool) {
	l.WritingStdout = v
}

// SetWritingFile запись логов в файл
func (l *LogSet) SetWritingFile(v bool) {
	l.WritingFile = v
}

// SetWritingDB запись логов  в БД
func (l *LogSet) SetWritingDB(v bool) {
	l.WritingDB = v
}

// GetNameMessageType наименование тпа логирования
func (l *LogSet) GetNameMessageType() string {
	return l.MsgTypeName
}

// GetMaxLogFileSize максимальный размер файла для логирования
func (l *LogSet) GetMaxLogFileSize() int {
	return l.MaxFileSize
}

// GetPathDirectory путь к директории логирования
func (l *LogSet) GetPathDirectory() string {
	return l.PathDirectory
}

// GetWritingStdout запись логов на вывод stdout
func (l *LogSet) GetWritingStdout() bool {
	return l.WritingStdout
}

// GetWritingFile запись логов в файл
func (l *LogSet) GetWritingFile() bool {
	return l.WritingFile
}

// GetWritingDB запись логов  в БД
func (l *LogSet) GetWritingDB() bool {
	return l.WritingDB
}

// ===========================================================================
// Методы для структур из файла cfgtype.go
// ===========================================================================

// Get возвращает копию конфигурационного файла
func (c *ConfigYaml) Get() ConfigYaml {
	return *c
}

// GetCommonInfo общие сведения
func (c *ConfigYaml) GetCommonInfo() CfgYamlCommonInfo {
	return c.CommonInfo
}

// GetRulesProcMsgForMisp настройки правил обработки сообщений для MISP
func (c *ConfigYaml) GetRulesProcMsgForMisp() CfgYamlRulesProcMsgForMisp {
	return c.RulesProcMsgForMisp
}

// GetSqlite3 настройки файловой БД SQLite3
func (c *ConfigYaml) GetSqlite3() CfgYamlSqlite3 {
	return c.Sqlite3
}

// GetIrp настройки доступа к IRP
func (c *ConfigYaml) GetIrp() CfgYamlIrp {
	return c.Irp
}

// GetMisp настройки доступа к MISP
func (c *ConfigYaml) GetMisp() CfgYamlMisp {
	return c.Misp
}

// GetNats настройки брокера сообщений NATS
func (c *ConfigYaml) GetNats() CfgYamlNats {
	return c.Nats
}

// GetKafka настройки для брокера сообщений Kafka
func (c *ConfigYaml) GetKafka() CfgYamlKafka {
	return c.Kafka
}

// GetWriteLogDb настройки для БД обеспечивающей логирование данных
func (c *ConfigYaml) GetWriteLogDb() CfgYamlWriteLogDb {
	return c.WriteLogDb
}

// GetServiceMonitor настройки сервисного монитора
func (c *ConfigYaml) GetServiceMonitor() CfgYamlServiceMonitor {
	return c.ServiceMonitor
}

// SetRegionalObject наименование регионального объекта
func (c *CfgYamlCommonInfo) SetRegionalObject(v string) error {
	if v == "" {
		return errors.New("the value 'RegionalObject' must not be empty")
	}

	c.RegionalObject = v

	return nil
}

// GetRegionalObject наименование регионального объекта
func (c *CfgYamlCommonInfo) GetRegionalObject() string {
	return c.RegionalObject
}

// SetDirectory путь к директории с правилами обработки сообщений
func (r *CfgYamlRulesProcMsgForMisp) SetDirectory(v string) error {
	if v == "" {
		return errors.New("the value 'Directory' must not be empty")
	}

	r.Directory = v

	return nil
}

// GetDirectory путь к директории с правилами обработки сообщений
func (r *CfgYamlRulesProcMsgForMisp) GetDirectory() string {
	return r.Directory
}

// SetFile имя файла с правилами обработки сообщений
func (r *CfgYamlRulesProcMsgForMisp) SetFile(v string) error {
	if v == "" {
		return errors.New("the value 'File' must not be empty")
	}

	r.File = v

	return nil
}

// GetFile имя файла с правилами обработки сообщений
func (r *CfgYamlRulesProcMsgForMisp) GetFile() string {
	return r.File
}

// SetPathFileDb путь к файлу БД SQLite3
func (s *CfgYamlSqlite3) SetPathFileDb(v string) error {
	if v == "" {
		return errors.New("the value 'PathFileDb' must not be empty")
	}

	s.PathFileDb = v

	return nil
}

// GetPathFileDb путь к файлу БД SQLite3
func (s *CfgYamlSqlite3) GetPathFileDb() string {
	return s.PathFileDb
}

// SetHost хост сервера IRP
func (i *CfgYamlIrp) SetHost(v string) error {
	if v == "" {
		return errors.New("the value 'Host' must not be empty")
	}

	i.Host = v

	return nil
}

// GetHost хост сервера IRP
func (i *CfgYamlIrp) GetHost() string {
	return i.Host
}

// SetPort порт сервера IRP
func (i *CfgYamlIrp) SetPort(v int) error {
	if v <= 0 || v > 65535 {
		return errors.New("the value 'Port' must be between 1 and 65535")
	}

	i.Port = v

	return nil
}

// GetPort порт сервера IRP
func (i *CfgYamlIrp) GetPort() int {
	return i.Port
}

// SetConnectionTimeout таймаут подключения к IRP в секундах
func (i *CfgYamlIrp) SetConnectionTimeout(v int) error {
	if v <= 1 || v > 900 {
		return errors.New("the value 'ConnectionTimeout' must be between 2 and 900")
	}

	i.ConnectionTimeout = v

	return nil
}

// GetConnectionTimeout таймаут подключения к IRP в секундах
func (i *CfgYamlIrp) GetConnectionTimeout() int {
	return i.ConnectionTimeout
}

// SetHost хост сервера MISP
func (m *CfgYamlMisp) SetHost(v string) error {
	if v == "" {
		return errors.New("the value 'Host' must not be empty")
	}

	m.Host = v

	return nil
}

// GetHost хост сервера MISP
func (m *CfgYamlMisp) GetHost() string {
	return m.Host
}

// SetHost хост сервера NATS
func (n *CfgYamlNats) SetHost(v string) error {
	if v == "" {
		return errors.New("the value 'Host' must not be empty")
	}

	n.Host = v

	return nil
}

// GetHost хост сервера NATS
func (n *CfgYamlNats) GetHost() string {
	return n.Host
}

// SetPort порт сервера NATS
func (n *CfgYamlNats) SetPort(v int) error {
	if v <= 0 || v > 65535 {
		return errors.New("the value 'Port' must be between 1 and 65535")
	}

	n.Port = v

	return nil
}

// GetPort порт сервера NATS
func (n *CfgYamlNats) GetPort() int {
	return n.Port
}

// SetCacheTTL время жизни кэша в секундах
func (n *CfgYamlNats) SetCacheTTL(v int) error {
	if v <= 1 || v > 86400 {
		return errors.New("the value 'CacheTTL' must be between 2 and 86400")
	}

	n.CacheTTL = v

	return nil
}

// GetCacheTTL время жизни кэша в секундах
func (n *CfgYamlNats) GetCacheTTL() int {
	return n.CacheTTL
}

// SetSubscriptions список подписок
func (n *CfgYamlNats) SetSubscriptions(v map[string]string) {
	n.Subscriptions = v
}

// GetSubscriptions список подписок
func (n *CfgYamlNats) GetSubscriptions() map[string]string {
	return n.Subscriptions
}

// SetEnrichingQueries список обогащающих запросов
func (n *CfgYamlNats) SetEnrichingQueries(v map[string]string) {
	n.EnrichingQueries = v
}

// GetEnrichingQueries список обогащающих запросов
func (n *CfgYamlNats) GetEnrichingQueries() map[string]string {
	return n.EnrichingQueries
}

// SetHost хост сервера Kafka
func (k *CfgYamlKafka) SetHost(v string) error {
	if v == "" {
		return errors.New("the value 'Host' must not be empty")
	}

	k.Host = v

	return nil
}

// GetHost хост сервера Kafka
func (k *CfgYamlKafka) GetHost() string {
	return k.Host
}

// SetPort порт сервера Kafka
func (k *CfgYamlKafka) SetPort(v int) error {
	if v <= 0 || v > 65535 {
		return errors.New("the value 'Port' must be between 1 and 65535")
	}

	k.Port = v

	return nil
}

// GetPort порт сервера Kafka
func (k *CfgYamlKafka) GetPort() int {
	return k.Port
}

// SetCacheTTL время жизни кэша в секундах
func (k *CfgYamlKafka) SetCacheTTL(v int) error {
	if v <= 1 || v > 86400 {
		return errors.New("the value 'CacheTTL' must be between 2 and 86400")
	}

	k.CacheTTL = v

	return nil
}

// GetCacheTTL время жизни кэша в секундах
func (k *CfgYamlKafka) GetCacheTTL() int {
	return k.CacheTTL
}

// SetGroupId идентификатор группы потребителей
func (k *CfgYamlKafka) SetGroupId(v string) {
	k.GroupId = v
}

// GetGroupId идентификатор группы потребителей
func (k *CfgYamlKafka) GetGroupId() string {
	return k.GroupId
}

// SetClientId идентификатор клиента
func (k *CfgYamlKafka) SetClientId(v string) {
	k.ClientId = v
}

// GetClientId идентификатор клиента
func (k *CfgYamlKafka) GetClientId() string {
	return k.ClientId
}

// SetTopics список топиков
func (k *CfgYamlKafka) SetTopics(v map[string]string) {
	k.Topics = v
}

// GetTopics список топиков
func (k *CfgYamlKafka) GetTopics() map[string]string {
	return k.Topics
}

// SetSASLMechanism механизм аутентификации SASL
func (k *CfgYamlKafka) SetSASLMechanism(v string) error {
	switch v {
	case "ANONYMOUS", "PLAIN", "SCRAM-SHA-256", "SCRAM-SHA-512":
		k.SASLMechanism = v

		return nil
	default:
		return errors.New("the value 'SASLMechanism' must be one of: ANONYMOUS, PLAIN, SCRAM-SHA-256, SCRAM-SHA-512")
	}
}

// GetSASLMechanism механизм аутентификации SASL
func (k *CfgYamlKafka) GetSASLMechanism() string {
	return k.SASLMechanism
}

// SetSSLUsername имя пользователя для SSL подключения
func (k *CfgYamlKafka) SetSSLUsername(v string) {
	k.SSLUsername = v
}

// GetSSLUsername имя пользователя для SSL подключения
func (k *CfgYamlKafka) GetSSLUsername() string {
	return k.SSLUsername
}

// SetSSLCaFile файл корневых сертификатов (ca.crt или truststore.jks)
func (k *CfgYamlKafka) SetSSLCaFile(v string) {
	k.SSLCaFile = v
}

// GetSSLCaFile файл корневых сертификатов (ca.crt или truststore.jks)
func (k *CfgYamlKafka) GetSSLCaFile() string {
	return k.SSLCaFile
}

// SetSSLCertFile открытый сертификат клиента (client.crt)
func (k *CfgYamlKafka) SetSSLCertFile(v string) {
	k.SSLCertFile = v
}

// GetSSLCertFile открытый сертификат клиента (client.crt)
func (k *CfgYamlKafka) GetSSLCertFile() string {
	return k.SSLCertFile
}

// SetSSLKeyFile закрытый ключ для сертификата клиента (client.key)
func (k *CfgYamlKafka) SetSSLKeyFile(v string) {
	k.SSLKeyFile = v
}

// GetSSLKeyFile закрытый ключ для сертификата клиента (client.key)
func (k *CfgYamlKafka) GetSSLKeyFile() string {
	return k.SSLKeyFile
}

// SetSSLServerName имя сервера kafka указанное в сертификате клиента
func (k *CfgYamlKafka) SetSSLServerName(v string) {
	k.SSLServerName = v
}

// GetSSLServerName имя сервера kafka указанное в сертификате клиента
func (k *CfgYamlKafka) GetSSLServerName() string {
	return k.SSLServerName
}

// SetHost хост сервера БД для записи логов
func (w *CfgYamlWriteLogDb) SetHost(v string) {
	w.Host = v
}

// GetHost хост сервера БД для записи логов
func (w *CfgYamlWriteLogDb) GetHost() string {
	return w.Host
}

// SetPort порт сервера БД для записи логов
func (w *CfgYamlWriteLogDb) SetPort(v int) error {
	if v <= 0 || v > 65535 {
		return errors.New("the value 'Port' must be between 1 and 65535")
	}

	w.Port = v

	return nil
}

// GetPort порт сервера БД для записи логов
func (w *CfgYamlWriteLogDb) GetPort() int {
	return w.Port
}

// SetUser пользователь БД для записи логов
func (w *CfgYamlWriteLogDb) SetUser(v string) {
	w.User = v
}

// GetUser пользователь БД для записи логов
func (w *CfgYamlWriteLogDb) GetUser() string {
	return w.User
}

// SetNameDb имя БД для записи логов
func (w *CfgYamlWriteLogDb) SetNameDb(v string) {
	w.NameDb = v
}

// GetNameDb имя БД для записи логов
func (w *CfgYamlWriteLogDb) GetNameDb() string {
	return w.NameDb
}

// SetStorageNameDb наименование хранилища БД для записи логов
func (w *CfgYamlWriteLogDb) SetStorageNameDb(v string) {
	w.StorageNameDb = v
}

// GetStorageNameDb наименование хранилища БД для записи логов
func (w *CfgYamlWriteLogDb) GetStorageNameDb() string {
	return w.StorageNameDb
}

// SetEnable признак включения сервисного монитора
func (sm *CfgYamlServiceMonitor) SetEnable(v bool) {
	sm.Enable = v
}

// GetEnable признак включения сервисного монитора
func (sm *CfgYamlServiceMonitor) GetEnable() bool {
	return sm.Enable
}

// SetHost хост сервисного монитора
func (sm *CfgYamlServiceMonitor) SetHost(v string) {
	sm.Host = v
}

// GetHost хост сервисного монитора
func (sm *CfgYamlServiceMonitor) GetHost() string {
	return sm.Host
}

// SetPort порт сервисного монитора
func (sm *CfgYamlServiceMonitor) SetPort(v int) error {
	if v <= 0 || v > 65535 {
		return errors.New("the value 'Port' must be between 1 and 65535")
	}

	sm.Port = v

	return nil
}

// GetPort порт сервисного монитора
func (sm *CfgYamlServiceMonitor) GetPort() int {
	return sm.Port
}

// SetLables метки сервисного монитора
func (sm *CfgYamlServiceMonitor) SetLables(v CfgYamlServiceMonitorLables) {
	sm.Lables = v
}

// GetLables метки сервисного монитора
func (sm *CfgYamlServiceMonitor) GetLables() CfgYamlServiceMonitorLables {
	return sm.Lables
}

// SetEnv наименование окружения
func (l *CfgYamlServiceMonitorLables) SetEnv(v string) {
	l.Env = v
}

// GetEnv наименование окружения
func (l *CfgYamlServiceMonitorLables) GetEnv() string {
	return l.Env
}

// SetService наименование сервиса
func (l *CfgYamlServiceMonitorLables) SetService(v string) {
	l.Service = v
}

// GetService наименование сервиса
func (l *CfgYamlServiceMonitorLables) GetService() string {
	return l.Service
}

// SetCluster наименование кластера
func (l *CfgYamlServiceMonitorLables) SetCluster(v string) {
	l.Cluster = v
}

// GetCluster наименование кластера
func (l *CfgYamlServiceMonitorLables) GetCluster() string {
	return l.Cluster
}
