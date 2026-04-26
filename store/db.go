package store

import (
	"database/sql"
	"pulseapi/config"

	_ "github.com/lib/pq"
)

func Connect() (*sql.DB, error) {
	db, err := sql.Open("postgres", config.DBUrl)
	if err != nil {
		return nil, err
	}
	err = db.Ping()
	if err != nil {
		return nil, err
	}
	return db, nil
}

func CreateTables(db *sql.DB) error {
	_, err := db.Exec("CREATE TABLE IF NOT EXISTS targets ( id SERIAL PRIMARY KEY, url TEXT NOT NULL, name TEXT NOT NULL, created_at TIMESTAMP DEFAULT NOW() )")
	if err != nil {
		return err
	}

	_, err = db.Exec("CREATE TABLE IF NOT EXISTS check_results ( id SERIAL PRIMARY KEY, target_id INTEGER REFERENCES targets(id), status TEXT NOT NULL, response_time_ms BIGINT, checked_at TIMESTAMP DEFAULT NOW() )")
	if err != nil {
		return err
	}
	return nil
}
