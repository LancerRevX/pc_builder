package database

import (
	"database/sql"

	_ "github.com/jackc/pgx/v5/stdlib"
)

var Db *sql.DB

func Connect() error {
	var err error
	Db, err = sql.Open("pgx", "postgresql://postgres:postgres@localhost/pc_builder")
	if err != nil {
		return err
	}
	return nil
}

func Close() {
	Db.Close()
}
