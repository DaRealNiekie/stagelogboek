package commands

import (
	"database/sql"
	"fmt"
)

func ShowReflections(db *sql.DB) {

	rows, err := db.Query(`
		SELECT
			id,
			weeknummer,
			vraag,
			antwoord
		FROM reflecties
		ORDER BY weeknummer DESC, id ASC
	`)

	if err != nil {
		fmt.Println("FOUT:", err)
		return
	}

	defer rows.Close()

	fmt.Println("====================================")
	fmt.Println("REFLECTIES")
	fmt.Println("====================================")

	for rows.Next() {

		var id int
		var weeknummer int
		var vraag string
		var antwoord string

		err := rows.Scan(
			&id,
			&weeknummer,
			&vraag,
			&antwoord,
		)

		if err != nil {
			fmt.Println("FOUT:", err)
			return
		}

		fmt.Println()
		fmt.Println("ID:", id)
		fmt.Println("Week:", weeknummer)
		fmt.Println("Vraag:", vraag)
		fmt.Println("Antwoord:", antwoord)
		fmt.Println("------------------------------------")
	}
}
