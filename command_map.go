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
	locations, err := cfg.pokeapiClient.ListLocations(cfg.nextLocationURL)

	if err != nil {
		return err
	}

	cfg.nextLocationURL = locations.NextLocationURL
	cfg.previousLocationURL = locations.PreviousLocationURL

	printMapLocations(locations)

	return nil
}

func commandMapBack(cfg *config, args []string) error {
	if cfg.previousLocationURL == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	locations, err := cfg.pokeapiClient.ListLocations(cfg.previousLocationURL)

	if err != nil {
		return err
	}

	cfg.nextLocationURL = locations.NextLocationURL
	cfg.previousLocationURL = locations.PreviousLocationURL

	printMapLocations(locations)

	return nil

}
