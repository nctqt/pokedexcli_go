package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	scanner := bufio.NewScanner(os.Stdin)
	commands := getCommands()
	confPtr := new(config)
	confPtr.next = "https://pokeapi.co/api/v2/location-area/"

	for {
		fmt.Print("Pokedex >")
		if !scanner.Scan() {
			break
		}
		input := scanner.Text()
		clean := cleanInput(input)
		if len(clean) == 0 {
			continue
		}
		command, ok := commands[clean[0]]
		if ok {
			e := command.callback(confPtr)
			if e != nil {
				fmt.Println(e)
			}
		} else {
			fmt.Println("Unknown command")
		}
	}
	if e := scanner.Err(); e != nil {
		fmt.Println("Error reading input:", e)
	}
}
