package Commands

import (
	"fmt"
)

func ViewPokedex(cfg *Config, args ...string) error {
	fmt.Println("Your Pokedex:")
	if len(cfg.Pokebank) == 0 {
		fmt.Println("No Pokemon in Pokedex. Use CATCH <Pokemon Name> to attempt to catch a pokemon or explore locations to find Pokemon by region.")
	}
	for pokemon := range cfg.Pokebank {
		fmt.Println("  -", pokemon)
	}

	return nil
}
