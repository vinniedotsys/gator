package main

import (
	"context"
	"errors"

	"github.com/vinniedotsys/gator/internal/database"
)




type command struct {
	name		string
	arguments	[]string
}

type commands struct {
	handlers	map[string]func(*state, command) error
}


func (c *commands) run(s *state, cmd command) error {
	value, ok := c.handlers[cmd.name]
	if !ok {
		return errors.New("command not found")
	}
	return value(s, cmd)
}


func (c *commands) register(name string, f func(*state, command) error) {
	c.handlers[name] = f
}


func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
	user, err := s.db.GetUser(context.Background(), s.conf.CurrentUserName)
	if err != nil {
		return err
	}
	return handler(s, cmd, user)
	}

}
