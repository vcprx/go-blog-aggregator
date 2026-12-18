package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vcprx/go-blog-aggregator/internal/database"
)

func handlerFollow(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return errors.New("Missing arguments: <feed-url>")
	}

	feed, err := s.DB.GetFeedByUrl(context.Background(), cmd.Args[0])

	if err != nil {
		return err
	}

	user, err := s.DB.GetUser(context.Background(), s.Config.CurrentUserName)

	if err != nil {
		return err
	}

	params := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	follow, err := s.DB.CreateFeedFollow(context.Background(), params)

	if err != nil {
		return err
	}

	fmt.Printf("User %s followed feed %s\n", follow.UserName, follow.FeedName)

	return nil
}

func handlerFollowing(s *state, cmd command) error {
	follows, err := s.DB.GetFeedFollowsForUser(context.Background(), s.Config.CurrentUserName)

	if err != nil {
		return err
	}

	fmt.Printf("%s (you) are following feeds:\n", s.Config.CurrentUserName)

	for _, follow := range follows {
		fmt.Printf("- %s created by %s\n", follow.FeedName, follow.OwnerName)
	}

	return nil
}
