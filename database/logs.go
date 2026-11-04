package database

import (
	"database/sql"
	"stagelogboek/models"
)

func AddLog(db *sql.DB, log models.Log) error {

	query := `
	INSERT INTO logs (
		datum,
		titel,
		beschrijving,
		leerdoel,
		duur_minuten
	)
	VALUES (?, ?, ?, ?, ?)
	`

	_, err := db.Exec(
		query,
		log.Datum,
		log.Titel,
		log.Beschrijving,
		log.Leerdoel,
		log.DuurMinuten,
	)

	return err
}

func GetLogByID(db *sql.DB, id int) (models.Log, error) {

	var log models.Log

	query := `
	SELECT
		id,
		datum,
		titel,
		beschrijving,
		leerdoel,
		duur_minuten
	FROM logs
	WHERE id = ?
	`

	err := db.QueryRow(query, id).Scan(
		&log.ID,
		&log.Datum,
		&log.Titel,
		&log.Beschrijving,
		&log.Leerdoel,
		&log.DuurMinuten,
	)

	return log, err
}

func DeleteLog(db *sql.DB, id int) error {

	query := `
	DELETE FROM logs
	WHERE id = ?
	`

	_, err := db.Exec(query, id)

	return err
}

func UpdateLog(db *sql.DB, log models.Log) error {

	query := `
	UPDATE logs
	SET
		datum = ?,
		titel = ?,
		beschrijving = ?,
		leerdoel = ?,
		duur_minuten = ?
	WHERE id = ?
	`

	_, err := db.Exec(
		query,
		log.Datum,
		log.Titel,
		log.Beschrijving,
		log.Leerdoel,
		log.DuurMinuten,
		log.ID,
	)

	return err
}

func GetDayWithMostMinutes(db *sql.DB) (string, int, error) {

	query := `
	SELECT
		datum,
		SUM(duur_minuten) as totaal
	FROM logs
	GROUP BY datum
	ORDER BY totaal DESC
	LIMIT 1
	`

	var datum string
	var totaal int

	err := db.QueryRow(query).Scan(
		&datum,
		&totaal,
	)

	return datum, totaal, err
}

func GetMostUsedGoal(db *sql.DB) (string, int, error) {

	query := `
	SELECT
		leerdoel,
		COUNT(*)
	FROM logs
	GROUP BY leerdoel
	ORDER BY COUNT(*) DESC
	LIMIT 1
	`

	var leerdoel string
	var aantal int

	err := db.QueryRow(query).Scan(
		&leerdoel,
		&aantal,
	)

	return leerdoel, aantal, err
}

func GetLatestLogTitle(db *sql.DB) (string, error) {

	query := `
	SELECT titel
	FROM logs
	ORDER BY id DESC
	LIMIT 1
	`

	var titel string

	err := db.QueryRow(query).Scan(&titel)

	return titel, err
}

func AddReflection(
	db *sql.DB,
	weeknummer int,
	vraag string,
	antwoord string,
) error {

	query := `
	INSERT INTO reflecties (
		weeknummer,
		vraag,
		antwoord
	)
	VALUES (?, ?, ?)
	`

	_, err := db.Exec(
		query,
		weeknummer,
		vraag,
		antwoord,
	)

	return err
}

func DeleteAllReflections(db *sql.DB) error {

	query := `
	DELETE FROM reflecties
	`

	_, err := db.Exec(query)

	return err
}
