package confighandler

import "errors"

// Get возвращает копию конфигурационного файла
func (c *Config) Get() Config {
	return *c
}

// GetCommonInfo общие сведения
func (c *Config) GetCommonInfo() CfgCommonInfo {
	return c.CommonInfo
}

// GetRulesProcMsgForMisp настройки правил обработки сообщений для MISP
func (c *Config) GetRulesProcMsgForMisp() CfgRulesProcMsgForMisp {
	return c.RulesProcMsgForMisp
}

// GetSqlite3 настройки файловой БД SQLite3
func (c *Config) GetSqlite3() CfgSqlite3 {
	return c.Sqlite3
}

// GetIrp настройки доступа к IRP
func (c *Config) GetIrp() CfgIrp {
	return c.Irp
}

// GetMisp настройки доступа к MISP
func (c *Config) GetMisp() CfgMisp {
	return c.Misp
}

// GetNats настройки брокера сообщений NATS
func (c *Config) GetNats() CfgNats {
	return c.Nats
}

// GetKafka настройки для брокера сообщений Kafka
func (c *Config) GetKafka() CfgKafka {
	return c.Kafka
}

// GetLogs настройки логирования
func (c *Config) GetLogs() []*CfgLogSet {
	return c.Logs
}

// GetWriteLogDb настройки для БД обеспечивающей логирование данных
func (c *Config) GetWriteLogDb() CfgWriteLogDb {
	return c.WriteLogDb
}

// GetServiceMonitor настройки сервисного монитора
func (c *Config) GetServiceMonitor() CfgServiceMonitor {
	return c.ServiceMonitor
}

// SetRegionalObject наименование регионального объекта
func (c *CfgCommonInfo) SetRegionalObject(v string) error {
	if v == "" {
		return errors.New("the value 'RegionalObject' must not be empty")
	}

	c.RegionalObject = v

	return nil
}

// GetRegionalObject наименование регионального объекта
func (c *CfgCommonInfo) GetRegionalObject() string {
	return c.RegionalObject
}

// SetDirectory путь к директории с правилами обработки сообщений
func (r *CfgRulesProcMsgForMisp) SetDirectory(v string) error {
	if v == "" {
		return errors.New("the value 'Directory' must not be empty")
	}

	r.Directory = v

	return nil
}

// GetDirectory путь к директории с правилами обработки сообщений
func (r *CfgRulesProcMsgForMisp) GetDirectory() string {
	return r.Directory
}

// SetFile имя файла с правилами обработки сообщений
func (r *CfgRulesProcMsgForMisp) SetFile(v string) error {
	if v == "" {
		return errors.New("the value 'File' must not be empty")
	}

	r.File = v

	return nil
}

// GetFile имя файла с правилами обработки сообщений
func (r *CfgRulesProcMsgForMisp) GetFile() string {
	return r.File
}

// SetPathFileDb путь к файлу БД SQLite3
func (s *CfgSqlite3) SetPathFileDb(v string) error {
	if v == "" {
		return errors.New("the value 'PathFileDb' must not be empty")
	}

	s.PathFileDb = v

	return nil
}

// GetPathFileDb путь к файлу БД SQLite3
func (s *CfgSqlite3) GetPathFileDb() string {
	return s.PathFileDb
}

// SetHost хост сервера IRP
func (i *CfgIrp) SetHost(v string) error {
	if v == "" {
		return errors.New("the value 'Host' must not be empty")
	}

	i.Host = v

	return nil
}

// GetHost хост сервера IRP
func (i *CfgIrp) GetHost() string {
	return i.Host
}

// SetPort порт сервера IRP
func (i *CfgIrp) SetPort(v int) error {
	if v <= 0 || v > 65535 {
		return errors.New("the value 'Port' must be between 1 and 65535")
	}

	i.Port = v

	return nil
}

// GetPort порт сервера IRP
func (i *CfgIrp) GetPort() int {
	return i.Port
}

