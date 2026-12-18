package main

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/vcprx/go-blog-aggregator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	if len(cmd.Args) > 1 {
		return errors.New("Expects only 1 optional argument: <limit>")
	}

	limit := 2

	if len(cmd.Args) > 0 {
		if n, err := strconv.Atoi(cmd.Args[0]); err == nil {
			if n > 0 {
				limit = n
			}
		}
	}

	params := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	}

	posts, err := s.DB.GetPostsForUser(context.Background(), params)

	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Println("Title: " + post.Title)
		fmt.Println("URL: " + post.Url)
		fmt.Println("Published: " + post.PublishedAt.String())
		fmt.Println("Description: " + post.Description)
		fmt.Println(strings.Repeat("-", 25))
	}

	return nil
}
