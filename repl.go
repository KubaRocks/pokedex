package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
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
	}
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func startRepl() {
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

		command, ok := commandMap[input[0]]

		if !ok {
			fmt.Errorf("Unknown command")
			break
		}

		err := command.callback()

		if err != nil {
			fmt.Errorf("Command failed with error: %v", err)
			break
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Errorf("Scanner error: %v", err)
	}
}


