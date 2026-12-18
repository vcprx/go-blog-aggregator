package main

import (
	"context"

	"github.com/vcprx/go-blog-aggregator/internal/database"
)

func authed(handler func(s *state, cmd command, user database.User) error) func(s *state, cmd command) error {
	return func(s *state, cmd command) error {
		user, err := s.DB.GetUser(context.Background(), s.Config.CurrentUserName)

		if err != nil {
			return err
		}

		return handler(s, cmd, user)
	}
}
