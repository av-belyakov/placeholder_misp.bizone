package dicontainer

// DiContainer DI контейнер
type DiContainer struct {
	rules        RulesHandler
	logger       Logger
	dbLogger     DbLogger
	configer     Configer
	simpleLogger SimpleLogger

	irpConnecter        IrpConnecter
	natsConnecter       NatsConnecter
	mispConnecter       MispConnecter
	kafkaConnecter      KafkaConnecter
	prometheusConnecter PrometheusConnecter

	rootDir string
}
