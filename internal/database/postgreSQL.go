package database

import (
	"database/sql"

	_ "github.com/lib/pq"
)

func ConnectPostgreSQL() (*sql.DB, error) {
	connStr := "host=db port=5432 user=postgres password=Quan_520999 dbname=vinfast_go sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}
	if err := db.Ping(); err != nil {
		return nil, err
	}
	return db, nil
}
