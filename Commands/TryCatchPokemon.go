package Commands

import (
	"fmt"
	"math/rand"
	"strings"
)

func TryCatchPokemon(cfg *Config, args ...string) error {
	if len(args) < 1 {
		return fmt.Errorf("No target pokemon given. Catching pokemon requires that you have a target in mind. \n")
	}

	targetPokemon := strings.Join(args, " ")
	fmt.Printf("Throwing a Pokeball at %s...\n", targetPokemon)

	//call pokemon endpoint to get stats on pokemon capture chance of success
	pokemon, err := cfg.PokeApiClient.GetPokemon(targetPokemon)
	if err != nil {
		return err
	}

	attemptscore := rand.Intn(350)

	if attemptscore > pokemon.BaseExperience {
		fmt.Printf("Success! %s captured!\n", targetPokemon)
		cfg.Pokebank[strings.ToLower(targetPokemon)] = true
	} else {
		fmt.Printf("%s, escaped!\n", targetPokemon)
	}

	return nil
}