// SetConnectionTimeout таймаут подключения к IRP в секундах
func (i *CfgIrp) SetConnectionTimeout(v int) error {
	if v <= 1 || v > 900 {
		return errors.New("the value 'ConnectionTimeout' must be between 2 and 900")
	}

	i.ConnectionTimeout = v

	return nil
}

// GetConnectionTimeout таймаут подключения к IRP в секундах
func (i *CfgIrp) GetConnectionTimeout() int {
	return i.ConnectionTimeout
}

// SetHost хост сервера MISP
func (m *CfgMisp) SetHost(v string) error {
	if v == "" {
		return errors.New("the value 'Host' must not be empty")
	}

	m.Host = v

	return nil
}

// GetHost хост сервера MISP
func (m *CfgMisp) GetHost() string {
	return m.Host
}

// SetHost хост сервера NATS
func (n *CfgNats) SetHost(v string) error {
	if v == "" {
		return errors.New("the value 'Host' must not be empty")
	}

	n.Host = v

	return nil
}

// GetHost хост сервера NATS
func (n *CfgNats) GetHost() string {
	return n.Host
}

// SetPort порт сервера NATS
func (n *CfgNats) SetPort(v int) error {
	if v <= 0 || v > 65535 {
		return errors.New("the value 'Port' must be between 1 and 65535")
	}

	n.Port = v

	return nil
}

// GetPort порт сервера NATS
func (n *CfgNats) GetPort() int {
	return n.Port
}

// SetCacheTTL время жизни кэша в секундах
func (n *CfgNats) SetCacheTTL(v int) error {
	if v <= 1 || v > 86400 {
		return errors.New("the value 'CacheTTL' must be between 2 and 86400")
	}

	n.CacheTTL = v

	return nil
}

// GetCacheTTL время жизни кэша в секундах
func (n *CfgNats) GetCacheTTL() int {
	return n.CacheTTL
}

// SetSubscriptions список подписок
func (n *CfgNats) SetSubscriptions(v map[string]string) {
	n.Subscriptions = v
}

// GetSubscriptions список подписок
func (n *CfgNats) GetSubscriptions() map[string]string {
	return n.Subscriptions
}

// SetEnrichingQueries список обогащающих запросов
func (n *CfgNats) SetEnrichingQueries(v map[string]string) {
	n.EnrichingQueries = v
}

// GetEnrichingQueries список обогащающих запросов
func (n *CfgNats) GetEnrichingQueries() map[string]string {
	return n.EnrichingQueries
}

// SetHost хост сервера Kafka
func (k *CfgKafka) SetHost(v string) error {
	if v == "" {
		return errors.New("the value 'Host' must not be empty")
	}

	k.Host = v

	return nil
}

// GetHost хост сервера Kafka
func (k *CfgKafka) GetHost() string {
	return k.Host
}

// SetPort порт сервера Kafka
func (k *CfgKafka) SetPort(v int) error {
	if v <= 0 || v > 65535 {
		return errors.New("the value 'Port' must be between 1 and 65535")
	}

	k.Port = v

	return nil
}

// GetPort порт сервера Kafka
func (k *CfgKafka) GetPort() int {
	return k.Port
}

// SetCacheTTL время жизни кэша в секундах
func (k *CfgKafka) SetCacheTTL(v int) error {
	if v <= 1 || v > 86400 {
		return errors.New("the value 'CacheTTL' must be between 2 and 86400")
	}

	k.CacheTTL = v

	return nil
}

// GetCacheTTL время жизни кэша в секундах
func (k *CfgKafka) GetCacheTTL() int {
	return k.CacheTTL
}

// SetGroupId идентификатор группы потребителей
func (k *CfgKafka) SetGroupId(v string) {
	k.GroupId = v
}

// GetGroupId идентификатор группы потребителей
func (k *CfgKafka) GetGroupId() string {
	return k.GroupId
}

// SetClientId идентификатор клиента
func (k *CfgKafka) SetClientId(v string) {
	k.ClientId = v
}

// GetClientId идентификатор клиента
func (k *CfgKafka) GetClientId() string {
	return k.ClientId
}

