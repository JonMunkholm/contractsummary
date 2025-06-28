package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

func commandExplore (c *config) error {
	if c.args == nil || *c.args == "" {
		return errors.New("you must provide a location name")
	}

	location, err := GetLocation(c)

	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", location.Name)
	fmt.Println("Found Pokemon: ")
	for _, pkmn := range location.PokemonEncounters {
		fmt.Printf(" - %s\n", pkmn.Pokemon.Name)
	}

	return nil
}




func GetLocation (c *config) (Location, error) {

	if val, ok := c.PokeCache.Get(*c.args); ok {
		var locationResp Location

		err := json.Unmarshal(val, &locationResp)

		if err != nil {
			return Location{}, err
		}

		return locationResp, nil
	}

	fullURL := *c.baseURL + "location-area/" + *c.args

	req, err := http.NewRequest("GET", fullURL, nil)

	if err != nil {
		return Location{}, err
	}

	client := &http.Client{}

	res, err := client.Do(req)

	if err != nil {
		return Location{}, err
	}

	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)

	if err != nil {
		return Location{}, err
	}

	var locationResp Location

	err = json.Unmarshal(data, &locationResp)

	if err != nil {
		return Location{}, err
	}


	c.PokeCache.Add(*c.args, data)

	return locationResp, nil


}
