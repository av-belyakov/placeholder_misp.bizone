package ruleshandler_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/av-belyakov/placeholder_misp.bizone/internal/ruleshandler"
)

// testRootDirName — имя корня проекта, используемое в тестах.
// Оно должно быть подстрокой рабочего каталога, так как
// supportingfunctions.GetPathRoot определяет корень проекта от текущего каталога.
const testRootDirName = "phmbz-ruleshandler-test-root"

// testWorkDir — имя рабочего каталога с файлами правил
// (относительно корня проекта).
const testWorkDir = "rules"

// testFileName — имя файла с правилами, используемое в тестах успешной загрузки.
const testFileName = "mispmsgrule.yml"

// fullRulesYml — содержание файла правил со всеми типами правил
// (PASSANY, PASS, REPLACE, EXCLUDE), без логических ошибок.
const fullRulesYml = `
RULES:
  PASSANY: false
  PASS:
    - listAnd:
        - searchField: "event.object.impactStatus"
          searchValue: "WithImpact"
        - searchField: "event.object.resolutionStatus"
          searchValue: "TruePositive"
  REPLACE:
    - searchField: "event.message"
      searchValue: "test-value"
      replaceValue: "replaced-value"
  EXCLUDE:
    - listAnd:
        - searchField: "observables.dataType"
          searchValue: "url_pcap"
          accurateComparison: true
`

// invalidRulesYml — содержание файла правил с логическими ошибками:
// правило PASS с пустым 'searchField', правило PASS с пустым
// 'searchValue' и правило REPLACE с одновременно пустыми
// 'searchField' и 'searchValue'.
const invalidRulesYml = `
RULES:
  PASSANY: false
  PASS:
    - listAnd:
        - searchField: ""
          searchValue: "some-value"
        - searchField: "event.object.type"
          searchValue: ""
  REPLACE:
    - searchField: ""
      searchValue: ""
      replaceValue: "replacement"
`

// noPassRulesYml — содержание файла правил без правил типа PASS
// при значении 'PASSANY' равном false.
const noPassRulesYml = `
RULES:
  PASSANY: false
`

// setupTestRoot создаёт временный корень проекта с каталогом rules
// и переводит рабочий каталог теста в него.
// t.Chdir автоматически восстанавливает исходный каталог по завершении теста.
// Возвращает путь к корню временного проекта.
func setupTestRoot(t *testing.T) string {
	t.Helper()

	rootPath := filepath.Join(t.TempDir(), testRootDirName)
	if err := os.MkdirAll(filepath.Join(rootPath, testWorkDir), 0o755); err != nil {
		t.Fatalf("не удалось создать каталог rules: %v", err)
	}

	t.Chdir(rootPath)

	return rootPath
}

// writeRulesFile записывает файл с указанным содержанием
// в каталог rules временного проекта.
func writeRulesFile(t *testing.T, rootPath, fileName, content string) {
	t.Helper()

	if err := os.WriteFile(filepath.Join(rootPath, testWorkDir, fileName), []byte(content), 0o644); err != nil {
		t.Fatalf("не удалось записать файл '%s': %v", fileName, err)
	}
}

// TestNewListRuleSuccess проверяет успешное создание списка правил
// из YAML файла, содержащего все типы правил, а также проверку
// загруженных данных через CheckListRule.
func TestNewListRuleSuccess(t *testing.T) {
	rootPath := setupTestRoot(t)
	writeRulesFile(t, rootPath, testFileName, fullRulesYml)

	lr, warnings, err := ruleshandler.NewListRule(testRootDirName, filepath.Join(testWorkDir, testFileName))
	require.NoError(t, err)
	require.NotNil(t, lr)

	// логических ошибок в правилах нет
	assert.Empty(t, warnings)

	// правило типа PASSANY
	assert.False(t, lr.GetRulePassany())

	// правила типа PASS: один блок 'listAnd' с двумя условиями
	// (внутри блока действует логика 'И')
	passRules := lr.GetRulePass()
	require.Len(t, passRules, 1)
	require.Len(t, passRules[0].ListAnd, 2)
	assert.Equal(t, "event.object.impactStatus", passRules[0].ListAnd[0].SearchField)
	assert.Equal(t, "WithImpact", passRules[0].ListAnd[0].SearchValue)
	assert.False(t, passRules[0].ListAnd[0].StatementExpression)
	assert.Equal(t, "event.object.resolutionStatus", passRules[0].ListAnd[1].SearchField)
	assert.Equal(t, "TruePositive", passRules[0].ListAnd[1].SearchValue)

	// правила типа REPLACE
	require.Len(t, lr.Rules.Replace, 1)
	assert.Equal(t, "event.message", lr.Rules.Replace[0].SearchField)
	assert.Equal(t, "test-value", lr.Rules.Replace[0].SearchValue)
	assert.Equal(t, "replaced-value", lr.Rules.Replace[0].ReplaceValue)

	// правила типа EXCLUDE
	excludeRules := lr.GetRuleExclude()
	require.Len(t, excludeRules, 1)
	require.Len(t, excludeRules[0].ListAnd, 1)
	assert.Equal(t, "observables.dataType", excludeRules[0].ListAnd[0].SearchField)
	assert.Equal(t, "url_pcap", excludeRules[0].ListAnd[0].SearchValue)
	assert.True(t, excludeRules[0].ListAnd[0].AccurateComparison)

	// так как правила типа PASS присутствуют, список должен быть признан валидным
	msgWarning, err := ruleshandler.CheckListRule(lr, warnings)
	require.NoError(t, err)
	assert.Empty(t, msgWarning)
}

