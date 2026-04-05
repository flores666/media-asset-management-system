package db

import (
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/jmoiron/sqlx"
)

func NewStorage(driverName, connString string) (*sqlx.DB, error) {
	config, err := pgx.ParseConfig(connString)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}

	config.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol

	conStr := stdlib.RegisterConnConfig(config)

	db, err := sqlx.Open(driverName, conStr)
	if err != nil {
		return nil, fmt.Errorf("%w", err)
	}

	var version string
	if err = db.QueryRow("SELECT version()").Scan(&version); err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	return db, nil
}
