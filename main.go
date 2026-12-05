package main

import (
	"fmt"
	"os"

	"github.com/vinniedotsys/gator/internal/config"
)

type state struct {
	conf	*config.Config 
}

func commandsList() commands {
	return commands{
		handlers: make(map[string]func(*state, command) error),
	}
}


func main() {
	var current_state state
	cfg, err := config.Read() 
	if err != nil {
		fmt.Printf("error reading config: %v", err)
	}

	current_state.conf = &cfg
	current_commands := commandsList()
	current_commands.register("login", handlerLogin)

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
		fmt.Printf("error using command %v: %v", user_command.name, err)
		os.Exit(1)
	}

}
