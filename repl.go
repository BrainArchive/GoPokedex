package main 

import (
	"strings"
	"fmt"
	"bufio"
	"os"
	"github.com/brainarchive/pokedexcli/internal/pokeapi"
)

type config struct {
	client pokeapi.Client
	nextLocationUrl *string
	prevLocationUrl *string
}

type cliCommand struct {
	name string
	description string
	callback func(*config) error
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
			err := command.callback(cfg)
			if err != nil {
				fmt.Println(err)
			}
		}
	}
}

func cleanInput(text string) []string {
	return  strings.Fields(strings.ToLower(text))
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name: "exit",
			description: "Exit the Pokedex",
			callback: commandExit,
		},
		"help": {
			name: "help",
			description: "Display available commands",
			callback: commandHelp,
		},
		"map": {
			name: "map",
			description: "Display available maps",
			callback: commandMap,
		},
		"bmap": {
			name: "bmap",
			description: "Display previous maps",
			callback: commandBmap,
		},
	}
}
