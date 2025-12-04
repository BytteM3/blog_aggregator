package main

import (
	"fmt"
	"log"
	"os"

	"github.com/BytteM3/blog_aggregator/internal/config"
)

func main() {
	//creating config
	cfg, err := config.Read()
	if err != nil {
		log.Fatalf("error reading config: %v", err)
	}

	//creating state
	s := &state{
		cfg: &cfg,
	}
	//creating commands map
	cmds := cliCommands{
		handlers: make(map[string]func(*state, command) error),
	}

	cmds.register("login", handlerLogin)
	// parsing arguments
	if len(os.Args) < 2 {
		fmt.Println("insufficient arguments")
		os.Exit(1)
	}

	name := os.Args[1]
	args := os.Args[2:]

	cmd := command{
		name: name,
		args: args,
	}
	// running handlers
	err = cmds.run(s, cmd)
	if err != nil {
		fmt.Printf("error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("config: %+v\n", s.cfg.CurrentUser)
}
