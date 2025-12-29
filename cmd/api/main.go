package main

import (
	"backend_go_course/cmd/application"
	"backend_go_course/internal/env"
	"context"
	"log/slog"
	"os"

	"github.com/jackc/pgx/v5"
)

func main() {
	ctx := context.Background()

	cfg := application.Config{
		Addr: ":8080",
		DB: application.DbConfig{
			DNS: env.GetValue("DB_CONN_STRING", "host=localhost port=5432 user=postgres password=postgres dbname=ecom_backend_db sslmode=disable"),
		},
	}

	// Logger
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// database
	conn, err := pgx.Connect(ctx, cfg.DB.DNS)
	if err != nil {
		panic(err)
	}

	defer conn.Close(ctx)

	logger.Info("connected to databse", "dsn", cfg.DB.DNS)

	api := application.Application{Config: cfg, Db: conn}

	if err := api.Run(api.Mount()); err != nil {
		slog.Error("server failed to start", "error", err)
		os.Exit(1)
	}
}
