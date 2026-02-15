package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/brainarchive/pokedexcli/internal/pokeapi"
)

type config struct {
	client          pokeapi.Client
	nextLocationUrl *string
	prevLocationUrl *string
	tempArgs        []string
	catchRate       int
	pokedex         pokedex
}

type pokedex struct {
	captured map[string]pokeapi.PokemonInfo
}
type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

func startRepl(cfg *config) {

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text := scanner.Text()
		cleanText := cleanInput(text)
		if len(cleanText) == 0 {
			fmt.Print("")
			continue
		}
		command, ok := getCommands()[cleanText[0]]
		if !ok {
			fmt.Print("Unkown command\n")
			continue
		} else {
			cfg.tempArgs = getArgs(cleanText)
			err := command.callback(cfg)
			if err != nil {
				fmt.Println(err)
				cfg.tempArgs = nil
			}
			cfg.tempArgs = nil
		}
	}
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func getArgs(fields []string) []string {
	if len(fields) <= 1 {
		return nil
	} else {
		return fields[1:]
	}

}

// TODO: Create function in config that allows args to be parsed
// args must be nullable
// args must reset after each command call in repl.

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Display available commands",
			callback:    commandHelp,
		},
		"catch": {
			name:        "catch",
			description: "Catch a pokemon",
			callback:    commandCatch,
		},
		"pokedex": {
			name:        "pokedex",
			description: "list out all captured pokemon",
			callback:    commandPokedex,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a captured pokemon",
			callback:    commandInspect,
		},
		"map": {
			name:        "map",
			description: "Display available maps",
			callback:    commandMap,
		},
		"bmap": {
			name:        "bmap",
			description: "Display previous maps",
			callback:    commandBmap,
		},
		"explore": {
			name:        "explore",
			description: "Display pokemon in location",
			callback:    commandExplore,
		},
	}
}
