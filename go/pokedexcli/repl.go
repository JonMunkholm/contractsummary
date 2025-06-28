package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	cache "github.com/JonMunkholm/pokedexcli/internal/PokeCache"
)



func startRepl(){

	reader := bufio.NewScanner(os.Stdin)

	url := "https://pokeapi.co/api/v2/"
	pokeCache := cache.NewCache(5 * time.Second)


	state := config{
		baseURL: &url,
		next: &url,
		previous: &url,
		PokeCache: pokeCache,
		caughtPokemon: map[string]Pokemon{},
	}

		for {
			fmt.Print("Pokedex > ")

			var text string

			if reader.Scan() {
				text = reader.Text()
			}

			word := cleanInput(text)

			if len(word) == 0 {
				continue  // Skip this iteration and prompt again
			}


			if command, exists := getCommands()[word[0]]; exists {

				if len(word) > 1 {
					state.args = &word[1]
				} else {
					state.args = nil
				}

				err := command.callback(&state)
				if err != nil {
					fmt.Println(err)
				}
			} else {
				fmt.Println("Unknown command")
			}
	}
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}
