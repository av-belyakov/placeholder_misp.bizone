package dicontainer

import (
	"context"

	"github.com/av-belyakov/simplelogger/v2"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/av-belyakov/placeholder_misp.bizone/interfaces"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/confighandler"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/kafkaapi"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/mispapi"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/natsapi"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/ruleshandler"
)

type Logger interface {
	GetChan() <-chan interfaces.Messager
	Send(msgType, message string)
	Close()
}

type SimpleLogger interface {
	SetDataBaseInteraction(dbi simplelogger.DataBaseInteractor)
	GetCountFileDescription() int
	GetListTypeFiles() []string
	Write(typeLog, msg string) bool
}

type Configer interface {
	Get() confighandler.Config
	GetServiceMonitor() confighandler.CfgServiceMonitor
}

type NatsConnecter interface {
	GetChannelFromModule() <-chan natsapi.SettingsChanOutput
	GetChannelToModule() chan<- natsapi.SettingsChanInput
}

type KafkaConnecter interface {
	GetChannelFromModule() <-chan kafkaapi.SettingsChanOutput
	GetChannelToModule() chan<- kafkaapi.SettingsChanInput
}

type MispConnecter interface {
	GetReceptionChannel() <-chan mispapi.OutputSetting
	GetInputChannel() <-chan mispapi.InputSettings
	SendDataOutput(data mispapi.OutputSetting)
	SendDataInput(data mispapi.InputSettings)
}

type IrpConnecter interface {
	GetIncident(ctx context.Context, incidentId string) ([]byte, int, error)
}

type PrometheusConnecter interface {
	GetRegistry() *prometheus.Registry
	GetRegisterer() prometheus.Registerer
}

type RulesHandler interface {
	GetRulePass() []ruleshandler.PassListAnd
	GetRuleExclude() []ruleshandler.ExcludeListAnd
	GetRulePassany() bool
	PassRuleHandler(string, any)
	ReplacementRuleHandler(string, string, any) (any, int, error)
	ExcludeRuleHandler(string, any) ([2]int, bool)
	SomePassRuleIsTrue() bool
	CleanStatementExpressionRulePass()
}

type DbLogger interface {
	Write(msgType, msg string) error
}
