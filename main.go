package main

import (
	"time"
	"github.com/brainarchive/pokedexcli/internal/pokeapi"
)

func main() {
	pokeClient := pokeapi.NewClient(5 * time.Second)
	cfg := &config{
		client: pokeClient,
	}
	startRepl(cfg)
}
