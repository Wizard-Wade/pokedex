package Commands

import (
	"fmt"
)

const (
	baseurl = "https://pokeapi.co/api/v2/location-area/"
)

func GetMap(cfg *Config, args ...string) error {
	url := baseurl

	if cfg.next != nil {
		url = *cfg.next
	}

	data, err := cfg.PokeApiClient.GetLocations(&url)
	if err != nil {
		return err
	}

	locations, err := cfg.PokeApiClient.UnpackLocations(data)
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

	data, err := cfg.PokeApiClient.GetLocations(&url)
	if err != nil {
		return err
	}

	locations, err := cfg.PokeApiClient.UnpackLocations(data)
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
