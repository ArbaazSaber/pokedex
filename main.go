package main

func main() {
	startRepl(&config{
		commands: map[string]cliCommand{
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
		},
	})
}
