package main

import (
	"fmt"
)

func commandInspect(cfg *config, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("Expected exactly 1 argument. Got -> %v", args)
	}

	pokemon := args[0]

	pokemonDetail, ok := cfg.pokedex[pokemon]

	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Println("Name:", pokemonDetail.Name)
	fmt.Println("Height:", pokemonDetail.Height)
	fmt.Println("Weight:", pokemonDetail.Weight)

	fmt.Println("Stats:")
	for _, pokeStat := range pokemonDetail.Stats {
		fmt.Printf("  -%s: %d\n", pokeStat.Stat.Name, pokeStat.BaseStat)
	}

	fmt.Println("Types:")
	for _, pokeType := range pokemonDetail.Types {
		fmt.Println("  -", pokeType.Type.Name)
	}

	return nil
}
