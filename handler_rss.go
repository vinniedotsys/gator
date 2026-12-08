package main

import (
	"context"
	"fmt"

	"github.com/vinniedotsys/gator/internal/rss"
)


func handlerAgg(s *state, cmd command) error {
	if len(cmd.arguments) != 0 {
		return fmt.Errorf("agg expects no arg, %v were provided", len(cmd.arguments))
	}

	url := "https://www.wagslane.dev/index.xml"

	result, err := rss.FetchFeed(context.Background(), url)
	if err == nil {
		fmt.Printf("Result:\n%v", result)
	}
	return err
}
