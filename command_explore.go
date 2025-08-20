package main

import (
	"errors"
	"fmt"
)

func commandExplore(cfg *config, params []string) error {
	if len(params) < 1 {
		return errors.New("you must provide a location name")
	}

	location, err := cfg.pokeapiClient.GetLocation(params[0])

	if err != nil {
		return err
	}

	fmt.Println("Exploring", params[0], "...")
	fmt.Println("Found Pokemon: ")

	for _, enc := range location.PokemonEncounters {
		fmt.Println("-", enc.Pokemon.Name)
	}

	return nil
}
