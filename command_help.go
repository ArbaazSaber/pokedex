package main

import "fmt"

func commandHelp(cfg *config) error {
	fmt.Println(`
Welcome to the Pokedex!
Usage:

	`)
	for key, val := range cfg.commands {
		fmt.Printf("%s: %s\n", key, val.description)
	}
	return nil
}
