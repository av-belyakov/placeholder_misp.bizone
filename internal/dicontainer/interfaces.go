package dicontainer

import (
	"context"

	"github.com/av-belyakov/simplelogger/v2"
	"github.com/prometheus/client_golang/prometheus"

	"placeholder_misp.bizone/interfaces"
	"placeholder_misp.bizone/internal/confighandler"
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
	GetCommon() confighandler.Common
	GetIRP() confighandler.CfgIRP
	GetNATS() confighandler.CfgNats
	GetKafka() confighandler.CfgKafka
	GetListLogs() []*confighandler.LogSet
	GetStorageDB() confighandler.CfgStorageDB
	GetLogDB() confighandler.CfgWriteLogDB
	GetServiceMonitor() confighandler.CfgServiceMonitor
	GetTemporaryStorage() confighandler.CfgTemporaryStorage
}

type NatsConnecter interface {
	GetChannelFromModule() <-chan natsapi.SettingsChanOutput
	GetChannelToModule() chan<- natsapi.SettingsChanInput
}

type KafkaConnecter interface {
	GetChannelFromModule() <-chan kafkaapi.SettingsChanOutput
	GetChannelToModule() chan<- kafkaapi.SettingsChanInput
}

type DbLogger interface {
	Write(msgType, msg string) error
}

type IRPConnecter interface {
	GetIncident(ctx context.Context, incidentId string) ([]byte, int, error)
}

type PrometheusConnecter interface {
	GetRegistry() *prometheus.Registry
	GetRegisterer() prometheus.Registerer
}
