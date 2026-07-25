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
	}
}

type cliCommand struct {
	name        string
	description string
	Callback    func(*Config) error
}

type Config struct {
	next     *string
	previous *string
}
