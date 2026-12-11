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
	if err != nil {
		return err
	}

	params_follow := database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID: user.ID,
		FeedID: feed.ID,
	}

	_, err = s.db.CreateFeedFollow(context.Background(), params_follow)
	if err == nil {
		fmt.Printf("%v subscribed to a new feed:\n%v", user.Name, feed.Name)
	}
	return err
}


func handlerGetFeeds(s *state, cmd command) error {
	if len(cmd.arguments) != 0 {
		return fmt.Errorf("feeds expects no arg, %v were provided", len(cmd.arguments))
	}

	feeds, err := s.db.GetFeeds(context.Background())
	if err == nil {
		fmt.Println("Feeds:")
		fmt.Println("| Name | URL | User |")
		for _, feed := range feeds {
			var to_print string
			to_print = "| " + feed.Name + " | " + feed.Url + " | " + feed.Name_2 + " |"
			fmt.Println(to_print)
		}
	}
	return err



}
func handlerFollow(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("follow expects 1 arg, %v were provided", len(cmd.arguments))
	}

	feed_id, err := s.db.GetFromURL(context.Background(), cmd.arguments[0])
	if err != nil {
		return err
	}
	user, err := s.db.GetUser(context.Background(), s.conf.CurrentUserName)
	if err != nil {
		return err
	}

	params := database.CreateFeedFollowParams{
		ID: uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID: user.ID,
		FeedID: feed_id,
	}

	feed_follow, err := s.db.CreateFeedFollow(context.Background(), params)
	if err == nil {
		fmt.Printf("%v followed the %v feed", feed_follow.UserName, feed_follow.FeedName)
	}

	return err
}

