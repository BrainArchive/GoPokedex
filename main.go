package main

import (
	"time"

	"github.com/brainarchive/pokedexcli/internal/pokeapi"
	// "github.com/brainarchive/pokedexcli/internal/pokecache"
)

func main() {
	pokeClient := pokeapi.NewClient(5*time.Second, 5*time.Minute)
	// cache := pokecache.newCache(5 * time.Second)
	cfg := &config{
		client:    pokeClient,
		catchRate: 30,
		pokedex: pokedex{
			captured: map[string]pokeapi.PokemonInfo{},
		},
	}
	startRepl(cfg)
}
