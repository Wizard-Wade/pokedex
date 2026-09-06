package pokeapi

import (
	"encoding/json"
)

func unpackPokemonData(data []byte) (RespPokemon, error) {
	pokemonResp := RespPokemon{}
	err := json.Unmarshal(data, &pokemonResp)
	if err != nil {
		return RespPokemon{}, err
	}

	return pokemonResp, nil
}

const (
	pokemonBaseUrl = "https://pokeapi.co/api/v2/pokemon/"
)

func (c *Client) GetPokemon(targetPokemon string) (RespPokemon, error) {

	url := pokemonBaseUrl + targetPokemon
	data, err := c.Get(&url)
	if err != nil {
		return RespPokemon{}, err
	}

	resp, err := unpackPokemonData(data)
	if err != nil {
		return RespPokemon{}, err
	}

	return resp, nil
}
