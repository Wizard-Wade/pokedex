package Commands

import (
	"fmt"
	"os"
)

func GetCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			Callback:    CommandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			Callback:    CommandExit,
		},
		"map": {
			name:        "map",
			description: "Get location areas",
			Callback:    GetMap,
		},
	}
}

type cliCommand struct {
	name        string
	description string
	Callback    func(*Config) error
}

type Config struct {
	next     *string
	previous *string
}

func CommandExit(cfg *Config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func CommandHelp(cfg *Config) error {
	fmt.Print("Welcome to the Pokedex! \nUsage:\n\n")

	for _, command := range GetCommands() {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}
	return nil
}
