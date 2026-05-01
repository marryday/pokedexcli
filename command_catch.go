package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) != 1 {
		return errors.New("you must provide a pokemon name")
	}
	name := args[0]
	if _, exists := cfg.pokemonStore[name]; exists {
		return errors.New("you already caught this pokemon")
	}

	fmt.Printf("Throwing a Pokeball at %v...\n", name)

	resp, err := cfg.pokeapiClient.GetPokemon(name)

	if err != nil {
		return err
	}

	catchChance := 100.00 / float64(resp.BaseExperience)

	if catchChance > 1.0 {
		catchChance = 1.0
	} else if catchChance < 0.01 {
		catchChance = 0.01
	}

	roll := rand.Float64()

	if roll <= catchChance {
		fmt.Printf("%v was caught!\n", name)
		cfg.pokemonStore[name] = resp
	} else {
		fmt.Printf("%v escaped!\n", name)
	}
	return nil
}
