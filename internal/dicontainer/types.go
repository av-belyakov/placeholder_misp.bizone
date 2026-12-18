package dicontainer

// DiContainer DI контейнер
type DiContainer struct {
	logger       Logger
	configer     Configer
	simpleLogger SimpleLogger

	dbLogger            DbLogger
	irpConnecter        IrpConnecter
	natsConnecter       NatsConnecter
	mispConnecter       MispConnecter
	kafkaConnecter      KafkaConnecter
	prometheusConnecter PrometheusConnecter

	rootDir string
}
