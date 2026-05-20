package main

import (
	"context"
	"github.com/fidesy-pay/alerts-service/internal/app"
	"github.com/fidesy-pay/alerts-service/internal/config"
	alertsservice "github.com/fidesy-pay/alerts-service/internal/pkg/alerts-service"
	"github.com/fidesy-pay/alerts-service/internal/pkg/consumers"
	"github.com/fidesy-pay/alerts-service/internal/pkg/telegrambot"
	"github.com/fidesy/sdk/common/grpc"
	"github.com/fidesy/sdk/common/kafka"
	"github.com/fidesy/sdk/common/logger"
	"log"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	ctx, cancel := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGINT,
		syscall.SIGQUIT,
		syscall.SIGTERM,
	)
	defer cancel()

	err := config.Init()
	if err != nil {
		log.Fatalf("config.Init: %v", err)
	}

	server, err := grpc.NewServer(
		grpc.WithPort(os.Getenv("GRPC_PORT")),
		grpc.WithMetricsPort(os.Getenv("METRICS_PORT")),
		grpc.WithDomainNameService(ctx, "domain-name-service:10000"),
		grpc.WithGraylog("graylog:5555"),
		grpc.WithTracer("http://jaeger:14268/api/traces"),
	)
	if err != nil {
		log.Fatalf("grpc.NewServer: %v", err)
	}

	telegramBot := telegrambot.New()

	alertsService := alertsservice.New(telegramBot)

	err = kafka.RegisterConsumer(
		ctx,
		consumers.NewInvoiceConsumer(alertsService),
		config.Get(config.KafkaBrokers).([]string),
		"invoices-json",
	)
	if err != nil {
		log.Fatalf("kafka.RegisterConsumer: %v", err)
	}

	impl := app.New()

	err = server.Run(ctx, impl)
	if err != nil {
		logger.Fatalf("app.Run: %v", err)
	}
}
