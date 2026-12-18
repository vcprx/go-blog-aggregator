package main

import (
	"context"
	"errors"
	"fmt"
	"time"
)

func handlerAggregate(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return errors.New("Missing arguments: <time-between-requests>")
	}

	duration, err := time.ParseDuration(cmd.Args[0])

	if err != nil {
		return err
	}

	fmt.Printf("Collecting feeds every %s\n", duration.String())

	ticker := time.NewTicker(duration)

	for ; ; <-ticker.C {
		err := scrapeFeeds(s)

		if err != nil {
			return err
		}
	}
}

func scrapeFeeds(s *state) error {
	nextFeed, err := s.DB.GetNextFeedToFetch(context.Background())

	if err != nil {
		return err
	}

	feed, err := fetchFeed(context.Background(), nextFeed.Url)

	if err != nil {
		return err
	}

	if err := s.DB.MarkFeedFetched(context.Background(), nextFeed.ID); err != nil {
		return err
	}

	for _, item := range feed.Channel.Item {
		fmt.Printf(" - %s\n", item.Title)
	}

	return nil
}
