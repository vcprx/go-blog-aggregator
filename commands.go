package main

import "errors"

type command struct {
	Name string
	Args []string
}

type commands struct {
	list map[string]func(s *state, cmd command) error
}

func (c *commands) register(name string, callback func(s *state, cmd command) error) {
	c.list[name] = callback
}

func (c *commands) run(s *state, cmd command) error {
	callback, ok := c.list[cmd.Name]

	if !ok {
		return errors.New("Command does not exist")
	}

	if err := callback(s, cmd); err != nil {
		return err
	}

	return nil
}
