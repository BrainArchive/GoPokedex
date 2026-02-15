package main

import (
	"fmt"
)

func commandPokedex(cfg *config) error {
	if len(cfg.pokedex.captured) < 1 {
		fmt.Printf("No captured pokemon!\n")
		return nil
	}
	fmt.Println("Captured Pokemon: ")
	for _, pkmn := range cfg.pokedex.captured {
		fmt.Printf(" - %s\n", pkmn.Name)
	}

	return nil
}
