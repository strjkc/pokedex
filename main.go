package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"time"

	pokecache "github.com/strjkc/pokedex/internal"
)

var (
	baseURL string = "https://pokeapi.co/api/v2/location-area"
	next    string = ""
	prev    string = ""
	cache   *pokecache.Cache
)

type cliCommand struct {
	name        string
	description string
	callback    func([]string) error
}

var commands map[string]cliCommand

var pokedex map[string]Pokemon

func main() {
	fmt.Println("starting")
	pokedex = map[string]Pokemon{}
	commands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "exit the program",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "display available commands",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "display a list of all locations and areas in the pokemon world",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "display the previous list of all locations and areas in the pokemon world",
			callback:    commandMapB,
		},
		"explore": {
			name:        "explore",
			description: "display all the pokemon in the area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "attempt to catch a certain pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "display pokemon stats",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "display a list of all pokemon that you have caught",
			callback:    commandPokedex,
		},
	}

	scanner := bufio.NewScanner(os.Stdin)
	interval := 5 * time.Second
	cache = pokecache.NewCache(interval)
	for {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		data := cleanInput(scanner.Text())
		if len(data) == 0 {
			continue
		}
		commandText := data[0]
		commandArgs := data[1:]
		command, exists := commands[commandText]
		if exists {
			err := command.callback(commandArgs)
			if err != nil {
				fmt.Println(err)
			}
		} else {
			fmt.Println("Unknown command, use \"help\" to see available commands")
		}
	}
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func commandExit(_ []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(_ []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")
	for _, command := range commands {
		fmt.Printf("%s: %s\n", command.name, command.description)
	}
	return nil
}

type LocationResp struct {
	Count    int        `json:"count"`
	Next     string     `json:"next"`
	Previous string     `json:"previous"`
	Results  []Location `json:"results"`
}

type Location struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func commandMap(_ []string) error {
	var url string
	if len(next) > 0 {
		url = next
	} else {
		url = baseURL
	}
	displayLocations(url)
	return nil
}

func commandMapB(_ []string) error {
	var url string
	if len(prev) > 0 {
		url = prev
	} else {
		fmt.Println("Cant go back")
	}
	displayLocations(url)
	return nil
}

func displayLocations(url string) error {
	item, exists := cache.Get(url)
	if !exists {
		fmt.Printf("\nKey: %s not found in cache!\n", url)
		data, err := getLocations(url)
		if err != nil {
			return err
		}
		baseResp, err := unmarshalLocations(data)
		if err != nil {
			return err
		}
		next, prev = getURLs(baseResp)
		printLocations(baseResp)
	} else {
		fmt.Printf("\nKey: %s FOUND in cache!\n", url)
		baseResp, err := unmarshalLocations(item)
		if err != nil {
			return err
		}
		next, prev = getURLs(baseResp)
		printLocations(baseResp)
	}
	return nil
}

func getLocations(url string) ([]byte, error) {
	fmt.Printf("\nFetching data from URL: %s \n", url)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	fmt.Println("Creating cache entry")
	cache.Add(url, data)
	return data, nil
}

func unmarshalLocations(data []byte) (LocationResp, error) {
	var baseResp LocationResp
	if err := json.Unmarshal(data, &baseResp); err != nil {
		return LocationResp{}, err
	}
	return baseResp, nil
}

func getURLs(data LocationResp) (next, prev string) {
	if len(data.Next) > 0 {
		next = data.Next
	} else {
		next = ""
	}

	if len(data.Previous) > 0 {
		prev = data.Previous
	} else {
		prev = ""
	}

	return
}

func printLocations(data LocationResp) {
	locations := data.Results

	for _, loc := range locations {
		fmt.Println(loc.Name)
	}
}

type Pokename struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func commandExplore(args []string) error {
	area := args[0]
	url := baseURL + "/" + area

	var response struct {
		Encounters []struct {
			Pokemon Pokename `json:"pokemon"`
		} `json:"pokemon_encounters"`
	}

	data, exists := cache.Get(url)
	if !exists {
		fmt.Printf("Key: %s not found in cache!\n", url)
		resp, err := http.Get(url)
		if err != nil {
			return err
		}

		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		cache.Add(url, data)
		if err := json.Unmarshal(data, &response); err != nil {
			return err
		}

	} else {
		fmt.Printf("Key: %s FOUND in cache!\n", url)
		if err := json.Unmarshal(data, &response); err != nil {
			return err
		}
	}

	for _, p := range response.Encounters {
		fmt.Println(p.Pokemon.Name)
	}
	return nil
}

type Pokemon struct {
	Name           string         `json:"name"`
	BaseExperience int            `json:"base_experience"`
	Weight         int            `json:"weight"`
	Height         int            `json:"height"`
	Stats          []PokemonStats `json:"stats"`
	Types          []PokemonType  `json:"types"`
}

type PokemonStats struct {
	BaseStat int `json:"base_stat"`
	Stat     struct {
		Name string `json:"name"`
	} `json:"stat"`
}

type PokemonType struct {
	Type struct {
		Name string `json:"name"`
	} `json:"type"`
}

func commandCatch(args []string) error {
	baseURL := "https://pokeapi.co/api/v2/pokemon"
	pokemonName := args[0]
	url := baseURL + "/" + pokemonName

	fmt.Printf("Throwing a Pokeball at %v...\n", pokemonName)

	pokemon := Pokemon{}

	data, exists := cache.Get(url)
	if !exists {
		resp, err := http.Get(url)
		if err != nil {
			fmt.Println("url error")
			return err
		}

		data, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		cache.Add(url, data)

		if err := json.Unmarshal(data, &pokemon); err != nil {
			return err
		}

	} else {
		// fmt.Println("key FOUND in cache!")
		if err := json.Unmarshal(data, &pokemon); err != nil {
			return err
		}
	}

	chance := 1.0 - (float64(pokemon.BaseExperience) / 100.0)
	roll := rand.Float64()
	// fmt.Printf("\nrolled: %v chance: %v \n", roll, chance)
	if roll > chance {
		fmt.Printf("%v caught!\n", pokemonName)
		// add to pokedex
		pokedex[pokemonName] = pokemon
	} else {
		fmt.Println("Attempt Failed!")
	}

	return nil
}

func commandInspect(args []string) error {
	pokeName := args[0]

	data, exists := pokedex[pokeName]
	if !exists {
		fmt.Printf("%v is not caught yet!\n", pokeName)
		return nil
	}

	fmt.Printf("Name: %v\n", data.Name)
	fmt.Printf("Height: %v\n", data.Height)
	fmt.Printf("Weight: %v\n", data.Weight)
	fmt.Println("Stats:")
	for _, stat := range data.Stats {
		fmt.Printf("  -%v: %v\n", stat.Stat.Name, stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, pokeType := range data.Types {
		fmt.Printf("  - %v\n", pokeType.Type.Name)
	}

	return nil
}

func commandPokedex(_ []string) error {
	fmt.Println("Your Pokedex:")
	for name := range pokedex {
		fmt.Printf(" - %v\n", name)
	}
	return nil
}
