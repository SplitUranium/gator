package main

import (
	"context"
	"database/sql"
	"encoding/xml"
	"fmt"
	"gator/internal/config"
	"gator/internal/database"
	"html"
	"io"
	"log"
	"net/http"

	"strings"
	"time"

	"github.com/google/uuid"
)

const post_browsing_default_limit = 2

type state struct {
	db  *database.Queries
	cfg *config.Config
}

type command struct {
	name string
	args []string
}

type commands struct {
	cmds map[string]func(*state, command) error
}

type RSSItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

type RSSFeed struct {
	Channel struct {
		Title       string    `xml:"title"`
		Link        string    `xml:"link"`
		Description string    `xml:"description"`
		Item        []RSSItem `xml:"item"`
	} `xml:"channel"`
}

func middlewareLoggedIn(handler func(s *state, cmd command, user database.User) error) func(*state, command) error {
	return func(s *state, cmd command) error {
		user, err := s.db.GetUser(context.Background(), s.cfg.CurrentUserName)
		if err != nil {
			return err
		}
		return handler(s, cmd, user)
	}
}

func fetchFeed(ctx context.Context, feedURL string) (*RSSFeed, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", feedURL, nil)
	if err != nil {
		return nil, fmt.Errorf("Bad http request: %v", err)
	}
	req.Header.Set("User-Agent", "gator")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("Could not retrieve http: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("Error reading response body: %v", err)
	}

	feed := RSSFeed{}
	err = xml.Unmarshal(body, &feed)
	if err != nil {
		return nil, fmt.Errorf("Error unmarshaling xml: %v", err)
	}

	feed.Channel.Title = html.UnescapeString(feed.Channel.Title)
	feed.Channel.Description = html.UnescapeString(feed.Channel.Description)
	for i := range feed.Channel.Item {
		feed.Channel.Item[i].Title = html.UnescapeString(feed.Channel.Item[i].Title)
		feed.Channel.Item[i].Description = html.UnescapeString(feed.Channel.Item[i].Description)
	}

	return &feed, nil

}

func scrapeFeeds(s *state) error {
	nextFeedUrl, err := s.db.GetNextFeedToFetch(context.Background())
	if err != nil {
		return fmt.Errorf("Unable to get feed %s: %v", nextFeedUrl, err)
	}
	nextFeed, err := s.db.FeedFromUrl(context.Background(), nextFeedUrl)
	if err != nil {
		return fmt.Errorf("Error getting feed id for %s: %v", nextFeedUrl, err)
	}

	err = s.db.MarkFeedFetched(context.Background(), nextFeed.ID)
	if err != nil {
		return fmt.Errorf("Error marking feed %s fetched: %v", nextFeedUrl, err)
	}

	feed, err := fetchFeed(context.Background(), nextFeedUrl)
	if err != nil {
		return fmt.Errorf("Error getting feed %s: %v", nextFeedUrl, err)
	}

	if len(feed.Channel.Item) == 0 {
		return fmt.Errorf("No items in feed %s", feed.Channel.Title)
	}

	for _, item := range feed.Channel.Item {

		pubTime := sql.NullTime{}
		if t, err := time.Parse(time.RFC1123Z, item.PubDate); err == nil {
			pubTime = sql.NullTime{
				Time:  t,
				Valid: true,
			}
		} else if t, err := time.Parse(time.RFC3339, item.PubDate); err == nil {
			pubTime = sql.NullTime{
				Time:  t,
				Valid: true,
			}
		}

		postDesc := sql.NullString{}
		if item.Description != "" {
			postDesc = sql.NullString{
				String: item.Description,
				Valid:  true,
			}
		}

		createPostData := database.CreatePostParams{
			ID:          uuid.New(),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
			Title:       item.Title,
			Url:         item.Link,
			Description: postDesc,
			PublishedAt: pubTime,
			FeedID:      nextFeed.ID,
		}

		_, err = s.db.CreatePost(context.Background(), createPostData)
		if err != nil {
			if strings.Contains(err.Error(), "duplicate key") {
				continue
			}
			log.Printf("Error creating post in database: %v", err)
		}
	}

	return nil
}

func (c *commands) run(s *state, cmd command) error {
	handler, ok := c.cmds[cmd.name]
	if !ok {
		return fmt.Errorf("That command does not exist")
	}
	err := handler(s, cmd)
	if err != nil {
		return err
	}
	return nil
}

func (c *commands) register(name string, f func(*state, command) error) {
	c.cmds[name] = f
}
