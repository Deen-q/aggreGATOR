package main

import (
	"fmt"
	"log"
	"os"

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
	s := &state{cfg: &cfg}

	fmt.Println(s)

	c := commands{cmds: make(map[string]func(*state, command) error)}
	c.register("login", handlerLogin)

	cliArgs := os.Args
	if len(cliArgs) < 2 {
		// 1st = program name which is ignored (?)
		fmt.Errorf("less than 2 args")
		os.Exit(1) // or use log.Fatal
	}

	// at first I thought there were just 2 args, 0 and 1
	// cmdName := cliArgs[0]
	cmdName := cliArgs[1]
	// cmdArgs := cliArgs[1]
	cmdArgs := cliArgs[2:]
	cmd := command{name: cmdName, args: cmdArgs}

	err = c.run(s, cmd)
	if err != nil {
		log.Fatal(err)
	}
}
