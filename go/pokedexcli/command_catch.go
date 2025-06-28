package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
)


func commandCatch (c *config) error {
	if c.args == nil || *c.args == "" {
		return errors.New("you must provide a Pokemon name")
	}


	pokemon, err := GetPokemon(c)

	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", *c.args)

	randFloat := rand.Float64()
	caught :=  pokemon.BaseExperience <= int(randFloat * 450.0)

	if caught {
		fmt.Printf("%s was caught!\n", *c.args)
		fmt.Println("You may now inspect it with the inspect command.")
	} else {
		fmt.Printf("%s escaped!\n", *c.args)
	}

	// do some math and catch or dont catch the pokemon
	return nil
}



func GetPokemon (c *config) (Pokemon, error) {

	if pkmon, ok := c.caughtPokemon[*c.args]; ok {

		return pkmon, nil
	}


	fullURL := *c.baseURL + "pokemon/" + *c.args

	req, err := http.NewRequest("GET", fullURL, nil)

	if err != nil {
		return Pokemon{}, err
	}

	client := &http.Client{}
	res, err := client.Do(req)

	if err != nil {
		return Pokemon{}, err
	}

	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)

	if err != nil {
		return Pokemon{}, err
	}

	var pokemon Pokemon

	err = json.Unmarshal(data, &pokemon)

	if err != nil {
		return Pokemon{}, err
	}

	c.caughtPokemon[*c.args] = pokemon

	return pokemon, nil

}
