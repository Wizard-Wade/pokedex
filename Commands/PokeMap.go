package Commands

import (
	"encoding/json"
	"fmt"
	"log"

	"github.com/Wizard-Wade/go-pokedex/internal/pokeapi"
)

const (
	baseurl = "https://pokeapi.co/api/v2/location-area/"
)

func GetMap(args []string, cfg *Config) error {
	url := baseurl

	if cfg.next != nil {
		url = *cfg.next
	}

	locations, err := cfg.PokeApiClient.GetLocations(&url)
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

func GetPreviousMap(args []string, cfg *Config) error {
	if cfg.previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	url := *cfg.previous

	var locations pokeapi.RespLocation

	if data, ok := cfg.PokeApiClient.Cache.Get(url); ok {
		if err := json.Unmarshal(data, &locations); err != nil {
			return err
		}
		cfg.PokeApiClient.Cache.Add(url, data)
	} else {
		newlocations, err := cfg.PokeApiClient.GetLocations(&url)
		if err != nil {
			log.Fatal(err)
		}
		locations = newlocations
	}

	for _, response := range locations.Results {
		fmt.Println(response.Name)
	}

	cfg.next = locations.Next
	cfg.previous = locations.Previous

	return nil
}
