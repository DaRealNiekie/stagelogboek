package commands

import (
	"database/sql"
	"fmt"
)

func List(db *sql.DB) {

	rows, err := db.Query(`
		SELECT
			id,
			datum,
			titel,
			beschrijving,
			leerdoel,
			duur_minuten
		FROM logs
		ORDER BY id
	`)

	if err != nil {
		fmt.Println("FOUT:", err)
		return
	}

	defer rows.Close()

	fmt.Println("--------------------------------------------------")
	fmt.Println("ID | DATUM | TITEL | LEERDOEL | DUUR")
	fmt.Println("--------------------------------------------------")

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
			fmt.Println("FOUT:", err)
			return
		}

		fmt.Printf(
			"%d | %s | %s | %s | %d min\n",
			id,
			datum,
			titel,
			leerdoel,
			duur,
		)
	}

}
