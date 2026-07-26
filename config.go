package main

import "github.com/nctqt/pokedexcli_go/internal/pokecache"

type config struct {
	next       string
	previous   string
	cache      *pokecache.Cache
	args       []string
	collection map[string]pokemonInfo
}
