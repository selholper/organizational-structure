package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"

	"organizational-structure/internal/core/app"
	"organizational-structure/internal/core/config"
	"organizational-structure/internal/core/database"
	"organizational-structure/internal/core/logger"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log, err := logger.New(cfg.LogLevel)
	if err != nil {
		panic(err)
	}
	defer func() { _ = log.Sync() }()

	db, err := database.NewPostgres(&cfg.Database)
	if err != nil {
		log.Fatal("failed to connect to database: " + err.Error())
	}

	application := app.New(cfg, log, db)

	go func() {
		if err = application.Run(); err != nil {
			log.Fatal("server error: " + err.Error())
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err = application.Shutdown(ctx); err != nil {
		log.Error("graceful shutdown failed: " + err.Error())
	}
}
