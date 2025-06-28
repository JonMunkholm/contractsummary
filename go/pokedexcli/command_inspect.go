package main

import (
	"errors"
	"fmt"
)


func commandInspect (c *config) error {
	if c.args == nil || *c.args == ""{
		return errors.New("you must provide a Pokemon name")
	}

	if pokemon, ok := c.caughtPokemon[*c.args]; ok {


		fmt.Printf("Name: %s\n", pokemon.Name)
		fmt.Printf("Height: %d\n", pokemon.Height)
		fmt.Printf("Weight: %d\n", pokemon.Weight)

		fmt.Println("Stats:")

		for _, stat := range pokemon.Stats {
			fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
		}

		fmt.Println("Types:")

		for _, tp := range pokemon.Types {
			fmt.Printf("  - %s\n", tp.Type.Name)
		}

	} else {
		fmt.Println("you have not caught that pokemon")
	}


	return nil


}
