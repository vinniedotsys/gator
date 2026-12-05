package main

import "fmt"



func handlerLogin(s *state, cmd command) error {
	if len(cmd.arguments) != 1 {
		return fmt.Errorf("login expects 1 arg, %v were provided", len(cmd.arguments))
	}
	err := s.conf.SetUser(cmd.arguments[0])
	if err == nil {
		fmt.Printf("username set to: %v", s.conf.CurrentUserName)
	}
	return err
}
