package main

import (
	"fmt"
)

func commandInspect(cfg *config, params []string) error {
	if len(params) < 1 {
		return fmt.Errorf("Name not provided")
	}

	name := params[0]

	pokemon, exists := cfg.caughtPokemon[name]

	if !exists {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Println("Name:", pokemon.Name)
	fmt.Println("Height:", pokemon.Height)
	fmt.Println("Weight:", pokemon.Weight)
	fmt.Println("Stats:")
	for _, s := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", s.Stat.Name, s.BaseStat)
	}
	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}

	return nil
}
