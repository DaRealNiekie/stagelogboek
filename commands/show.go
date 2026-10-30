package commands

import (
	"database/sql"
	"fmt"

	"stagelogboek/database"
)

func Show(db *sql.DB, id int) {

	log, err := database.GetLogByID(db, id)

	if err != nil {
		fmt.Println("Logregel niet gevonden.")
		return
	}

	fmt.Println("ID:", log.ID)
	fmt.Println("Datum:", log.Datum)
	fmt.Println("Titel:", log.Titel)
	fmt.Println("Beschrijving:", log.Beschrijving)
	fmt.Println("Leerdoel:", log.Leerdoel)
	fmt.Println("Duur:", log.DuurMinuten)
}
