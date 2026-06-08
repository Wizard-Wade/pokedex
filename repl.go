package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func StartRepl() {
	commands := GetCommands()
	scanner := bufio.NewScanner(os.Stdin)
	for true {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		input := cleanInput(scanner.Text())
		if command, ok := commands[input[0]]; ok {
			e := command.callback()
			if e != nil {
				fmt.Printf("%s", e.Error())
			}
		} else {
			fmt.Print("Unknown command")
		}
	}
}

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)
	return words
}
