package pokeapi

type RespLocation struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

type RespAreaData struct {
	Location          Location            `json:"location"`
	PokemonEncounters []PokemonEncounters `json:"pokemon_encounters"`
}

type Location struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type Pokemon struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type PokemonEncounters struct {
	Pokemon Pokemon `json:"pokemon"`
}
