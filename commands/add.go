package commands

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"strings"

	"stagelogboek/database"
	"stagelogboek/models"
)

func Add(db *sql.DB) {
	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Datum (DD-MM-YYYY): ")
	datum, _ := reader.ReadString('\n')

	fmt.Print("Titel: ")
	titel, _ := reader.ReadString('\n')

	fmt.Print("Beschrijving: ")
	beschrijving, _ := reader.ReadString('\n')

	fmt.Print("Leerdoel: ")
	leerdoel, _ := reader.ReadString('\n')

	fmt.Print("Duur in minuten: ")
	duurText, _ := reader.ReadString('\n')

	// Spaties en newlines verwijderen
	datum = strings.TrimSpace(datum)
	titel = strings.TrimSpace(titel)
	beschrijving = strings.TrimSpace(beschrijving)
	leerdoel = strings.TrimSpace(leerdoel)
	duurText = strings.TrimSpace(duurText)

	// Duur omzetten naar een getal
	duur, err := strconv.Atoi(duurText)
	if err != nil {
		fmt.Println("FOUT: duur moet een getal zijn")
		return
	}

	// Logregel aanmaken
	log := models.Log{
		Datum:        datum,
		Titel:        titel,
		Beschrijving: beschrijving,
		Leerdoel:     leerdoel,
		DuurMinuten:  duur,
	}

	// Logregel controleren
	err = ValidateLog(log)
	if err != nil {
		fmt.Println("FOUT:", err)
		return
	}

	// Opslaan in database
	err = database.AddLog(db, log)
	if err != nil {
		fmt.Println("FOUT:", err)
		return
	}

	fmt.Println("✅ Logregel succesvol opgeslagen!")
}

// Controleert of de logregel geldig is
func ValidateLog(log models.Log) error {
	if log.Titel == "" {
		return fmt.Errorf("titel mag niet leeg zijn")
	}

	if log.Beschrijving == "" {
		return fmt.Errorf("beschrijving mag niet leeg zijn")
	}

	if log.Leerdoel == "" {
		return fmt.Errorf("leerdoel mag niet leeg zijn")
	}

	if log.DuurMinuten <= 0 {
		return fmt.Errorf("duur moet groter zijn dan 0")
	}

	return nil
}
