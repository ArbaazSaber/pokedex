package main

import (
	"time"

	"github.com/ArbaazSaber/pokedex/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, 5*time.Minute)
	cfg := &config{
		commands: map[string]cliCommand{
			"exit": {
				name:        "exit",
				description: "Exit the Pokedex",
				callback:    commandExit,
			},
			"help": {
				name:        "help",
				description: "Displays the help message",
				callback:    commandHelp,
			},
			"map": {
				name:        "map",
				description: "Displays the 20 location areas, entering this command again gives the next 20 areas",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "Displays the previous 20 location areas, entering this command on first page, returns the same",
				callback:    commandMapBack,
			},
			"explore": {
				name:        "explore",
				description: "Displays the pokemon present in a given area. Usage: explore <area_name>",
				callback:    commandExplore,
			},
			"catch": {
				name:        "catch",
				description: "Attempts to catch a given pokemon. Usage: catch <pokemon_name>",
				callback:    commandCatch,
			},
			"inspect": {
				name:        "inspect",
				description: "Inspect a pokemon present in the pokedex. Usage: inspect <pokemon_name>",
				callback:    commandInspect,
			},
			"pokedex": {
				name:        "pokedex",
				description: "Shows all the pokemon captured yet.",
				callback:    commandPokedex,
			},
		},
		pokeapiClient: pokeClient,
	}
	startRepl(cfg)
}
