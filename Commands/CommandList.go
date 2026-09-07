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
			name:        "explore",
			description: "get a list of all the pokemon that can be encountered in a location",
			Callback:    ExploreLocation,
		},
		"catch": {
			name:        "catch",
			description: "catch a given pokemon",
			Callback:    TryCatchPokemon,
		},
		"inspect": {
			name:        "inspect",
			description: "inspect the stats of a caught pokemon",
			Callback:    InspectPokemon,
		},
	}
}

type cliCommand struct {
	name        string
	description string
	Callback    func(*Config, ...string) error
}
