package store

import (
	"database/sql"
	"log"
	"os"
)

// MustMigrate ensures the schema is applied or crashes early.
func MustMigrate(db *sql.DB) {
	sqlBytes, err := os.ReadFile("db/migrations/001_init.sql")
	if err != nil {
		log.Fatalf("read migration: %v", err)
	}
	if _, err := db.Exec(string(sqlBytes)); err != nil {
		log.Fatalf("apply migration: %v", err)
	}
}
