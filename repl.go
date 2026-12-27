package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/ArbaazSaber/pokedex/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

type config struct {
	commands            map[string]cliCommand
	pokeapiClient       pokeapi.Client
	nextLocationURL     *string
	previousLocationURL *string
	pokedex             map[string]pokeapi.PokemonDetail
}

func cleanInput(input string) []string {
	output := []string{}
	i := 0
	j := 0
	input = strings.TrimSpace(input)
	input = strings.ToLower(input)
	for j < len(input) {
		if input[j] == ' ' {
			output = append(output, input[i:j])
			for input[j] == ' ' {
				j++
			}
			i = j
		}
		j++
	}
	if i != j {
		output = append(output, input[i:])
	}
	return output
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		words := cleanInput(scanner.Text())

		if err := scanner.Err(); err != nil {
			fmt.Println("scan failed", err)
		}

		if len(words) == 0 {
			continue
		}

		command := words[0]
		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}

		if cmd, ok := cfg.commands[command]; ok {
			err := cmd.callback(cfg, args)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
}
