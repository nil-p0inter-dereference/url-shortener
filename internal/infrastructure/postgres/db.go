package postgres

import (
	"database/sql"

	_ "github.com/lib/pq"
)

func New(dsn string) (*sql.DB, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	if err = db.Ping(); err != nil {
		return nil, err
	}
	if err := ensureDatabaseSetup(db); err != nil {
		return nil, err
	}
	return db, nil
}

func ensureDatabaseSetup(db *sql.DB) error {
	_, err := db.Exec(`
        CREATE TABLE IF NOT EXISTS users (
            id SERIAL PRIMARY KEY,
            uid TEXT
        )`)
	if err != nil {
		return err
	}
	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS urls (
            id SERIAL PRIMARY KEY,
            short_url TEXT UNIQUE NOT NULL,
            long_url TEXT NOT NULL,
            created TIMESTAMP WITHOUT TIME ZONE DEFAULT CURRENT_TIMESTAMP,
            deleted TIMESTAMP WITHOUT TIME ZONE
        )`)
	if err != nil {
		return err
	}
	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS url_to_user (
            id SERIAL PRIMARY KEY,
            user_id INTEGER REFERENCES users(id),
            urls_id INTEGER REFERENCES urls(id)
        )`)
	if err != nil {
		return err
	}
	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS shortener_keys (
            id INTEGER PRIMARY KEY CHECK (id = 1),
            mac_key BYTEA NOT NULL
        )`)
	if err != nil {
		return err
	}
	_, err = db.Exec(`CREATE INDEX IF NOT EXISTS idx_users_uid ON users(uid)`)
	if err != nil {
		return err
	}
	_, err = db.Exec(`CREATE INDEX IF NOT EXISTS idx_urls_short_url ON urls(short_url)`)
	if err != nil {
		return err
	}
	return nil
}
