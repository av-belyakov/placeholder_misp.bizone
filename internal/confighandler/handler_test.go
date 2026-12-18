package confighandler_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-playground/validator/v10"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/av-belyakov/placeholder_misp.bizone/internal/confighandler"
)

// testRootDirName — имя корня проекта, используемое в тестах.
// Оно должно быть подстрокой рабочего каталога, так как
// supportingfunctions.GetPathRoot определяет корень проекта от текущего каталога.
const testRootDirName = "phmbz-test-root"

// commonConfigYml — содержание общего конфигурационного файла config.yml
// (секции LOGGING и ORGANIZATIONS)
const commonConfigYml = `
ORGANIZATIONS:
  - { orgName: "TEST-ORG", sourceName: "test-source" }
LOGGING:
  - msgTypeName: error
    writingDB: false
    writingStdout: true
    writingFile: true
    pathDirectory: logs
    maxFileSize: 10000000
`

// specialConfigYml — содержание конфигурационного файла окружения
// (config_test.yml / config_prod.yml) со всеми полями, обязательными для валидации
const specialConfigYml = `
COMMONINFO:
  regional_object: regional-object-from-file
RULES_PROC_MSG_FOR_MISP:
  path_file_rules: /rules/mispmsgrule.yml
SQLITE3:
  path_file_db: /var/lib/phmbz/sqlite3.db
IRP:
  host: irp.example.local
  port: 443
  connection_timeout: 5
MISP:
  host: misp.example.local
  port: 80
NATS:
  host: nats.example.local
  port: 4222
  cache_ttl: 3600
KAFKA:
  host: kafka.example.local
  port: 9092
  cache_ttl: 3600
  sasl_mechanism: ANONYMOUS
TEMPORARYSTORAGE:
  storage_object_ttl: 100
  storage_delay_to_send_object: 5
DATABASEWRITELOG:
  host: db.example.local
  port: 5432
  user: test-user
  namedb: test-db
  storage_name_db: test-storage
SERVICEMONITOR:
  enable: true
  port: 6565
`

// setupTestRoot создаёт временный корень проекта с каталогом config
// и переводит рабочий каталог теста в него.
// t.Chdir автоматически восстанавливает исходный каталог по завершении теста.
// Возвращает путь к корню временного проекта.
func setupTestRoot(t *testing.T) string {
	t.Helper()

	rootPath := filepath.Join(t.TempDir(), testRootDirName)
	if err := os.MkdirAll(filepath.Join(rootPath, "config"), 0o755); err != nil {
		t.Fatalf("не удалось создать каталог config: %v", err)
	}

	t.Chdir(rootPath)

	return rootPath
}

// writeConfigFile записывает файл с указанным именем в каталог config временного проекта
func writeConfigFile(t *testing.T, rootPath, fileName, content string) {
	t.Helper()

	if err := os.WriteFile(filepath.Join(rootPath, "config", fileName), []byte(content), 0o644); err != nil {
		t.Fatalf("не удалось записать файл '%s': %v", fileName, err)
	}
}

