package main

import (
	"fmt"

	"github.com/ArbaazSaber/pokedex/internal/pokeapi"
)

func printLocationPokemons(locationAreaDetail pokeapi.LocationAreaDetail) {
	for _, pokemon := range locationAreaDetail.PokemonEncounters {
		fmt.Println(" -", pokemon.Pokemon.Name)
	}
}

func commandExplore(cfg *config, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("Expected exactly 1 argument. Got -> %v", args)
	}

	location := args[0]

	fmt.Printf("Exploring %s...\n", location)

	locationAreaDetail, err := cfg.pokeapiClient.GetLocation(location)

	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")

	printLocationPokemons(locationAreaDetail)

	return nil
}
