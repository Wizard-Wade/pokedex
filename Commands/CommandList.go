package Commands

func GetCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			Callback:    CommandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			Callback:    CommandExit,
		},
		"map": {
			name:        "map",
			description: "Get location areas",
			Callback:    GetMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Get previous page areas",
			Callback:    GetPreviousMap,
		},
		"explore": {
			name:        "explore <location name>",
			description: "get a list of all the pokemon that can be encountered in a location",
			Callback:    ExploreLocation,
		},
		"catch": {
			name:        "catch <pokemon name>",
			description: "catch a given pokemon",
			Callback:    TryCatchPokemon,
		},
		"inspect": {
			name:        "inspect <pokemon name>",
			description: "inspect the stats of a caught pokemon",
			Callback:    InspectPokemon,
		},
		"pokedex": {
			name:        "pokedex",
			description: "view list of all captured pokemon",
			Callback:    ViewPokedex,
		},
	}
}

type cliCommand struct {
	name        string
	description string
	Callback    func(*Config, ...string) error
}