// TestNewSuccess проверяет успешное создание конфигурации из файлов
// config.yml и config_test.yml, а также применение переопределений из переменных окружения.
func TestNewSuccess(t *testing.T) {
	rootPath := setupTestRoot(t)
	writeConfigFile(t, rootPath, "config.yml", commonConfigYml)
	writeConfigFile(t, rootPath, "config_test.yml", specialConfigYml)

	// переменные окружения, необходимые для прохождения валидации
	t.Setenv("GO_PHMBZ_MAIN", "test")
	t.Setenv("GO_PHMBZ_IRPAPITOKEN", "api-token-123")
	t.Setenv("GO_PHMBZ_DBWLOGPASSWD", "secret-pass")

	// переменные окружения для проверки переопределения значений из конфигурационных файлов
	t.Setenv("GO_PHMBZ_REGIONALOBJECT", "regional-object-from-env")
	t.Setenv("GO_PHMBZ_RULES_PATHTOFILE", "/rules-dir-from-env/rules-file-from-env")
	t.Setenv("GO_PHMBZ_IRPPORT", "8443")
	t.Setenv("GO_PHMBZ_NPORT", "4223")
	t.Setenv("GO_PHMBZ_MPORT", "8080")
	t.Setenv("GO_PHMBZ_NSUBSCRIPTIONS", "sub1:topic1;sub2:topic2")
	t.Setenv("GO_PHMBZ_NENRICHINGQUER", "q1:query1;q2:query2")
	t.Setenv("GO_PHMBZ_KTOPICS", "incidents:test-topic")
	t.Setenv("GO_PHMBZ_KSSLPASSWORD", "kafka-ssl-passwd")
	t.Setenv("GO_PHMBZ_MAPITOKEN", "misp-secret")

	cfg, err := confighandler.New(testRootDirName)
	require.NoError(t, err)
	require.NotNil(t, cfg)

	// данные из config.yml
	require.Len(t, cfg.Logs, 1)
	require.NotNil(t, cfg.Logs[0])
	assert.Equal(t, "error", cfg.Logs[0].MsgTypeName)
	assert.Equal(t, "logs", cfg.Logs[0].PathDirectory)
	assert.Equal(t, 10000000, cfg.Logs[0].MaxFileSize)
	assert.True(t, cfg.Logs[0].WritingStdout)
	require.Len(t, cfg.Orgs, 1)
	assert.Equal(t, "TEST-ORG", cfg.Orgs[0].OrgName)
	assert.Equal(t, "test-source", cfg.Orgs[0].SourceName)

	// данные из config_test.yml
	assert.Equal(t, "/var/lib/phmbz/sqlite3.db", cfg.Sqlite3.PathFileDb)
	assert.Equal(t, "irp.example.local", cfg.Irp.Host)
	assert.Equal(t, 5, cfg.Irp.ConnectionTimeout)
	assert.Equal(t, "misp.example.local", cfg.Misp.Host)
	assert.Equal(t, "nats.example.local", cfg.Nats.Host)
	assert.Equal(t, 3600, cfg.Nats.CacheTTL)
	assert.Equal(t, "kafka.example.local", cfg.Kafka.Host)
	assert.Equal(t, 9092, cfg.Kafka.Port)
	assert.Equal(t, "ANONYMOUS", cfg.Kafka.SASLMechanism)
	assert.Equal(t, "db.example.local", cfg.WriteLogDb.Host)
	assert.Equal(t, 5432, cfg.WriteLogDb.Port)
	assert.Equal(t, "test-user", cfg.WriteLogDb.User)
	assert.True(t, cfg.ServiceMonitor.Enable)
	assert.Equal(t, 6565, cfg.ServiceMonitor.Port)
	assert.Equal(t, 100, cfg.TemporaryStorage.StorageObjectTTL)
	assert.Equal(t, 5, cfg.TemporaryStorage.StorageDelayToSendObject)

	// значения, полученные из переменных окружения
	assert.Equal(t, "regional-object-from-env", cfg.CommonInfo.RegionalObject)
	assert.Equal(t, "/rules-dir-from-env/rules-file-from-env", cfg.RulesProcMsgForMisp.PathFileRules)
	assert.Equal(t, 8443, cfg.Irp.Port)
	assert.Equal(t, "api-token-123", cfg.Irp.ApiToken)
	assert.Equal(t, 4223, cfg.Nats.Port)
	assert.Equal(t, 8080, cfg.Misp.Port)
	assert.Equal(t, map[string]string{"sub1": "topic1", "sub2": "topic2"}, cfg.Nats.Subscriptions)
	assert.Equal(t, map[string]string{"q1": "query1", "q2": "query2"}, cfg.Nats.EnrichingQueries)
	assert.Equal(t, map[string]string{"incidents": "test-topic"}, cfg.Kafka.Topics)
	assert.Equal(t, "kafka-ssl-passwd", cfg.Kafka.SSLPassword)
	assert.Equal(t, "secret-pass", cfg.WriteLogDb.Password)
	assert.Equal(t, "misp-secret", cfg.Misp.ApiToken)
}

