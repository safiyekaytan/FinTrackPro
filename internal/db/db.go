package main

import (
	"fmt"

	_ "github.com/denisenkom/go-mssqldb"
	"github.com/jmoiron/sqlx"
)

func NewDB(cfg Config) (*sqlx.DB, error) {
	conn := fmt.Sprintf("sqlserver://%s:%s@%s:%s?database=%s",
		cfg.MSSQLUser, cfg.MSSQLPassword, cfg.MSSQLServer, cfg.MSSQLPort, cfg.MSSQLDatabase)

	db, err := sqlx.Connect("sqlserver", conn)
	if err != nil {
		return nil, err
	}
	// connection pool tuning
	db.SetMaxOpenConns(50)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(60 * 5 * 1e9) // 5 minutes
	return db, nil
}
