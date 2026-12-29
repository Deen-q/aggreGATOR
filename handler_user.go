package main

import (
	"errors"
	"fmt"
)

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return errors.New("login handler expects a single arg, the username")
	}
	// s.cfg.CurrentUserName = cmd.name
	// s.cfg.CurrentUserName = cmd.args[0]
	err := s.cfg.SetUser(cmd.args[0])
	if err != nil {
		return fmt.Errorf("failed to set user: %w", err)
	}
	fmt.Printf("user: '%s' has been set\n", s.cfg.CurrentUserName)

	return nil
}
