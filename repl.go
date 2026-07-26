package main

import (
	"bufio"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/nctqt/pokedexcli_go/internal/pokecache"
)

func startREPL(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	commands := getCommands()

	for {
		fmt.Print("Pokedex > ")

		if !scanner.Scan() {
			break
		}

		words := cleanInput(scanner.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		cfg.args = words[1:]

		command, ok := commands[commandName]
		if !ok {
			fmt.Println("Unknown command")
			continue
		}

		if err := command.callback(cfg); err != nil {
			fmt.Println("Error:", err)
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading input:", err)
	}
}

func cleanInput(text string) []string {
	var result []string
	cleanText := strings.ToLower(strings.TrimSpace(text))
	result = strings.Fields(cleanText)
	return result
}

func get(url string, cache *pokecache.Cache) []byte {
	if data, ok := cache.Get(url); ok {
		return data
	}

	response, e := http.Get(url)
	if e != nil {
		fmt.Println(e)
	}
	body, e := io.ReadAll(response.Body)
	response.Body.Close()
	if e != nil {
		fmt.Println(e)
	}

	cache.Add(url, body)

	return body
}
