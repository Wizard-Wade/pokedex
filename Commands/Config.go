package Commands

import (
	"github.com/Wizard-Wade/go-pokedex/internal/pokeapi"
)

type Config struct {
	PokeApiClient pokeapi.Client
	next          *string
	previous      *string
	Pokebank      map[string]bool
}
