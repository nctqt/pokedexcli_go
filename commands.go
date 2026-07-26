package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Display usage help",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Display next 20 location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Display previous 20 location areas",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Takes a location argument, returns pokemon at that location",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Takes a pokemon argument and attempts to catch it!",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspects a captured pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Displays captured pokemon",
			callback:    commandPokedex,
		},
	}
}

func commandExit(c *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config) error {
	fmt.Println(`Welcome to the Pokedex!
Usage:

help: Display a help message
map: Display the next 20 locations
mapb: Display the previous 20 locations
explore: Display pokemon in a location - 'explore <location>'
catch: Catch a pokemon - 'catch <name>'
inspect: Inspect a captured pokemon - 'inspect <name>'
pokedex: List all captured pokemon
exit: Exit the Pokedex`)
	return nil
}

func commandExplore(c *config) error {
	if len(c.args) == 0 {
		fmt.Println("Error, location argument missing")
		return nil
	}
	url := "https://pokeapi.co/api/v2/location-area/" + c.args[0]
	body := get(url, c.cache)

	var loc locationFull
	err := json.Unmarshal(body, &loc)
	if err != nil {
		fmt.Println(c.args[0] + " is not a valid location")
	}

	for _, encounter := range loc.PokemonEncounters {
		fmt.Println(encounter.Pokemon.Name)
	}
	return nil
}

func commandCatch(c *config) error {
	if len(c.args) == 0 {
		fmt.Println("Error, pokemon argument missing")
		return nil
	}
	url := "https://pokeapi.co/api/v2/pokemon/" + c.args[0]
	body := get(url, c.cache)

	var pokemon pokemonInfo
	err := json.Unmarshal(body, &pokemon)
	if err != nil {
		fmt.Println(c.args[0] + " is not a valid pokemon")
	}

	name := pokemon.Name
	baseExp := pokemon.BaseExperience

	fmt.Printf("Throwing a Pokeball at %s...\n", name)
	roll := rand.Intn(800)
	isCaught := roll > baseExp

	if isCaught {
		fmt.Printf("%s was caught!\n", name)
		fmt.Println("You may now inspect it with the inspect command")
		c.collection[name] = pokemon
	} else {
		fmt.Printf("%s escaped!\n", name)
	}
	return nil
}

func commandInspect(c *config) error {
	if len(c.args) == 0 {
		fmt.Println("Error, pokemon argument missing")
		return nil
	}

	if pok, ok := c.collection[c.args[0]]; !ok {
		fmt.Println("you have not caught that pokemon")
	} else {
		fmt.Printf("Name: %s\n", pok.Name)
		fmt.Printf("Height: %d\n", pok.Height)
		fmt.Printf("Weight: %d\n", pok.Weight)
		fmt.Println("Stats:")
		for _, stat := range pok.Stats {
			fmt.Printf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Println("Types:")
		for _, typeInfo := range pok.Types {
			fmt.Printf("  - %s\n", typeInfo.Type.Name)
		}
	}
	return nil
}

func commandPokedex(c *config) error {
	if len(c.collection) == 0 {
		fmt.Println("you have not captured any pokemon")
		return nil
	}
	fmt.Println("Your Pokedex:")
	for _, item := range c.collection {
		fmt.Printf(" - %s\n", item.Name)
	}
	return nil
}

func commandMap(c *config) error {
	url := c.next
	body := get(url, c.cache)

	var locations locationAreas
	e := json.Unmarshal(body, &locations)
	if e != nil {
		fmt.Println("JSON Unmarshall Error:", e)
	}
	for _, loc := range locations.Results {
		fmt.Println(loc.Name)
	}
	c.next = locations.Next
	c.previous = locations.Previous
	return nil
}

func commandMapb(c *config) error {
	url := c.previous
	if url == "" {
		fmt.Println("you're on the first page")
		return nil
	}
	body := get(url, c.cache)

	var locations locationAreas
	e := json.Unmarshal(body, &locations)
	if e != nil {
		fmt.Println("JSON Unmarshall Error:", e)
	}
	for _, loc := range locations.Results {
		fmt.Println(loc.Name)
	}
	c.next = locations.Next
	c.previous = locations.Previous
	return nil
}
