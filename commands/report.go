package commands

import (
	"database/sql"
	"fmt"
	"os"
)

func DayReport(db *sql.DB, datum string) {

	rows, err := db.Query(`
		SELECT
			titel,
			beschrijving,
			leerdoel,
			duur_minuten
		FROM logs
		WHERE datum = ?
	`, datum)

	if err != nil {
		fmt.Println(err)
		return
	}

	defer rows.Close()

	bestandsnaam := "reports/dagrapport-" + datum + ".txt"

	file, err := os.Create(bestandsnaam)

	if err != nil {
		fmt.Println(err)
		return
	}

	defer file.Close()

	fmt.Fprintln(file, "DAGRAPPORT")
	fmt.Fprintln(file, "Datum:", datum)
	fmt.Fprintln(file)

	totaal := 0

	for rows.Next() {

		var titel string
		var beschrijving string
		var leerdoel string
		var duur int

		rows.Scan(
			&titel,
			&beschrijving,
			&leerdoel,
			&duur,
		)

		fmt.Fprintln(file, "Titel:", titel)
		fmt.Fprintln(file, "Beschrijving:", beschrijving)
		fmt.Fprintln(file, "Leerdoel:", leerdoel)
		fmt.Fprintln(file, "Duur:", duur)
		fmt.Fprintln(file)

		totaal += duur
	}

	fmt.Fprintln(file)
	fmt.Fprintln(file, "Totaal minuten:", totaal)

	fmt.Println("Dagrapport opgeslagen:", bestandsnaam)
}

func WeekReport(db *sql.DB, weeknummer int) {

	bestandsnaam := fmt.Sprintf(
		"reports/weekrapport-week-%d.txt",
		weeknummer,
	)

	file, err := os.Create(bestandsnaam)

	if err != nil {
		fmt.Println(err)
		return
	}

	defer file.Close()

	fmt.Fprintln(file, "====================================")
	fmt.Fprintln(file, "WEEKRAPPORT")
	fmt.Fprintln(file, "====================================")
	fmt.Fprintln(file)
	fmt.Fprintln(file, "Week:", weeknummer)
	fmt.Fprintln(file)

	// Logregels

	fmt.Fprintln(file, "LOGREGELS")
	fmt.Fprintln(file, "------------------------------------")

	rows, err := db.Query(`
		SELECT
			id,
			datum,
			titel,
			beschrijving,
			leerdoel,
			duur_minuten
		FROM logs
		ORDER BY datum
	`)

	if err != nil {
		fmt.Println(err)
		return
	}

	defer rows.Close()

	totaalMinuten := 0

	for rows.Next() {

		var id int
		var datum string
		var titel string
		var beschrijving string
		var leerdoel string
		var duur int

		err := rows.Scan(
			&id,
			&datum,
			&titel,
			&beschrijving,
			&leerdoel,
			&duur,
		)

		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Fprintln(file, "ID:", id)
		fmt.Fprintln(file, "Datum:", datum)
		fmt.Fprintln(file, "Titel:", titel)
		fmt.Fprintln(file, "Beschrijving:", beschrijving)
		fmt.Fprintln(file, "Leerdoel:", leerdoel)
		fmt.Fprintln(file, "Duur:", duur)
		fmt.Fprintln(file)

		totaalMinuten += duur
	}

	fmt.Fprintln(file)
	fmt.Fprintln(file, "Totaal minuten:", totaalMinuten)
	fmt.Fprintln(file)

	// Reflecties

	fmt.Fprintln(file, "REFLECTIES")
	fmt.Fprintln(file, "------------------------------------")

	reflecties, err := db.Query(`
		SELECT
			vraag,
			antwoord
		FROM reflecties
		WHERE weeknummer = ?
	`, weeknummer)

	if err != nil {
		fmt.Println(err)
		return
	}

	defer reflecties.Close()

	for reflecties.Next() {

		var vraag string
		var antwoord string

		reflecties.Scan(
			&vraag,
			&antwoord,
		)

		fmt.Fprintln(file, "Vraag:")
		fmt.Fprintln(file, vraag)
		fmt.Fprintln(file)

		fmt.Fprintln(file, "Antwoord:")
		fmt.Fprintln(file, antwoord)
		fmt.Fprintln(file)

		fmt.Fprintln(file, "------------------------------------")
	}

	fmt.Println("Weekrapport opgeslagen:", bestandsnaam)
}

func MonthReport(db *sql.DB) {

	bestandsnaam := "reports/maandrapport.txt"

	file, err := os.Create(bestandsnaam)

	if err != nil {
		fmt.Println(err)
		return
	}

	defer file.Close()

	fmt.Fprintln(file, "====================================")
	fmt.Fprintln(file, "MAANDRAPPORT")
	fmt.Fprintln(file, "====================================")
	fmt.Fprintln(file)

	// Leerdoelen overzicht

	fmt.Fprintln(file, "LEERDOELEN")
	fmt.Fprintln(file, "------------------------------------")

	rows, err := db.Query(`
		SELECT
			leerdoel,
			SUM(duur_minuten)
		FROM logs
		GROUP BY leerdoel
		ORDER BY SUM(duur_minuten) DESC
	`)

	if err != nil {
		fmt.Println(err)
		return
	}

	defer rows.Close()

	for rows.Next() {

		var leerdoel string
		var totaal int

		err := rows.Scan(
			&leerdoel,
			&totaal,
		)

		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Fprintf(
			file,
			"%s: %d minuten\n",
			leerdoel,
			totaal,
		)
	}

	fmt.Fprintln(file)
	fmt.Fprintln(file, "REFLECTIEWEKEN")
	fmt.Fprintln(file, "------------------------------------")

	reflecties, err := db.Query(`
		SELECT DISTINCT weeknummer
		FROM reflecties
		ORDER BY weeknummer
	`)

	if err != nil {
		fmt.Println(err)
		return
	}

	defer reflecties.Close()

	for reflecties.Next() {

		var weeknummer int

		err := reflecties.Scan(&weeknummer)

		if err != nil {
			fmt.Println(err)
			return
		}

		fmt.Fprintf(
			file,
			"Week %d: Reflectie aanwezig\n",
			weeknummer,
		)
	}

	fmt.Println("Maandrapport opgeslagen:", bestandsnaam)
}
