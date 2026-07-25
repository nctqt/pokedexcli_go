package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
)

func cleanInput(text string) []string {
	var result []string
	cleanText := strings.ToLower(strings.TrimSpace(text))
	result = strings.Fields(cleanText)
	return result
}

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
	}
}

type locationAreas struct {
	Count    int            `json:"count"`
	Next     string         `json:"next"`
	Previous string         `json:"previous"`
	Results  []locationInfo `json:"results"`
}

type locationInfo struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type config struct {
	next     string
	previous string
}

func commandExit(c *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config) error {
	fmt.Println(`Welcome to the Pokedex!
Usage:

help: Displays a help message
map: Displays the next 20 locations
mapb: Displays the previous 20 locations
exit: Exit the Pokedex`)
	return nil
}

func commandMap(c *config) error {
	url := c.next
	body := get(url)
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
	body := get(url)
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

func get(url string) []byte {
	response, e := http.Get(url)
	if e != nil {
		fmt.Println(e)
	}
	body, e := io.ReadAll(response.Body)
	response.Body.Close()
	if e != nil {
		fmt.Println(e)
	}
	return body
}
