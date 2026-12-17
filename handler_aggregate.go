package main

import (
	"context"
	"fmt"
)


func handlerAggregate(s *state, cmd command) error {
	url := "https://www.wagslane.dev/index.xml"

	feed, err := fetchFeed(context.Background(), url)

	if err != nil {
		return err
	}

	fmt.Println(feed)
	
	return nil
}