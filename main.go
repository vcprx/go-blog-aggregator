package main

import (
	"log"
	"os"

	"github.com/vcprx/go-blog-aggregator/interna/config"
)

type state struct {
	Config *config.Config
}

func main() {
	cfg, err := config.Read()

	if err != nil {
		log.Fatalf("Error reading config: %v", err)
	}

	s := state{
		Config: &cfg,
	}

	c := commands{
		list: make(map[string]func(s *state, cmd command) error),
	}

	c.register("login", handlerLogin)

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
