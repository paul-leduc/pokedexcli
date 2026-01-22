package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"time"

	"github.com/paul-leduc/pokedexcli/internal/pokecache"
)

type cf struct {
	Next        string
	Previous    string
	commands    map[string]cliCommand
	currentPage int
	cache       *pokecache.Cache
	pokedex     map[string]PokemonResponse
}

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *cf, args []string) error
}

func commandExit(cfg *cf, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *cf, args []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")

	for _, value := range cfg.commands {
		fmt.Printf("%s: %s\n", value.name, value.description)
	}

	return nil
}

func commandMap(cfg *cf, args []string) error {
	url := cfg.Next
	if url == "" {
		url = "https://pokeapi.co/api/v2/location-area/"
	}

	names, err := GetLocationAreas(cfg, url)
	if err != nil {
		return err
	}

	for _, n := range names {
		fmt.Println(n)
	}

	return nil
}

func commandMapb(cfg *cf, args []string) error {
	if cfg.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	names, err := GetLocationAreas(cfg, cfg.Previous)
	if err != nil {
		return err
	}

	for _, n := range names {
		fmt.Println(n)
	}

	return nil
}

func commandExplore(cfg *cf, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: explore <area_name>")
	}

	area := args[0]
	fmt.Printf("Exploring %s...\n", area)

	pokemon, err := GetLocationAreaPokemon(cfg, area)
	if err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")
	for _, p := range pokemon {
		fmt.Printf("- %s\n", p)
	}

	return nil
}

func commandCatch(cfg *cf, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: catch <pokemon_name>")
	}

	name := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	p, err := GetPokemon(cfg, name)
	if err != nil {
		return err
	}

	// Higher base experience => harder to catch.
	max := p.BaseExperience
	if max < 1 {
		max = 1
	}
	threshold := 50
	if max < threshold {
		threshold = max
	}

	if rand.Intn(max+1) < threshold {
		if cfg.pokedex == nil {
			cfg.pokedex = make(map[string]PokemonResponse)
		}
		cfg.pokedex[p.Name] = p
		fmt.Printf("%s was caught!\n", p.Name)
		return nil
	}

	fmt.Printf("%s escaped!\n", p.Name)
	return nil
}

func commandInspect(cfg *cf, args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("usage: inspect <pokemon_name>")
	}

	name := args[0]
	p, ok := cfg.pokedex[name]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", p.Name)
	fmt.Printf("Height: %d\n", p.Height)
	fmt.Printf("Weight: %d\n", p.Weight)

	fmt.Println("Stats:")
	for _, s := range p.Stats {
		fmt.Printf("\t-%s: %d\n", s.Stat.Name, s.BaseStat)
	}

	fmt.Println("Types:")
	for _, t := range p.Types {
		fmt.Printf("\t- %s\n", t.Type.Name)
	}

	return nil
}

func commandPokedex(cfg *cf, args []string) error {
	fmt.Println("Your Pokedex:")
	for name := range cfg.pokedex {
		fmt.Printf("	- %s\n", name)
	}
	return nil
}

func main() {
	rand.Seed(time.Now().UnixNano())

	commands := map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Displays a page of locations",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous page of locations",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Explore a location area and list the Pokemon found there",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Catch a Pokemon and add it to your Pokedex",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Inspect a caught Pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all caught Pokemon",
			callback:    commandPokedex,
		},
	}

	c := &cf{
		Next:        "",
		Previous:    "",
		commands:    commands,
		currentPage: 1,
		cache:       pokecache.NewCache(5 * time.Second),
		pokedex:     make(map[string]PokemonResponse),
	}
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Pokedex > ")

		if !scanner.Scan() {
			break
		}

		line := scanner.Text()
		words := cleanInput(line)
		if len(words) > 0 {
			cmd, ok := commands[words[0]]
			if ok {
				args := []string{}
				if len(words) > 1 {
					args = words[1:]
				}

				err := cmd.callback(c, args)
				if err != nil {
					fmt.Println(fmt.Errorf("error: %w", err))
				}
			} else {
				fmt.Println("Unknown command")
			}
		}
	}
}
