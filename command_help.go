package main

import (
	"fmt"
)

func commandHelp(config *config, params []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println()

	for _, cmd := range commandMap {
		fmt.Println(cmd.name+":", cmd.description)
	}
	fmt.Println()

	return nil
}
