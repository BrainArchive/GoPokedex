package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config) error {
	if cfg.tempArgs == nil {
		return errors.New("no pokemon to catch")
	}
	pokemonInfo, err := cfg.client.GetPokemonInfo(&cfg.tempArgs[0])
	if err != nil {
		return err
	}
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonInfo.Name)

	n := rand.Intn(pokemonInfo.BaseExperience)
	if n < cfg.catchRate {
		fmt.Printf("%s was caught!\n", pokemonInfo.Name)
		cfg.pokedex.captured[pokemonInfo.Name] = pokemonInfo
	} else {
		fmt.Printf("%s escaped!\n", pokemonInfo.Name)
	}

	return nil
}
