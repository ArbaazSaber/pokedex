package main

import (
	"fmt"

	"math/rand"

	"github.com/ArbaazSaber/pokedex/internal/pokeapi"
)

// func printLocationPokemons(locationAreaDetail pokeapi.LocationAreaDetail) {
// 	for _, pokemon := range locationAreaDetail.PokemonEncounters {
// 		fmt.Println(" -", pokemon.Pokemon.Name)
// 	}
// }

func commandCatch(cfg *config, args []string) error {
	if len(args) != 1 {
		return fmt.Errorf("Expected exactly 1 argument. Got -> %v", args)
	}

	pokemon := args[0]

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon)

	pokemonDetail, err := cfg.pokeapiClient.GetPokemon(pokemon)

	if err != nil {
		return err
	}

	random := rand.Intn(pokemonDetail.BaseExperience)

	fmt.Println(random, " - ", pokemonDetail.BaseExperience)

	if random > 40 {
		fmt.Println(pokemon, "escaped!")
		return nil
	}

	fmt.Println(pokemon, "was caught!")

	if cfg.pokedex == nil {
		cfg.pokedex = make(map[string]pokeapi.PokemonDetail)
	}

	cfg.pokedex[pokemon] = pokemonDetail

	return nil
}
