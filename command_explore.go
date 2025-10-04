package main

import (
	"fmt"
	"errors"
)

func commandExplore(cfg* config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a location name")
	}

	name := args[0]

	locations, err := cfg.pokeapiClient.GetLocation(name)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", locations.Name)
	fmt.Println("Found Pokemon: ")
	for _, enc := range locations.PokemonEncounters {
		fmt.Printf(" - %s\n", enc.Pokemon.Name)
	}

	return nil
}
