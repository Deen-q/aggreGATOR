package main

import "fmt"

// command{name: "login", args: []string{"alice"}}
type command struct {
	name string
	args []string
}

// var login = command{
// 	name: "login",
// 	args: []string{""},
// }

type commands struct {
	cmds map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	f := c.cmds[cmd.name]
	if f == nil {
		return fmt.Errorf("command %s, does not exist", cmd.name)
	}

	// return runcmd(s.cfg, cmd.name)
	return f(s, cmd)
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.cmds[name] = f
}
