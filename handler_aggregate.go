package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
	"github.com/vcprx/go-blog-aggregator/internal/database"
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

		params := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Description: item.Description,
			FeedID:      nextFeed.ID,
		}

		post, err := s.DB.CreatePost(context.Background(), params)

		if err != nil {
			if pq.As(err, pqerror.UniqueViolation) != nil {
				continue
			} else {
				fmt.Errorf("Error on creating a post: %v", err)
			}
		}

		fmt.Printf("Created a post: %s\n", post.Title)
	}

	return nil
}
