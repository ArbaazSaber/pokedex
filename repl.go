package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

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
		var cleanCommand []string
		cleanCommand = cleanInput(command)
		fmt.Printf("Your command was: %s\n", cleanCommand[0])
	}
}