// TestNewListRuleWarnings проверяет предупреждения валидации правил:
// правило PASS с пустым 'searchField', правило PASS с пустым
// 'searchValue' и правило REPLACE с одновременно пустыми
// 'searchField' и 'searchValue'. Невалидные правила должны быть отфильтрованы.
func TestNewListRuleWarnings(t *testing.T) {
	rootPath := setupTestRoot(t)
	writeRulesFile(t, rootPath, testFileName, invalidRulesYml)

	lr, warnings, err := ruleshandler.NewListRule(testRootDirName, filepath.Join(testWorkDir, testFileName))
	require.NoError(t, err)
	require.NotNil(t, lr)

	require.Len(t, warnings, 3)
	assert.Contains(t, warnings, "warning: rule type 'PASS', number rule '1', the 'searchField' property should not be empty")
	assert.Contains(t, warnings, "warning: rule type 'PASS', number rule '2', the 'searchValue' property should not be empty")
	assert.Contains(t, warnings, "warning: rule type 'REPLACE', number rule '1', one of the properties 'searchField' or 'searchValue' must be filled in")

	// все правила не прошли валидацию
	passRules := lr.GetRulePass()
	require.Len(t, passRules, 1)
	assert.Empty(t, passRules[0].ListAnd)
	assert.Empty(t, lr.Rules.Replace)
	assert.Empty(t, lr.Rules.Exclude)
}

// TestNewListRuleNoPassRules проверяет случай, когда файл не содержит
// правил типа PASS, а 'PASSANY' принимает значение false:
// должно быть сформировано предупреждение валидации и ошибка CheckListRule.
func TestNewListRuleNoPassRules(t *testing.T) {
	rootPath := setupTestRoot(t)
	writeRulesFile(t, rootPath, testFileName, noPassRulesYml)

	lr, warnings, err := ruleshandler.NewListRule(testRootDirName, filepath.Join(testWorkDir, testFileName))
	require.NoError(t, err)
	require.NotNil(t, lr)

	require.Len(t, warnings, 1)
	assert.Contains(t, warnings, "warning: rule type 'PASSANY' is 'false', however rule type 'PASS' is empty too")

	// так как правил для обработки сообщений нет, список невалиден
	msgWarning, err := ruleshandler.CheckListRule(lr, warnings)
	require.Error(t, err)
	assert.ErrorContains(t, err, "there are no rules for handling messages received from NATS")
	assert.NotEmpty(t, msgWarning)
}

// TestNewListRuleGetPathRootError проверяет случай, когда корень проекта
// невозможно определить по рабочему каталогу (rootDir не является его подстрокой).
func TestNewListRuleGetPathRootError(t *testing.T) {
	lr, warnings, err := ruleshandler.NewListRule("directory-not-present-in-path-0a9b8c7d", filepath.Join(testWorkDir, testFileName))
	require.Error(t, err)
	assert.ErrorContains(t, err, "it is impossible to get a prefix")

	// конструктор всегда возвращает непустую структуру и непустой список предупреждений
	assert.NotNil(t, lr)
	assert.NotNil(t, warnings)
	assert.Empty(t, warnings)
}

// TestNewListRuleFileNotFound проверяет случай отсутствия файла с правилами.
func TestNewListRuleFileNotFound(t *testing.T) {
	setupTestRoot(t)

	lr, warnings, err := ruleshandler.NewListRule(testRootDirName, filepath.Join(testWorkDir, "not-found-file.yml"))
	require.Error(t, err)
	assert.ErrorContains(t, err, "no such file or directory")

	assert.NotNil(t, lr)
	assert.NotNil(t, warnings)
	assert.Empty(t, warnings)
}

// TestNewListRuleMissingRulesProperty проверяет случай отсутствия
// обязательного свойства 'RULES' в конфигурационном файле.
func TestNewListRuleMissingRulesProperty(t *testing.T) {
	rootPath := setupTestRoot(t)
	writeRulesFile(t, rootPath, testFileName, `
COMMONINFO:
  some: value
`)

	lr, warnings, err := ruleshandler.NewListRule(testRootDirName, filepath.Join(testWorkDir, testFileName))
	require.Error(t, err)
	assert.ErrorContains(t, err, "the 'RULES' property is missing")

	assert.NotNil(t, lr)
	assert.NotNil(t, warnings)
	assert.Empty(t, warnings)
}

// TestNewListRuleUnmarshalError проверяет случай, когда данные под ключом
// 'RULES' имеют несовместимый тип и конфигурация не может быть
// разобрана в список правил.
func TestNewListRuleUnmarshalError(t *testing.T) {
	rootPath := setupTestRoot(t)
	writeRulesFile(t, rootPath, testFileName, `
RULES: "not-a-map"
`)

	lr, warnings, err := ruleshandler.NewListRule(testRootDirName, filepath.Join(testWorkDir, testFileName))
	require.Error(t, err)

	assert.NotNil(t, lr)
	assert.NotNil(t, warnings)
	assert.Empty(t, warnings)
}
