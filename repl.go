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
		input := cleanInput(scanner.Text())
		if command, ok := commands[input[0]]; ok {
			e := command.Callback(input[1:], cfg)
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
