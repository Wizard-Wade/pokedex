package Commands

import (
	"fmt"
)

func ExploreLocation(cfg *Config, args ...string) error {
	url := baseurl

	if len(args) == 0 {
		return nil
	}
	url += args[0]

	data, err := cfg.PokeApiClient.GetLocations(&url)
	if err != nil {
		return err
	}

	details, err := cfg.PokeApiClient.GetLocationDetails(data)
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
