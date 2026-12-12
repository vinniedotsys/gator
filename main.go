package main

import (
	"fmt"
	"os"
	_ "github.com/lib/pq"
	"database/sql"
	"github.com/vinniedotsys/gator/internal/config"
	"github.com/vinniedotsys/gator/internal/database"
)

type state struct {
	conf	*config.Config
	db	*database.Queries
}

func commandsListMap() commands {
	return commands{
		handlers: make(map[string]func(*state, command) error),
	}
}


func commandsList() commands{
	commandMap := map[string]func(*state, command) error{
		"login":     handlerLogin,
		"register":  handlerRegister,
		"reset":     handlerReset,
		"users":     handlerUsers,
		"agg":       handlerAgg,
		"addfeed":   middlewareLoggedIn(handlerAddFeed),
		"feeds":     handlerGetFeeds,
		"follow":    middlewareLoggedIn(handlerFollow),
		"following": middlewareLoggedIn(handlerFollowing),
	}	

	current_commands := commandsListMap()
	for name, handler := range commandMap {
		current_commands.register(name, handler)
	}
	return current_commands
}


func main() {
	var current_state state
	cfg, err := config.Read() 
	if err != nil {
		fmt.Printf("error reading config: %v", err)
		os.Exit(1)
	}

	current_state.conf = &cfg

	dbURL := current_state.conf.DbURL
	db, err := sql.Open("postgres", dbURL)
	if err != nil {
		fmt.Printf("error connecting to DB: %v")
		os.Exit(1)
	}
	current_state.db = database.New(db)

	current_commands := commandsList()

	if len(os.Args) < 2 {
		fmt.Println("command name required")
		os.Exit(1)
	}
	user_command := command{
		name: os.Args[1],
		arguments: os.Args[2:],
	}

	err = current_commands.run(&current_state, user_command)
	if err != nil {
		fmt.Printf("error using command %v: %v\n", user_command.name, err)
		os.Exit(1)
	}

}
