package pokeapi

type RespPokemon struct {
	Id             int     `json:"id,omitempty"`
	Name           string  `json:"name,omitempty"`
	BaseExperience int     `json:"base_experience,omitempty"`
	Height         int     `json:"height,omitempty"`
	Weight         int     `json:"weight,omitempty"`
	Stats          []Stats `json:"stats,omitempty"`
	Types          []Types `json:"types,omitempty"`
}

type Stat struct {
	Name string `json:"name,omitempty"`
	Url  string `json:"url,omitempty"`
}

type Stats struct {
	BaseStat int  `json:"base_stat,omitempty"`
	Effort   int  `json:"effort,omitempty"`
	Stat     Stat `json:"stat,omitempty"`
}

type Type struct {
	Name string `json:"name,omitempty"`
	Url  string `json:"url,omitempty"`
}

type Types struct {
	Slot int  `json:"slot,omitempty"`
	Type Type `json:"type,omitempty"`
}
