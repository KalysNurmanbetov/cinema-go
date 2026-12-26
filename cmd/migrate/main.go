package main

import (
	"cinema/internal/config"
	"cinema/internal/logger"
	"database/sql"
	"flag"
	"fmt"
	"log/slog"
	"os"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

const MIGRATION_PATH = "migrations"

func main() {
	cfg := config.MustLoad()
	logger.Init(config.Dev)

	db, err := setUp(cfg.Postgres)
	if err != nil {
		os.Exit(1)
	}
	defer db.Close()

	cmd := flag.Arg(0)

	goose.SetSequential(true)

	migrationPath, ok := os.LookupEnv("MIGRATION_PATH")
	if !ok {
		migrationPath = "migrations"
	}

	switch cmd {
	case "up":
		err = goose.Up(db, migrationPath)
	case "down":
		err = goose.Down(db, migrationPath)
	case "status":
		err = goose.Status(db, migrationPath)
	case "create":
		err = goose.Create(db, migrationPath, flag.Arg(1), "sql")
	}

	if err != nil {
		slog.Error(fmt.Sprintf(`goose comand "%s" is failed`, cmd), "err", err)
	}

}

func setUp(p config.Postgres) (*sql.DB, error) {

	if err := goose.SetDialect("postgres"); err != nil {
		slog.Error("goose init is failed:", "err", err)
		return nil, err
	}

	db, err := sql.Open("pgx", p.DNS())
	if err != nil {
		slog.Error("open database is failed:", "err", err)
	}
	return db, err
}
