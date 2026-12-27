package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

func (c *Client) GetPokemon(pokemon string) (PokemonDetail, error) {
	var pokemonDetail PokemonDetail

	cachedLocation, ok := c.cache.Get(pokemon)

	if ok {
		fmt.Println("CACHE HIT!!!")
		err := json.Unmarshal(cachedLocation, &pokemonDetail)

		if err != nil {
			return PokemonDetail{}, err
		}

		return pokemonDetail, nil
	}

	url := baseURL + "/pokemon/" + pokemon

	req, err := http.NewRequest("GET", url, nil)

	if err != nil {
		return PokemonDetail{}, err
	}

	res, err := c.httpClient.Do(req)

	if err != nil {
		return PokemonDetail{}, err
	}

	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 300 {
		return PokemonDetail{}, fmt.Errorf("Non-Successful Status Code - %d, Status - %s", res.StatusCode, res.Status)
	}

	resBody, err := io.ReadAll(res.Body)

	err = json.Unmarshal(resBody, &pokemonDetail)

	if err != nil {
		return PokemonDetail{}, err
	}

	c.cache.Add(pokemon, resBody)

	return pokemonDetail, nil
}
