package main

import (
	"context"
	"fmt"
	"gator/internal/database"
	"strconv"
	"time"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	var limit int32
	var err error
	if len(cmd.args) > 0 {
		temp, err := strconv.Atoi(cmd.args[0])
		if err != nil || temp < 1 {
			return fmt.Errorf("Invalid browsing limit: %v", err)
		}
		limit = int32(temp)
	} else {
		limit = post_browsing_default_limit
	}

	postsForUserParams := database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  limit,
	}

	posts, err := s.db.GetPostsForUser(context.Background(), postsForUserParams)
	if err != nil {
		return err
	}

	for _, post := range posts {
		fmt.Printf("Title: %s\n", post.Title)
		fmt.Printf("URL: %s\n", post.Url)
		fmt.Printf("Published: ")
		if post.PublishedAt.Valid {
			fmt.Printf("%v\n", post.PublishedAt.Time.Format(time.RFC3339))
		} else {
			fmt.Printf("unknown\n")
		}
		fmt.Println()
	}

	return nil
}
