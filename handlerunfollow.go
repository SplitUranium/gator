package main

import (
	"context"
	"fmt"
	"gator/internal/database"
)

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("No url given")
	}
	feedURL := cmd.args[0]

	unfollowParams := database.UnfollowFeedParams{
		Url:    feedURL,
		UserID: user.ID,
	}

	err := s.db.UnfollowFeed(context.Background(), unfollowParams)
	if err != nil {
		return err
	}

	return nil
}
