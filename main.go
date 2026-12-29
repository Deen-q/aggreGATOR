package main

import (
	"fmt"

	"github.com/deen-q/gator/internal/config"
)

type state struct {
	cfg *config.Config
}

/*
s            		// *state
s.cfg        		// *config.Config
s.cfg.SetUser(...)  // method on Config
*/

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Println(err)
		return
	}

	err = cfg.SetUser("deen-q")
	if err != nil {
		fmt.Println(err)
		return
	}

	cfg, err = config.Read()
	if err != nil {
		fmt.Println(err)
		return
	}
	fmt.Println(cfg)
}
