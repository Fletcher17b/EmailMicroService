package main

import (
	"context"
	"emailservice/internal"
	"emailservice/internal/broker"
	"emailservice/internal/config"
	"emailservice/internal/logger"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {

	appconfig, err := config.Mainloader()
	if err != nil {
		log.Fatal(err)
	}

	logger := logger.New(appconfig.Environment, appconfig.LogLevel)

	rabbitmq, err := broker.NewRabbitMQ(
		appconfig.Brokerconfig.URL,
		appconfig.Brokerconfig.Exchange,
		logger,
	)
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	defer rabbitmq.Close()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	deliveries, err := rabbitmq.Consume()
	if err != nil {
		logger.Error(err.Error())
		os.Exit(1)
	}
	WorkerPool := internal.NewWorkerPool(rabbitmq.Channel, deliveries, &appconfig.Stmpconfig, logger, 50)

	go WorkerPool.Start(ctx, true)
	<-ctx.Done()
}
