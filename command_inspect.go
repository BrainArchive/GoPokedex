package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config) error {
	pokemon, ok := cfg.pokedex.captured[cfg.tempArgs[0]]
	if !ok {
		return errors.New("pokemon not captured")
	}
	fmt.Printf("Name: %s\n", pokemon.Name)
	return nil
}
