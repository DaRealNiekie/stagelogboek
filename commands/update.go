package commands

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"strings"

	"stagelogboek/database"
)

func Update(db *sql.DB, id int) {

	log, err := database.GetLogByID(db, id)

	if err != nil {
		fmt.Println("Logregel niet gevonden.")
		return
	}

	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Huidige titel:", log.Titel)
	fmt.Print("Nieuwe titel: ")

	titel, _ := reader.ReadString('\n')
	titel = strings.TrimSpace(titel)

	if titel != "" {
		log.Titel = titel
	}

	fmt.Println("Huidige beschrijving:", log.Beschrijving)
	fmt.Print("Nieuwe beschrijving: ")

	beschrijving, _ := reader.ReadString('\n')
	beschrijving = strings.TrimSpace(beschrijving)

	if beschrijving != "" {
		log.Beschrijving = beschrijving
	}

	fmt.Print("Nieuwe duur in minuten: ")

	duurText, _ := reader.ReadString('\n')
	duurText = strings.TrimSpace(duurText)

	if duurText != "" {
		duur, err := strconv.Atoi(duurText)

		if err != nil {
			fmt.Println("Ongeldige duur.")
			return
		}

		log.DuurMinuten = duur
	}

	err = database.UpdateLog(db, log)

	if err != nil {
		fmt.Println(err)
		return
	}

	fmt.Println("Logregel succesvol bijgewerkt!")
}
