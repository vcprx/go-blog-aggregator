package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vcprx/go-blog-aggregator/internal/database"
)

func handlerAddFeed(s *state, cmd command) error {
	if len(cmd.Args) < 2 {
		return errors.New("Missing arguments: <feed-name> <feed-url>")
	}

	user, err := s.DB.GetUser(context.Background(), s.Config.CurrentUserName)

	if err != nil {
		return err
	}

	params := database.CreateFeedParams{
		ID:        uuid.New(),
		Name:      cmd.Args[0],
		Url:       cmd.Args[1],
		UserID:    user.ID,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	feed, err := s.DB.CreateFeed(context.Background(), params)

	if err != nil {
		return err
	}

	fmt.Println(feed)

	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.DB.GetFeedsWithUser(context.Background())

	if err != nil {
		return err
	}

	for _, feed := range feeds {
		fmt.Println("Feed name: " + feed.Name)
		fmt.Println("Feed url: " + feed.Url)
		fmt.Println("Feed created by: " + feed.Username)
	}

	return nil
}
