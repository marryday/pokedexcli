package main

import (
	"errors"
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {
	if cfg.pokemonStore == nil {
		return errors.New("you have not caught any pokemon yet")
	}
	fmt.Println("Your Pokedex:")
	for _, pokemon := range cfg.pokemonStore {
		fmt.Printf(" - %s\n", pokemon.Name)
	}
	return nil
}
