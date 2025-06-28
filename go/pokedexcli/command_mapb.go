package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)


func commandMapB(c *config) error {
	fullURL := *c.previous

	if !strings.Contains(fullURL, "location-area/"){
		fullURL = fullURL + "location-area/"
	}

	var data []byte

	if cachedData, found := c.PokeCache.Get(fullURL); found {
		fmt.Println("Getting data from cache...")
		data = cachedData
	} else {
		req, err := http.NewRequest("GET", fullURL, nil)

		if err != nil{
			return err
		}

		client := &http.Client{}
		res, err := client.Do(req)

		if err != nil {
			fmt.Println("Error creating request:", err)
			return err
		}

		defer res.Body.Close()

		data, err = io.ReadAll(res.Body)

		if err != nil {
			return err
		}

		c.PokeCache.Add(fullURL, data)
	}

	var locations locationAreas

	if err := json.Unmarshal(data, &locations); err != nil {
		return err
	}

	c.next = locations.Next
	c.previous = locations.Previous

	if locations.Previous == nil {
		fmt.Println()
		fmt.Println("you're on the first page")
		c.previous = &fullURL

	}

	for _, area := range locations.Results {
		fmt.Println(area.Name)
	}
		fmt.Println()



	return nil
}