// SetTopics список топиков
func (k *CfgKafka) SetTopics(v map[string]string) {
	k.Topics = v
}

// GetTopics список топиков
func (k *CfgKafka) GetTopics() map[string]string {
	return k.Topics
}

// SetSASLMechanism механизм аутентификации SASL
func (k *CfgKafka) SetSASLMechanism(v string) error {
	switch v {
	case "ANONYMOUS", "PLAIN", "SCRAM-SHA-256", "SCRAM-SHA-512":
		k.SASLMechanism = v

		return nil
	default:
		return errors.New("the value 'SASLMechanism' must be one of: ANONYMOUS, PLAIN, SCRAM-SHA-256, SCRAM-SHA-512")
	}
}

// GetSASLMechanism механизм аутентификации SASL
func (k *CfgKafka) GetSASLMechanism() string {
	return k.SASLMechanism
}

// SetSSLUsername имя пользователя для SSL подключения
func (k *CfgKafka) SetSSLUsername(v string) {
	k.SSLUsername = v
}

// GetSSLUsername имя пользователя для SSL подключения
func (k *CfgKafka) GetSSLUsername() string {
	return k.SSLUsername
}

// SetSSLCaFile файл корневых сертификатов (ca.crt или truststore.jks)
func (k *CfgKafka) SetSSLCaFile(v string) {
	k.SSLCaFile = v
}

// GetSSLCaFile файл корневых сертификатов (ca.crt или truststore.jks)
func (k *CfgKafka) GetSSLCaFile() string {
	return k.SSLCaFile
}

// SetSSLCertFile открытый сертификат клиента (client.crt)
func (k *CfgKafka) SetSSLCertFile(v string) {
	k.SSLCertFile = v
}

// GetSSLCertFile открытый сертификат клиента (client.crt)
func (k *CfgKafka) GetSSLCertFile() string {
	return k.SSLCertFile
}

// SetSSLKeyFile закрытый ключ для сертификата клиента (client.key)
func (k *CfgKafka) SetSSLKeyFile(v string) {
	k.SSLKeyFile = v
}

// GetSSLKeyFile закрытый ключ для сертификата клиента (client.key)
func (k *CfgKafka) GetSSLKeyFile() string {
	return k.SSLKeyFile
}

// SetSSLServerName имя сервера kafka указанное в сертификате клиента
func (k *CfgKafka) SetSSLServerName(v string) {
	k.SSLServerName = v
}

// GetSSLServerName имя сервера kafka указанное в сертификате клиента
func (k *CfgKafka) GetSSLServerName() string {
	return k.SSLServerName
}

// GetNameMessageType наименование тпа логирования
func (l *CfgLogSet) GetNameMessageType() string {
	return l.MsgTypeName
}

// SetNameMessageType наименование типа логирования
func (l *CfgLogSet) SetNameMessageType(v string) error {
	if v == "" {
		return errors.New("the value 'MsgTypeName' must not be empty")
	}

	return nil
}

// GetMaxLogFileSize максимальный размер файла для логирования
func (l *CfgLogSet) GetMaxLogFileSize() int {
	return l.MaxFileSize
}

// SetMaxLogFileSize максимальный размер файла для логирования
func (l *CfgLogSet) SetMaxLogFileSize(v int) error {
	if v < 1000 {
		return errors.New("the value 'MaxFileSize' must not be less than 1000")
	}

	return nil
}

// GetPathDirectory путь к директории логирования
func (l *CfgLogSet) GetPathDirectory() string {
	return l.PathDirectory
}

// SetPathDirectory путь к директории логирования
func (l *CfgLogSet) SetPathDirectory(v string) error {
	if v == "" {
		return errors.New("the value 'PathDirectory' must not be empty")
	}

	return nil
}

// GetWritingStdout запись логов на вывод stdout
func (l *CfgLogSet) GetWritingStdout() bool {
	return l.WritingStdout
}

// SetWritingStdout запись логов на вывод stdout
func (l *CfgLogSet) SetWritingStdout(v bool) {
	l.WritingStdout = v
}

