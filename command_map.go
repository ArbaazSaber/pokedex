package main

import (
	"fmt"
)

func commandMap(cfg *config) error {
	locations, err := cfg.pokeapiClient.ListLocations(cfg.NextLocationURL)

	if err != nil {
		return err
	}

	cfg.NextLocationURL = locations.NextLocationURL
	cfg.PreviousLocationURL = locations.PreviousLocationURL

	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}

	return nil
}

func commandMapBack(cfg *config) error {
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

	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}

	return nil

}
