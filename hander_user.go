package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vcprx/go-blog-aggregator/internal/database"
)

func handlerUsers(s *state, cmd command) error {
	users, err := s.DB.GetUsers(context.Background())

	if err != nil {
		return err
	}

	for _, user := range users {
		current := ""

		if user.Name == s.Config.CurrentUserName {
			current = " (current)"
		}

		fmt.Printf("* %s%s\n", user.Name, current)
	}

	return nil
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return errors.New("Missing argument: <username>")
	}

	user, err := s.DB.GetUser(context.Background(), cmd.Args[0])

	if err != nil {
		return err
	}

	if err := s.Config.SetUser(user.Name); err != nil {
		return err
	}

	fmt.Printf("Set new user: %s\n", s.Config.CurrentUserName)

	return nil
}

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		return errors.New("Missing argument: <username>")
	}

	params := database.CreateUserParams{
		ID:        uuid.New(),
		Name:      cmd.Args[0],
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	user, err := s.DB.CreateUser(context.Background(), params)

	if err != nil {
		return err
	}

	if err := s.Config.SetUser(user.Name); err != nil {
		return err
	}

	fmt.Printf("Set new user: %s\n", s.Config.CurrentUserName)

	return nil
}

func handlerReset(s *state, cmd command) error {
	if err := s.DB.TruncateUser(context.Background()); err != nil {
		return err
	}

	fmt.Println("User table reset")

	return nil
}
