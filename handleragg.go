package main

import (
	"fmt"
	"time"
)

func handlerAgg(s *state, cmd command) error {
	if len(cmd.args) == 0 {
		return fmt.Errorf("Error: a time between requests is required")
	}
	timeBetweenReqs, err := time.ParseDuration(cmd.args[0])
	if err != nil {
		return fmt.Errorf("Invalid duration format: %v", err)
	}
	fmt.Printf("Collecting feeds every %v\n", timeBetweenReqs)
	ticker := time.NewTicker(timeBetweenReqs)
	for ; ; <-ticker.C {
		err = scrapeFeeds(s)
		if err != nil {
			return err
		}
	}

	// feed, err := fetchFeed(context.Background(), "https://www.wagslane.dev/index.xml")
	//
	//	if err != nil {
	//		return fmt.Errorf("Error in aggregator function: %v", err)
	//	}
	//
	// fmt.Printf("%+v\n", feed)
	// return nil
}
