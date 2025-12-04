package main

import (
	"fmt"

	"github.com/BytteM3/blog_aggregator/internal/config"
)

type state struct {
	cfg *config.Config
}

type command struct {
	name string
	args []string
}

type cliCommands struct {
	handlers map[string]func(*state, command) error
}

func (c *cliCommands) run(s *state, cmd command) error {
	handler, ok := c.handlers[cmd.name]
	if !ok {
		return fmt.Errorf("unknown command: %v", cmd.name)
	}

	err := handler(s, cmd)

	return err
}

func (c *cliCommands) register(name string, f func(*state, command) error) {
	c.handlers[name] = f
}

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) < 1 {
		return fmt.Errorf("no username provided")
	}

	err := s.cfg.SetUser(cmd.args[0])
	if err != nil {
		return err
	}

	fmt.Printf("Username set to %v\n", cmd.args[0])
	return nil
}
