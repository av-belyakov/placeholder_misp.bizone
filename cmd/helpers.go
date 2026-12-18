package main

import (
	"fmt"
	"log"
	"maps"
	"os"
	"path"
	"strings"

	"github.com/av-belyakov/placeholder_misp.bizone/constants"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/appname"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/appversion"
	"github.com/av-belyakov/placeholder_misp.bizone/internal/confighandler"
)

func getInformationMessage(cfg confighandler.Config) string {
	version, err := appversion.GetAppVersion()
	if err != nil {
		log.Println(err)
	}

	var profiling, metrics string
	appStatus := fmt.Sprintf("%vproduction%v", constants.Ansi_Bright_Blue, constants.Ansi_Reset)
	envValue, ok := os.LookupEnv("GO_PHMBZ_MAIN")
	if ok && (envValue == "development" || envValue == "test") {
		appStatus = fmt.Sprintf("%v%s", constants.Ansi_Bright_Red, envValue)
	}

	msg := fmt.Sprintf("Application '%s' v%s was successfully launched", appname.GetAppName(), strings.ReplaceAll(version, "\n", ""))

	topics := make([]string, 0, len(cfg.GetKafka().Topics))
	iterator := maps.Values(cfg.GetKafka().Topics)
	for v := range iterator {
		topics = append(topics, v)
	}

	subscriptions := make([]string, 0, len(cfg.Get().Nats.Subscriptions))
	iterator = maps.Values(cfg.Get().Nats.Subscriptions)
	for v := range iterator {
		subscriptions = append(subscriptions, v)
	}

	serviceMonitorStatus := fmt.Sprintf("%vdisable%v", constants.Ansi_Bright_Red, constants.Ansi_Reset)
	if cfg.GetServiceMonitor().Enable {
		serviceMonitorStatus = fmt.Sprintf("%venable%v", constants.Ansi_Bright_Red, constants.Ansi_Reset)
		profiling = fmt.Sprintf(
			"\t%v- profiling is available on %v%s:%d/debug/pprof%v\n",
			constants.Ansi_Bright_Green,
			constants.Ansi_Dark_Gray,
			cfg.GetServiceMonitor().Host,
			cfg.GetServiceMonitor().Port,
			constants.Ansi_Reset,
		)
		metrics = fmt.Sprintf(
			"\t%v- metrics is available on %v%s:%d/metrics%v\n",
			constants.Ansi_Bright_Green,
			constants.Ansi_Dark_Gray,
			cfg.GetServiceMonitor().Host,
			cfg.GetServiceMonitor().Port,
			constants.Ansi_Reset,
		)
	}

	fmt.Printf("\n%v%v%s.%v\n", constants.Bold_Font, constants.Ansi_Bright_Green, msg, constants.Ansi_Reset)
	fmt.Printf(
		"%vApplication status is '%v%s%v%v'%v\n",
		constants.Ansi_Bright_Green,
		constants.Underlining,
		appStatus,
		constants.Ansi_Reset,
		constants.Ansi_Bright_Green,
		constants.Ansi_Reset,
	)
	fmt.Printf(
		"%vIRP module, address %v%s:%d%v\n",
		constants.Ansi_Bright_Green,
		constants.Ansi_Dark_Gray,
		cfg.GetIrp().Host,
		cfg.GetIrp().Port,
		constants.Ansi_Reset,
	)
	fmt.Printf(
		"%vRules for incident handling %v%s%v\n",
		constants.Ansi_Bright_Green,
		constants.Ansi_Dark_Gray,
		path.Join(cfg.GetRulesProcMsgForMisp().Directory, cfg.GetRulesProcMsgForMisp().File),
		constants.Ansi_Reset,
	)
	fmt.Printf(
		"%vFile Sqlite3 %v%s%v\n",
		constants.Ansi_Bright_Green,
		constants.Ansi_Dark_Gray,
		path.Join(cfg.GetRulesProcMsgForMisp().Directory, cfg.GetRulesProcMsgForMisp().File),
		constants.Ansi_Reset,
	)
	fmt.Printf(
		"%vKafka module, address %v%s:%d%v%v, topics: %v%s%v\n",
		constants.Ansi_Bright_Green,
		constants.Ansi_Dark_Gray,
		cfg.GetKafka().Host,
		cfg.GetKafka().Port,
		constants.Ansi_Reset,
		constants.Ansi_Bright_Green,
		constants.Ansi_Dark_Gray,
		strings.Join(topics, ", "),
		constants.Ansi_Reset,
	)
	fmt.Printf(
		"%vNATS module, address %v%s:%d%v%v, subscriptions: %v%s%v\n",
		constants.Ansi_Bright_Green,
		constants.Ansi_Dark_Gray,
		cfg.Get().Nats.Host,
		cfg.Get().Nats.Port,
		constants.Ansi_Reset,
		constants.Ansi_Bright_Green,
		constants.Ansi_Dark_Gray,
		strings.Join(subscriptions, ", "),
		constants.Ansi_Reset,
	)
	fmt.Printf(
		"%vService monitor server is %v%s%v:\n",
		constants.Ansi_Bright_Green,
		constants.Ansi_Reset,
		serviceMonitorStatus,
		constants.Ansi_Bright_Green,
	)
	fmt.Print(profiling)
	fmt.Print(metrics)

	return msg
}
