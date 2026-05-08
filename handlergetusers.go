package main

import (
	"context"
	"fmt"
)

func handlerGetUsers(s *state, cmd command) error {
	users, err := s.db.GetUsers(context.Background())
	if err != nil {
		return fmt.Errorf("Error retreiving users: %v", err)
	}
	for _, u := range users {
		fmt.Print(u.Name)
		if u.Name == s.cfg.CurrentUserName {
			fmt.Printf(" (current)")
		}
		fmt.Printf("\n")
	}
	return nil
}
