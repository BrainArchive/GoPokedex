package pokeapi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
)

func (c *Client) GetPokemonInfo(pokemon *string) (PokemonInfo, error) {
	if pokemon == nil {
		return PokemonInfo{}, errors.New("no location to explore")
	}

	url := baseURL + "/pokemon" + "/" + *pokemon

	if val, ok := c.cache.Get(url); ok {
		var pokemonInfo PokemonInfo
		if err := json.Unmarshal(val, &pokemonInfo); err != nil {
			return PokemonInfo{}, err
		}
		return pokemonInfo, nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return PokemonInfo{}, err
	}

	res, err := c.httpClient.Do(req)
	if err != nil {
		return PokemonInfo{}, err
	}

	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return PokemonInfo{}, err
	}

	c.cache.Add(url, body)

	var pokemonInfo PokemonInfo
	if err := json.Unmarshal(body, &pokemonInfo); err != nil {
		return PokemonInfo{}, err
	}
	return pokemonInfo, nil
}
