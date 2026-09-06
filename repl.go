package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Wizard-Wade/go-pokedex/Commands"
)

func StartRepl(cfg *Commands.Config) {
	commands := Commands.GetCommands()
	scanner := bufio.NewScanner(os.Stdin)
	for true {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		if scanner.Err() != nil {
			fmt.Printf("scanner returned Error: %s\n", scanner.Err().Error())
		}
		input := cleanInput(scanner.Text())

		commandName := input[0]
		args := []string{}
		if len(input) > 1 {
			args = input[1:]
		}

		if command, ok := commands[commandName]; ok {
			e := command.Callback(cfg, args...)
			if e != nil {
				fmt.Printf("%s", e.Error())
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)
	return words
}
