package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print(">> ")
		scanner.Scan()
		text := scanner.Text()
		cleaned := cleanInput(text)

		if len(cleaned) == 0 {
			continue
		}

		commandName := cleaned[0]
		args := []string{}
		if len(cleaned) > 1 {
			args = cleaned[1:]
		}

		availableCommands := getCommands()

		command, ok := availableCommands[commandName]
		if !ok {
			fmt.Println("Unknown command:", commandName)
			continue
		}

		err := command.callback(cfg, args...)
		if err != nil {
			fmt.Println(err)
		}
	}
}

type clicommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func getCommands() map[string]clicommand {
	return map[string]clicommand{
		"help": {
			name:        "help",
			description: "Displays help information",
			callback:    callbackHelp,
		},
		"map": {
			name:        "map",
			description: "List some Location Areas",
			callback:    callbackMap,
		},
		"mapb": {
			name:        "mapb",
			description: "List some Location Areas (previous page)",
			callback:    callbackMapb,
		},
		"explore": {
			name:        "explore {location_area}",
			description: "List Pokemon in a Location Area",
			callback:    callbackExplore,
		},
		"inspect": {
			name:        "inspect {pokemon_name}",
			description: "Inspect a caught Pokemon",
			callback:    callbackInspect,
		},
		"catch": {
			name:        "catch {pokemon_name}",
			description: "Attempt to catch a Pokemon",
			callback:    callbackCatch,
		},
		"pokedex": {
			name:        "pokedex",
			description: "List all caught Pokemon",
			callback:    callbackPokedex,
		},
		"exit": {
			name:        "exit",
			description: "Exits the application",
			callback:    callbackExit,
		},
	}
}

func cleanInput(str string) []string {
	lowered := strings.ToLower(str)
	words := strings.Fields(lowered) // splits by whitespace, which means multiple spaces are handled
	return words
}
