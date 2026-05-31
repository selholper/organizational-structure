package main

import (
	"context"
	"database/sql"
	"flag"

	"organizational-structure/internal/core/config"
	"organizational-structure/internal/core/logger"
	"organizational-structure/migrations"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"go.uber.org/zap"
)

func main() {
	flag.Parse()
	command := flag.Arg(0)
	if command == "" {
		command = "up"
	}

	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	log, err := logger.New(cfg.LogLevel)
	if err != nil {
		panic(err)
	}
	defer func() { _ = log.Sync() }()

	db, err := sql.Open("pgx", cfg.Database.DSN())
	if err != nil {
		log.Fatal("failed to open database: " + err.Error())
	}
	defer func() { _ = db.Close() }()

	goose.SetBaseFS(migrations.FS)

	if err = goose.SetDialect("postgres"); err != nil {
		log.Fatal("failed to set dialect: " + err.Error())
	}

	args := flag.Args()
	var extra []string
	if len(args) > 1 {
		extra = args[1:]
	}

	if err = goose.RunContext(context.Background(), command, db, ".", extra...); err != nil {
		log.Fatal(
			"goose command failed",
			zap.String("command", command),
			zap.Error(err),
		)
	}
}
