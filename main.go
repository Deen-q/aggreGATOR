package main

import (
	"fmt"

	"github.com/deen-q/gator/internal/config"
)

// import (
// 	"gator/internal/config"
// )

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
