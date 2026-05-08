package main

import (
	"context"
	"fmt"
)

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		return fmt.Errorf("Error retreiving feeds: %v", err)
	}

	for _, feed := range feeds {
		username, err := s.db.UserNameFromID(context.Background(), feed.UserID)
		if err != nil {
			return err
		}
		fmt.Printf("Feed name: %s, url: %s, created by: %s\n", feed.Name, feed.Url, username)
	}

	return nil
}
