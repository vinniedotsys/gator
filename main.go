package main

import (
	"fmt"
	"github.com/vinniedotsys/gator/internal/config"
)

func main() {
	cfg, err := config.Read() 
	if err != nil {
		fmt.Printf("Error reading config: %v", err)
	}

	err = cfg.SetUser("vince")
	if err != nil {
		fmt.Printf("Error writing config: %v", err)
	}

	cfg, err = config.Read() 
	if err != nil {
		fmt.Printf("Error reading config: %v", err)
	}

	fmt.Printf("Config:\n %v", cfg)

}
