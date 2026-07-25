package Commands

import (
	"fmt"
	"log"

	"github.com/Wizard-Wade/go-pokedex/internal/pokeapi"
)

const (
	baseurl = "https://pokeapi.co/api/v2/location-area/"
)

func GetMap(cfg *Config) error {
	url := baseurl

	if cfg.next != nil {
		url = *cfg.next
	}

	locations, err := pokeapi.GetLocations(&url)
	if err != nil {
		log.Fatal(err)
	}

	for _, response := range locations.Results {
		fmt.Println(response.Name)
	}

	cfg.next = locations.Next
	cfg.previous = locations.Previous

	return nil
}

func GetPreviousMap(cfg *Config) error {
	if cfg.previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	url := *cfg.previous

	locations, err := pokeapi.GetLocations(&url)
	if err != nil {
		log.Fatal(err)
	}

	for _, response := range locations.Results {
		fmt.Println(response.Name)
	}

	cfg.next = locations.Next
	cfg.previous = locations.Previous

	return nil
}
