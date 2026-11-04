package commands

import (
	"database/sql"
	"fmt"

	"stagelogboek/database"
)

func ClearReflections(db *sql.DB) {

	err := database.DeleteAllReflections(db)

	if err != nil {
		fmt.Println("FOUT:", err)
		return
	}

	fmt.Println("✅ Alle reflecties verwijderd!")
}
