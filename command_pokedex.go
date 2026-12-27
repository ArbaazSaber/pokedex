package main

import (
	"fmt"
)

func commandPokedex(cfg *config, args []string) error {
	fmt.Println("Your Pokedex:")

	if cfg.pokedex == nil {
		return nil
	}

	for pokemon, _ := range cfg.pokedex {
		fmt.Printf("  - %s\n", pokemon)
	}

	return nil
}
