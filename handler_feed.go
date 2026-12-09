package main

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vinniedotsys/gator/internal/database"
)

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.arguments) != 2 {
		return fmt.Errorf("register expects 2 args, %v were provided", len(cmd.arguments))
	}

	user, err := s.db.GetUser(context.Background(), s.conf.CurrentUserName)
	if err != nil {
		return err
	}

	params := database.CreateFeedParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name: cmd.arguments[0],
		Url: cmd.arguments[1],
		UserID: user.ID,
	}

	feed, err := s.db.CreateFeed(context.Background(), params)

	if err == nil {
		fmt.Printf("%v subscribed to a new feed:\n%v", user.Name, feed)
	}
	return err
}
