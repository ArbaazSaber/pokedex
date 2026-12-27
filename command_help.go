package main

import "fmt"

func commandHelp(cfg *config, args []string) error {
	fmt.Println(`
Welcome to the Pokedex!
Usage:

	`)
	for key, val := range cfg.commands {
		fmt.Printf("%s: %s\n", key, val.description)
	}
	return nil
}
