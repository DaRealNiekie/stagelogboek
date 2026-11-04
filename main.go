package main

import (
	"fmt"
	"os"
	"strconv"

	"stagelogboek/commands"
	"stagelogboek/database"
)

func main() {

	if len(os.Args) < 2 {
		fmt.Println("Gebruik: stagelogboek <commando>")
		return
	}

	command := os.Args[1]

	db, err := database.OpenDatabase()

	if err != nil {
		fmt.Println(err)
		return
	}

	defer db.Close()

	err = database.CreateTables(db)

	if err != nil {
		fmt.Println(err)
		return
	}

	switch command {

	case "help":
		commands.Help()

	case "add":
		commands.Add(db)

	case "list":
		commands.List(db)

	case "show":

		if len(os.Args) < 3 {
			fmt.Println("Gebruik: go run . show <id>")
			return
		}

		id, err := strconv.Atoi(os.Args[2])

		if err != nil {
			fmt.Println("ID moet een getal zijn.")
			return
		}

		commands.Show(db, id)

	case "delete":

		if len(os.Args) < 3 {
			fmt.Println("Gebruik: go run . delete <id>")
			return
		}

		id, err := strconv.Atoi(os.Args[2])

		if err != nil {
			fmt.Println("ID moet een getal zijn.")
			return
		}

		commands.Delete(db, id)

	case "update":

		if len(os.Args) < 3 {
			fmt.Println("Gebruik: go run . update <id>")
			return
		}

		id, err := strconv.Atoi(os.Args[2])

		if err != nil {
			fmt.Println("ID moet een getal zijn.")
			return
		}

		commands.Update(db, id)

	case "reflect":
		commands.Reflect(db)

	case "show-reflections":
		commands.ShowReflections(db)

	case "report":

		if len(os.Args) < 3 {
			fmt.Println("Gebruik:")
			fmt.Println("go run . report week <weeknummer>")
			fmt.Println("go run . report month")
			return
		}

		reportType := os.Args[2]

		switch reportType {

		case "week":

			if len(os.Args) < 4 {
				fmt.Println("Geef een weeknummer op.")
				return
			}

			weeknummer, err := strconv.Atoi(os.Args[3])

			if err != nil {
				fmt.Println("Weeknummer moet een getal zijn.")
				return
			}

			commands.WeekReport(
				db,
				weeknummer,
			)

		case "month":

			if len(os.Args) < 4 {
				fmt.Println("Gebruik: go run . report month <maand>")
				return
			}

			maand, err := strconv.Atoi(os.Args[3])

			if err != nil {
				fmt.Println("Maand moet een getal zijn.")
				return
			}

			commands.MonthReport(
				db,
				maand,
			)

		default:
			fmt.Println("Onbekend rapporttype")
		}

	case "clear-reflections":
		commands.ClearReflections(db)

	default:
		fmt.Println("Onbekend rapporttype")
	}
}
