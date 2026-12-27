package main

import (
	"fmt"

	"github.com/ArbaazSaber/pokedex/internal/pokeapi"
)

func printMapLocations(locations pokeapi.LocationArea) {
	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}
}

func commandMap(cfg *config, args []string) error {
	locations, err := cfg.pokeapiClient.ListLocations(cfg.NextLocationURL)

	if err != nil {
		return err
	}

	cfg.NextLocationURL = locations.NextLocationURL
	cfg.PreviousLocationURL = locations.PreviousLocationURL

	printMapLocations(locations)

	return nil
}

func commandMapBack(cfg *config, args []string) error {
	if cfg.PreviousLocationURL == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	locations, err := cfg.pokeapiClient.ListLocations(cfg.PreviousLocationURL)

	if err != nil {
		return err
	}

	cfg.NextLocationURL = locations.NextLocationURL
	cfg.PreviousLocationURL = locations.PreviousLocationURL

	printMapLocations(locations)

	return nil

}
