package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

func getSupportedCommands() map[string]cliCommand {
	return map[string]cliCommand{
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
	}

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

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		command := scanner.Text()

		supportedCommands := getSupportedCommands()
		if cmd, ok := supportedCommands[command]; ok {
			cmd.callback()
		} else {
			fmt.Println("Unknown command")
		}
	}
}
