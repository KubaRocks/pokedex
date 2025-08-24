package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/KubaRocks/pokedexcli/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config, params []string) error
}

type config struct {
	pokeapiClient    pokeapi.Client
	caughtPokemon    map[string]pokeapi.Pokemon
	nextLocationsURL *string
	prevLocationsURL *string
}

var commandMap map[string]cliCommand

func init() {
	commandMap = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedox",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Get the next page of locations",
			callback:    commandMapNext,
		},
		"mapb": {
			name:        "mapb",
			description: "Get the previous page of locations",
			callback:    commandMapBack,
		},
		"explore": {
			name:        "explore <location_name>",
			description: "Explore a location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch <pokemon_name>",
			description: "Catch a Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect <pokemon_name>",
			description: "Inspect caught Pokemon",
			callback:    commandInspect,
		},
	}
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")

		if !scanner.Scan() {
			fmt.Println("Input ended or error occured")
			break
		}

		input := cleanInput(scanner.Text())

		if len(input) == 0 {
			continue
		}

		command, exists := commandMap[input[0]]

		if !exists {
			fmt.Println("Unknown command")
			continue
		}

		err := command.callback(cfg, input[1:])

		if err != nil {
			fmt.Printf("Command failed with error: %v\n", err)
			continue
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Errorf("Scanner error: %v", err)
	}
}
