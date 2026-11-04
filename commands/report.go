package commands

import (
	"database/sql"
	"fmt"
	"os"
)

func GetMonthName(maand int) string {

	maanden := map[int]string{
		1:  "januari",
		2:  "februari",
		3:  "maart",
		4:  "april",
		5:  "mei",
		6:  "juni",
		7:  "juli",
		8:  "augustus",
		9:  "september",
		10: "oktober",
		11: "november",
		12: "december",
	}

	return maanden[maand]
}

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

	bestandsnaam := fmt.Sprintf(
		"reports/%s dagrapport.txt",
		datum,
	)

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
		"reports/week %d weekrapport.txt",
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

func MonthReport(db *sql.DB, maand int) {
	maandNaam := GetMonthName(maand)

	bestandsnaam := fmt.Sprintf(
		"reports/%s maandrapport.txt",
		maandNaam,
	)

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
    WHERE substr(datum, 4, 2) = ?
    GROUP BY leerdoel
    ORDER BY SUM(duur_minuten) DESC
`, fmt.Sprintf("%02d", maand))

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