// GetWritingFile запись логов в файл
func (l *CfgLogSet) GetWritingFile() bool {
	return l.WritingFile
}

// SetWritingFile запись логов в файл
func (l *CfgLogSet) SetWritingFile(v bool) {
	l.WritingFile = v
}

// GetWritingDB запись логов  в БД
func (l *CfgLogSet) GetWritingDB() bool {
	return l.WritingDB
}

// SetWritingDB запись логов  в БД
func (l *CfgLogSet) SetWritingDB(v bool) {
	l.WritingDB = v
}

// SetHost хост сервера БД для записи логов
func (w *CfgWriteLogDb) SetHost(v string) {
	w.Host = v
}

// GetHost хост сервера БД для записи логов
func (w *CfgWriteLogDb) GetHost() string {
	return w.Host
}

// SetPort порт сервера БД для записи логов
func (w *CfgWriteLogDb) SetPort(v int) error {
	if v <= 0 || v > 65535 {
		return errors.New("the value 'Port' must be between 1 and 65535")
	}

	w.Port = v

	return nil
}

// GetPort порт сервера БД для записи логов
func (w *CfgWriteLogDb) GetPort() int {
	return w.Port
}

// SetUser пользователь БД для записи логов
func (w *CfgWriteLogDb) SetUser(v string) {
	w.User = v
}

// GetUser пользователь БД для записи логов
func (w *CfgWriteLogDb) GetUser() string {
	return w.User
}

// SetNameDb имя БД для записи логов
func (w *CfgWriteLogDb) SetNameDb(v string) {
	w.NameDb = v
}

// GetNameDb имя БД для записи логов
func (w *CfgWriteLogDb) GetNameDb() string {
	return w.NameDb
}

// SetStorageNameDb наименование хранилища БД для записи логов
func (w *CfgWriteLogDb) SetStorageNameDb(v string) {
	w.StorageNameDb = v
}

// GetStorageNameDb наименование хранилища БД для записи логов
func (w *CfgWriteLogDb) GetStorageNameDb() string {
	return w.StorageNameDb
}

// SetEnable признак включения сервисного монитора
func (sm *CfgServiceMonitor) SetEnable(v bool) {
	sm.Enable = v
}

// GetEnable признак включения сервисного монитора
func (sm *CfgServiceMonitor) GetEnable() bool {
	return sm.Enable
}

// SetHost хост сервисного монитора
func (sm *CfgServiceMonitor) SetHost(v string) {
	sm.Host = v
}

// GetHost хост сервисного монитора
func (sm *CfgServiceMonitor) GetHost() string {
	return sm.Host
}

// SetPort порт сервисного монитора
func (sm *CfgServiceMonitor) SetPort(v int) error {
	if v <= 0 || v > 65535 {
		return errors.New("the value 'Port' must be between 1 and 65535")
	}

	sm.Port = v

	return nil
}

// GetPort порт сервисного монитора
func (sm *CfgServiceMonitor) GetPort() int {
	return sm.Port
}

// SetLables метки сервисного монитора
func (sm *CfgServiceMonitor) SetLables(v CfgServiceMonitorLables) {
	sm.Lables = v
}

// GetLables метки сервисного монитора
func (sm *CfgServiceMonitor) GetLables() CfgServiceMonitorLables {
	return sm.Lables
}

// SetEnv наименование окружения
func (l *CfgServiceMonitorLables) SetEnv(v string) {
	l.Env = v
}

// GetEnv наименование окружения
func (l *CfgServiceMonitorLables) GetEnv() string {
	return l.Env
}

// SetService наименование сервиса
func (l *CfgServiceMonitorLables) SetService(v string) {
	l.Service = v
}

// GetService наименование сервиса
func (l *CfgServiceMonitorLables) GetService() string {
	return l.Service
}

// SetCluster наименование кластера
func (l *CfgServiceMonitorLables) SetCluster(v string) {
	l.Cluster = v
}

// GetCluster наименование кластера
func (l *CfgServiceMonitorLables) GetCluster() string {
	return l.Cluster
}
