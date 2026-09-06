package Commands

import (
	"fmt"
)

func ExploreLocation(cfg *Config, args ...string) error {
	url := locationBaseUrl

	if len(args) == 0 {
		return nil
	}
	url += args[0]

	details, err := cfg.PokeApiClient.GetLocationDetails(&url)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", args[0])
	fmt.Println("Found Pokemon:")
	for _, response := range details.PokemonEncounters {

		fmt.Printf("- %s\n", response.Pokemon.Name)
	}
	return nil
}
