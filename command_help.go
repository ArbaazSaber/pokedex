package main

import "fmt"

func commandHelp() error {
	fmt.Println(`
Welcome to the Pokedex!
Usage:

	`)
	for key, val := range getSupportedCommands() {
		fmt.Printf("%s: %s\n", key, val.description)
	}
	return nil
}
