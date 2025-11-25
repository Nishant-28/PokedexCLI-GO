# PokedexCLI-GO

A Command Line Interface (CLI) application written in Go that allows users to interact with a Pokedex. Users can search for Pokémon, view their stats, and get information about different types and abilities.

## Features
- Search for Pokémon by name or ID
- View detailed stats including HP, Attack, Defense, Speed, and more
- Get information about Pokémon types and abilities
- User-friendly command line interface

## Installation
1. Make sure you have Go installed on your machine. You can download it from [here](https://golang.org/dl/).
2. Clone this repository:
    ```bash
    git clone https://github.com/yourusername/pokedexcli-go.git
    cd pokedexcli-go
    go build
    ./pokedexcli-go
    ```
3. Alternatively, you can install it using `go get`:
    ```bash
    go get -u github.com/yourusername/pokedexcli-go
    ```

## Usage
Run the application from the command line:
```bash
./pokedexcli-go
```
You can use the following commands:
- `search <name|id>`: Search for a Pokémon by its name or ID.
- `stats <name|id>`: View detailed stats of a Pokémon.
- `types <type>`: Get information about a specific Pokémon type.
- `abilities <ability>`: Get information about a specific Pokémon ability.
- `help`: Display help information about commands.
- `exit`: Exit the application.

## Contributing
Contributions are welcome! Please fork the repository and create a pull request with your changes. Make sure to follow the existing code style and include tests for any new features.