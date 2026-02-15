package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config) error {
	// in config we can create a temp args folder that we set to nil after each loop. Simple enough, right?
	if cfg.tempArgs == nil {
		return errors.New("no location to explore")
	}

	locationInfo, err := cfg.client.GetLocationInfo(&cfg.tempArgs[0])
	if err != nil {
		return err
	}

	for _, PokemonEncounters := range locationInfo.PokemonEncounters {
		fmt.Println(PokemonEncounters.Pokemon.Name)
	}

	return nil
}
