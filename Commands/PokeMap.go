package Commands

import (
	"fmt"
)

const (
	locationBaseUrl = "https://pokeapi.co/api/v2/location-area/"
)

func GetMap(cfg *Config, args ...string) error {
	url := locationBaseUrl

	if cfg.next != nil {
		url = *cfg.next
	}

	locations, err := cfg.PokeApiClient.GetLocationList(&url)
	if err != nil {
		return err
	}

	for _, response := range locations.Results {
		fmt.Println(response.Name)
	}

	cfg.next = locations.Next
	cfg.previous = locations.Previous

	return nil
}

func GetPreviousMap(cfg *Config, args ...string) error {
	if cfg.previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	url := *cfg.previous

	locations, err := cfg.PokeApiClient.GetLocationList(&url)
	if err != nil {
		return err
	}

	for _, response := range locations.Results {
		fmt.Println(response.Name)
	}

	cfg.next = locations.Next
	cfg.previous = locations.Previous

	return nil
}
