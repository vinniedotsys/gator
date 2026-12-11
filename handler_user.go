package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vinniedotsys/gator/internal/database"
)



func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("login expects 1 arg, %v were provided", len(cmd.arguments))
	}
	user, err := s.db.GetUser(context.Background(), cmd.arguments[0])
	if err != nil {
		return err
	}
	err = s.conf.SetUser(user.Name)
	if err == nil {
		fmt.Printf("logged into account: %v", s.conf.CurrentUserName)
	}
	return err
}


func handlerRegister(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("register expects 1 arg, %v were provided", len(cmd.arguments))
	}
	params := database.CreateUserParams {
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: cmd.arguments[0],
	}
	user, err := s.db.CreateUser(context.Background(), params)
	if err != nil {
		return err
	}
	err = s.conf.SetUser(user.Name)	
	if err == nil {
		fmt.Printf("new user set: %v", user.Name)
	}
	return err
}

func handlerReset(s *state, cmd command) error {
	if len(cmd.arguments) != 0 {
		return fmt.Errorf("reset expects no arg, %v were provided", len(cmd.arguments))
	}

	err := s.db.DeleteUsers(context.Background())
	if err == nil {
		fmt.Println("All users have been deleted")
	}
	return err
}
func handlerUsers(s *state, cmd command) error {
	if len(cmd.arguments) != 0 {
		return fmt.Errorf("users expects no arg, %v were provided", len(cmd.arguments))
	}

	users, err := s.db.GetUsers(context.Background())
	if err == nil {
		fmt.Println("Registered users:")
		for _, user := range users {
			var to_print string
			to_print = user.Name
			if user.Name == s.conf.CurrentUserName {
				to_print += " (current)"
			}
			fmt.Println(to_print)
		}
	}
	return err
}

func handlerFollowing(s *state, cmd command) error {
	if len(cmd.arguments) != 0 {
		return fmt.Errorf("following expects no arg, %v were provided", len(cmd.arguments))
	}

	user, err := s.db.GetUser(context.Background(), s.conf.CurrentUserName)
	if err != nil {
		return err
	}

	follows, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err == nil {
		fmt.Printf("%v follows:\n", s.conf.CurrentUserName)
		for _, follow := range follows {
			fmt.Printf("  - %v\n", follow.Feed)
		}
	}

	return err
}
