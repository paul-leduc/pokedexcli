package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/paul-leduc/pokedexcli/internal/pokecache"
)

type NamedAPIResource struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type LocationAreaListResponse struct {
	Count    int                `json:"count"`
	Next     string             `json:"next"`
	Previous *string            `json:"previous"`
	Results  []NamedAPIResource `json:"results"`
}

type LocationAreaDetailResponse struct {
	PokemonEncounters []struct {
		Pokemon NamedAPIResource `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type PokemonResponse struct {
	Name           string `json:"name"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	BaseExperience int    `json:"base_experience"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

func GetLocationAreas(cfg *cf, url string) ([]string, error) {
	body, err := getWithCache(cfg.cache, url)
	if err != nil {
		return nil, err
	}

	var payload LocationAreaListResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}

	cfg.Next = payload.Next
	if payload.Previous == nil {
		cfg.Previous = ""
	} else {
		cfg.Previous = *payload.Previous
	}

	names := make([]string, 0, len(payload.Results))
	for _, r := range payload.Results {
		names = append(names, r.Name)
	}

	return names, nil
}

func GetLocationAreaPokemon(cfg *cf, areaName string) ([]string, error) {
	url := fmt.Sprintf("https://pokeapi.co/api/v2/location-area/%s/", areaName)

	body, err := getWithCache(cfg.cache, url)
	if err != nil {
		return nil, err
	}

	var payload LocationAreaDetailResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, err
	}

	names := make([]string, 0, len(payload.PokemonEncounters))
	for _, pe := range payload.PokemonEncounters {
		names = append(names, pe.Pokemon.Name)
	}

	return names, nil
}

func GetPokemon(cfg *cf, pokemonName string) (PokemonResponse, error) {
	url := fmt.Sprintf("https://pokeapi.co/api/v2/pokemon/%s/", pokemonName)

	body, err := getWithCache(cfg.cache, url)
	if err != nil {
		return PokemonResponse{}, err
	}

	var payload PokemonResponse
	if err := json.Unmarshal(body, &payload); err != nil {
		return PokemonResponse{}, err
	}

	return payload, nil
}

func getWithCache(cache *pokecache.Cache, url string) ([]byte, error) {
	if cache != nil {
		if val, ok := cache.Get(url); ok {
			return val, nil
		}
	}

	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, fmt.Errorf("GET %s: %s", url, res.Status)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	if cache != nil {
		cache.Add(url, body)
	}

	return body, nil
}