// TestNewDefaultProdConfig проверяет загрузку файла config_prod.yml,
// когда GO_PHMBZ_MAIN не равен development и test (ветка default).
func TestNewDefaultProdConfig(t *testing.T) {
	rootPath := setupTestRoot(t)
	writeConfigFile(t, rootPath, "config.yml", commonConfigYml)
	writeConfigFile(t, rootPath, "config_prod.yml", specialConfigYml)

	t.Setenv("GO_PHMBZ_MAIN", "production")
	t.Setenv("GO_PHMBZ_IRPAPITOKEN", "api-token-123")
	t.Setenv("GO_PHMBZ_MAPITOKEN", "secret-misp")
	t.Setenv("GO_PHMBZ_DBWLOGPASSWD", "secret-pass")

	cfg, err := confighandler.New(testRootDirName)
	require.NoError(t, err)
	require.NotNil(t, cfg)

	assert.Equal(t, "misp.example.local", cfg.Misp.Host)
	assert.Equal(t, "api-token-123", cfg.Irp.ApiToken)
	assert.Equal(t, "secret-pass", cfg.WriteLogDb.Password)
}

// TestNewGetPathRootError проверяет случай, когда корень проекта невозможно
// определить по рабочему каталогу (rootDir не является его подстрокой).
func TestNewGetPathRootError(t *testing.T) {
	cfg, err := confighandler.New("directory-not-present-in-path-0a9b8c7d")
	require.Error(t, err)
	assert.ErrorContains(t, err, "it is impossible to get a prefix")
	// конструктор всегда возвращает непустую структуру вместе с ошибкой
	assert.NotNil(t, cfg)
}

// TestNewConfigDirectoryNotFound проверяет случай отсутствия каталога config
// в корне проекта.
func TestNewConfigDirectoryNotFound(t *testing.T) {
	rootPath := filepath.Join(t.TempDir(), testRootDirName)
	require.NoError(t, os.MkdirAll(rootPath, 0o755))

	t.Chdir(rootPath)

	cfg, err := confighandler.New(testRootDirName)
	require.Error(t, err)
	assert.ErrorContains(t, err, "no such file or directory")
	assert.NotNil(t, cfg)
}

// TestNewCommonConfigFileNotFound проверяет случай отсутствия файла config.yml
// в каталоге config.
func TestNewCommonConfigFileNotFound(t *testing.T) {
	setupTestRoot(t)

	cfg, err := confighandler.New(testRootDirName)
	require.Error(t, err)
	assert.ErrorContains(t, err, "file 'config.yml' is not found")
	assert.NotNil(t, cfg)
}

// TestNewSpecialConfigFileNotFound проверяет случай отсутствия конфигурационного
// файла окружения (config_dev.yml при GO_PHMBZ_MAIN=development).
func TestNewSpecialConfigFileNotFound(t *testing.T) {
	rootPath := setupTestRoot(t)
	writeConfigFile(t, rootPath, "config.yml", commonConfigYml)

	t.Setenv("GO_PHMBZ_MAIN", "development")

	cfg, err := confighandler.New(testRootDirName)
	require.Error(t, err)
	assert.ErrorContains(t, err, "file 'config_dev.yml' is not found")
	assert.NotNil(t, cfg)
}

// TestNewValidationError проверяет, что валидация заполненной структуры завершается
// ошибкой validator.ValidationErrors, когда обязательные поля не заполнены.
func TestNewValidationError(t *testing.T) {
	rootPath := setupTestRoot(t)
	writeConfigFile(t, rootPath, "config.yml", commonConfigYml)
	// конфигурационный файл окружения без обязательных полей
	writeConfigFile(t, rootPath, "config_test.yml", "# конфигурация без обязательных полей\n")

	t.Setenv("GO_PHMBZ_MAIN", "test")
	t.Setenv("GO_PHMBZ_IRPAPITOKEN", "api-token-123")
	t.Setenv("GO_PHMBZ_DBWLOGPASSWD", "secret-pass")

	cfg, err := confighandler.New(testRootDirName)
	require.Error(t, err)

	var validationErrs validator.ValidationErrors
	require.ErrorAs(t, err, &validationErrs)
	assert.NotEmpty(t, validationErrs)
	assert.NotNil(t, cfg)
}
