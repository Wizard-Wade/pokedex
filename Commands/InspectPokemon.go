package Commands

import (
	"fmt"
	"strings"
)

func InspectPokemon(cfg *Config, args ...string) error {
	if len(args) == 0 {
		return fmt.Errorf("Error: No pokemon name provided. A name is required to inspect stats")
	}

	pokemonName := strings.Join(args, " ")
	if !cfg.Pokebank[pokemonName] {
		return fmt.Errorf("Pokemon not in pokebank. It appears %s has not been caught.", pokemonName)
	}

	resp, err := cfg.PokeApiClient.GetPokemon(pokemonName)
	if err != nil {
		return err
	}

	fmt.Printf("Name: %s\n", resp.Name)
	fmt.Printf("Height: %d\n", resp.Height)
	fmt.Printf("weight: %d\n", resp.Weight)
	fmt.Printf("Stats:\n")
	for _, stat := range resp.Stats {
		fmt.Printf("  - %s: %d\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Print("Type:\n")
	for _, t := range resp.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}

	return nil
}
