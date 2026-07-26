package main

import (
	"time"

	"github.com/Wizard-Wade/go-pokedex/Commands"
	"github.com/Wizard-Wade/go-pokedex/internal/pokeapi"
)

func main() {
	cfg := &Commands.Config{
		PokeApiClient: pokeapi.NewClient(5*time.Second, 5*time.Minute),
	}
	StartRepl(cfg)
}
