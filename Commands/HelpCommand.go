package Commands

import (
	"fmt"
)

func CommandHelp(cfg *Config) error {
	fmt.Print("Welcome to the Pokedex! \nUsage:\n\n")

	for _, command := range GetCommands() {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}
	return nil
}
