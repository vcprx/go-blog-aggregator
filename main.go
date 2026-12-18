package main

import (
	"database/sql"
	"log"
	"os"

	_ "github.com/lib/pq"
	"github.com/vcprx/go-blog-aggregator/interna/config"
	"github.com/vcprx/go-blog-aggregator/internal/database"
)

type state struct {
	Config *config.Config
	DB     *database.Queries
}

func main() {
	cfg, err := config.Read()

	if err != nil {
		log.Fatalf("Error reading config: %v", err)
	}

	db, err := sql.Open("postgres", cfg.DbUrl)

	if err != nil {
		log.Fatalf("Failed to connect to db: %v", err)
	}

	s := state{
		Config: &cfg,
		DB:     database.New(db),
	}

	c := commands{
		list: make(map[string]func(s *state, cmd command) error),
	}

	c.register("reset", handlerReset)
	c.register("login", handlerLogin)
	c.register("register", handlerRegister)
	c.register("users", handlerUsers)

	c.register("agg", handlerAggregate)

	c.register("addfeed", authed(handlerAddFeed))
	c.register("feeds", handlerFeeds)

	c.register("follow", authed(handlerFollow))
	c.register("following", authed(handlerFollowing))
	c.register("unfollow", authed(handlerUnfollow))

	c.register("browse", authed(handlerBrowse))

	args := os.Args

	if len(args) < 2 {
		log.Fatalf("Expecting at least 1 argument")
	}

	cmd := command{
		Name: args[1],
		Args: args[2:],
	}
	if err := c.run(&s, cmd); err != nil {
		log.Fatalf("Error running command: %v", err)
	}
}
