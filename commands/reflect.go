package commands

import (
	"bufio"
	"database/sql"
	"fmt"
	"os"
	"strings"

	"stagelogboek/database"
)

func Reflect(db *sql.DB) {

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Weeknummer: ")

	var weeknummer int
	fmt.Scanln(&weeknummer)

	fmt.Println()
	fmt.Println("Weekreflectie gestart")
	fmt.Println()

	// Vraag 1

	dag, minuten, err := database.GetDayWithMostMinutes(db)

	if err == nil {

		vraag := fmt.Sprintf(
			"Je hebt %d minuten gewerkt op %s. Wat heb je op deze dag geleerd?",
			minuten,
			dag,
		)

		fmt.Println("Vraag 1:")
		fmt.Println(vraag)

		antwoord, _ := reader.ReadString('\n')
		antwoord = strings.TrimSpace(antwoord)

		err = database.AddReflection(
			db,
			weeknummer,
			vraag,
			antwoord,
		)

		if err != nil {
			fmt.Println(err)
		}
	}

	fmt.Println()

	// Vraag 2

	leerdoel, aantal, err := database.GetMostUsedGoal(db)

	if err == nil {

		vraag := fmt.Sprintf(
			"Het leerdoel '%s' kwam %d keer voor. Waarom heb je hier zoveel tijd aan besteed?",
			leerdoel,
			aantal,
		)

		fmt.Println("Vraag 2:")
		fmt.Println(vraag)

		antwoord, _ := reader.ReadString('\n')
		antwoord = strings.TrimSpace(antwoord)

		err = database.AddReflection(
			db,
			weeknummer,
			vraag,
			antwoord,
		)

		if err != nil {
			fmt.Println(err)
		}
	}

	fmt.Println()

	// Vraag 3

	titel, err := database.GetLatestLogTitle(db)

	if err == nil {

		vraag := fmt.Sprintf(
			"Bij de activiteit '%s', wat heb je geleerd en wat zou je volgende keer anders doen?",
			titel,
		)

		fmt.Println("Vraag 3:")
		fmt.Println(vraag)

		antwoord, _ := reader.ReadString('\n')
		antwoord = strings.TrimSpace(antwoord)

		err = database.AddReflection(
			db,
			weeknummer,
			vraag,
			antwoord,
		)

		if err != nil {
			fmt.Println(err)
		}
	}

	fmt.Println()
	fmt.Println("✅ Reflectie succesvol opgeslagen!")
}
