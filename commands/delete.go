package commands

import (
	"database/sql"
	"fmt"

	"stagelogboek/database"
)

func Delete(db *sql.DB, id int) {

	err := database.DeleteLog(db, id)

	if err != nil {
		fmt.Println("FOUT:", err)
		return
	}

	fmt.Println("Logregel succesvol verwijderd!")
}
