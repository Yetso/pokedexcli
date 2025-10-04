package main

import (
	"fmt"
)

func commandPokedex(cfg* config, args ...string) error {
	fmt.Println("Your pokedex:")

	for k, _ := range cfg.caughtPokemon {
		fmt.Printf("  - %s\n", k)
	}
	return nil
}
