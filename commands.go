package main

import "fmt"

type command struct {
	name string
	args []string
}

type commands struct {
	command_list map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	function, ok := c.command_list[cmd.name]
	if !ok {
		return fmt.Errorf("Command not found\n")
	}
	return function(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.command_list[name] = f
}
