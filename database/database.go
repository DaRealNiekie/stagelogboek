package database

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

// OpenDatabase opent de SQLite database.
func OpenDatabase() (*sql.DB, error) {
	db, err := sql.Open("sqlite", "stagelogboek.db")

	if err != nil {
		return nil, err
	}

	return db, nil
}

// CreateTables maakt alle benodigde tabellen aan.
func CreateTables(db *sql.DB) error {
	logsTable := `
	CREATE TABLE IF NOT EXISTS logs (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		datum TEXT NOT NULL,
		titel TEXT NOT NULL,
		beschrijving TEXT NOT NULL,
		leerdoel TEXT NOT NULL,
		duur_minuten INTEGER NOT NULL
	);
	`

	reflectiesTable := `
	CREATE TABLE IF NOT EXISTS reflecties (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		weeknummer INTEGER NOT NULL,
		vraag TEXT NOT NULL,
		antwoord TEXT NOT NULL
	);
	`

	reportsTable := `
	CREATE TABLE IF NOT EXISTS reports (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		titel TEXT NOT NULL,
		type TEXT NOT NULL,
		bestandspad TEXT NOT NULL,
		aangemaakt TEXT NOT NULL
	);
	`

	_, err := db.Exec(logsTable)
	if err != nil {
		return fmt.Errorf("fout bij maken logs tabel: %w", err)
	}

	_, err = db.Exec(reflectiesTable)
	if err != nil {
		return fmt.Errorf("fout bij maken reflecties tabel: %w", err)
	}

	_, err = db.Exec(reportsTable)
	if err != nil {
		return fmt.Errorf("fout bij maken reports tabel: %w", err)
	}

	return nil
}
