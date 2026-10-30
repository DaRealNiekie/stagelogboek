package commands

import "fmt"

func Help() {

	fmt.Println("====================================")
	fmt.Println("StageLogboek - Help")
	fmt.Println("====================================")
	fmt.Println()

	fmt.Println("Beschikbare commando's:")
	fmt.Println()

	fmt.Println("add")
	fmt.Println("  Nieuwe logregel toevoegen")
	fmt.Println()

	fmt.Println("list")
	fmt.Println("  Alle logregels tonen")
	fmt.Println()

	fmt.Println("show <id>")
	fmt.Println("  Eén logregel tonen")
	fmt.Println()

	fmt.Println("update <id>")
	fmt.Println("  Een logregel aanpassen")
	fmt.Println()

	fmt.Println("delete <id>")
	fmt.Println("  Een logregel verwijderen")
	fmt.Println()

	fmt.Println("reflect")
	fmt.Println("  Weekreflectie maken")
	fmt.Println()

	fmt.Println("show-reflections")
	fmt.Println("  Alle reflecties tonen")
	fmt.Println()

	fmt.Println("report day <datum>")
	fmt.Println("  Dagrapport genereren")
	fmt.Println()

	fmt.Println("report week <weeknummer>")
	fmt.Println("  Weekrapport genereren")
	fmt.Println()

	fmt.Println("help")
	fmt.Println("  Deze help tonen")
}
