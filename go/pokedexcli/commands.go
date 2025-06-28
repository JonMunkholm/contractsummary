package main



func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays the name of 20 location areas in the Pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the name of 20 location areas in the Pokemon world",
			callback:    commandMapB,
		},
		"explore": {
			name:        "explore",
			description: "Takes the name of an area and displays a list of all the Pokemon in the area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Takes a Pokemon name and prints if the Pokemon was caught or not",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Takes a Pokemon and if the pokemon has been caught previously, returns stats on the pokemon.",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Returns a list of all pokemon that have been caught",
			callback:    commandPokedex,
		},
	}
}
