package main

import (
	"context"
	"fmt"
	"gator/internal/database"
	"time"

	"github.com/google/uuid"
)

func handlerFollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("No url given")
	}

	feed, err := s.db.FeedFromUrl(context.Background(), cmd.args[0])
	if err != nil {
		return fmt.Errorf("Error getting feed from given url: %v", err)
	}

	feedFollowParams := database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	}

	_, err = s.db.CreateFeedFollow(context.Background(), feedFollowParams)
	if err != nil {
		return fmt.Errorf("Error following feed: %v", err)
	}

	fmt.Printf("Feed name: %s, current user: %s\n", feed.Name, s.cfg.CurrentUserName)
	return nil
}
