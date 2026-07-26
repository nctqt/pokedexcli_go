package main

import (
	"time"

	"github.com/nctqt/pokedexcli_go/internal/pokecache"
)

func main() {
	cfg := &config{
		next:       "https://pokeapi.co/api/v2/location-area/",
		cache:      pokecache.NewCache(5 * time.Minute),
		collection: make(map[string]pokemonInfo),
	}

	startREPL(cfg)
}
