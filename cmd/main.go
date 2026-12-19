package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ferdian3456/mandorku-be/services"
	"github.com/ferdian3456/mandorku-be/shared"
	"github.com/gofiber/fiber/v3"
	fiberrecover "github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/gofiber/fiber/v3/middleware/requestid"
	"go.uber.org/zap"
)

func main() {
	time.Local = time.UTC

	koanf := shared.NewKoanf()
	log := shared.NewZap(koanf)

	initCtx, initCancel := context.WithTimeout(context.Background(), 30*time.Second)
	pg := shared.NewPostgresqlPool(initCtx, koanf, log)
	rds := shared.NewRedisClient(initCtx, koanf, log)
	s3 := shared.NewMinioClient(initCtx, koanf, log)
	initCancel()

	app := shared.NewFiber()
	app.Use(requestid.New())
	app.Use(shared.RequestLoggerMiddleware(log))
	app.Use(fiberrecover.New(fiberrecover.Config{
		PanicHandler: shared.PanicHandler},
	))

	deps := services.Deps{Pg: pg, Redis: rds, S3: s3, Config: koanf, Log: log}
	registry := services.Wire(deps)
	services.RegisterRoutes(app, registry, deps)

	addr := koanf.String("GO_SERVER")
	if addr == "" {
		addr = ":3000"
	}

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- app.Listen(addr, fiber.ListenConfig{DisableStartupMessage: true})
	}()
	log.Info("Server is running", zap.String("addr", addr))

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	select {
	case err := <-serverErr:
		if err != nil {
			log.Fatal("Server stopped unexpectedly", zap.Error(err))
		}
	case <-stop:
		log.Info("Got stop signal")
	}

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := app.ShutdownWithContext(shutdownCtx); err != nil {
		log.Warn("Timeout, forced kill", zap.Error(err))
		_ = log.Sync()
		os.Exit(1)
	}

	pg.Close()
	if err := rds.Close(); err != nil {
		log.Warn("Failed to close redis client", zap.Error(err))
	}

	log.Info("Server has shut down gracefully")
	_ = log.Sync()
}
