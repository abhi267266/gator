package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/abhi267266/Gator/internal/database"
	"github.com/google/uuid"
)

func handlerAddFeed(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 2 {
		fmt.Printf("usage: %s <name> <url>\n", cmd.Name)
		os.Exit(1)
	}

	name := cmd.Args[0]
	url := cmd.Args[1]

	feed, err := s.db.CreateFeed(context.Background(), database.CreateFeedParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		Name:      name,
		Url:       url,
		UserID:    user.ID,
	})
	if err != nil {
		fmt.Printf("couldn't create feed: %v\n", err)
		os.Exit(1)
	}

	_, err = s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
		ID:        uuid.New(),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
		UserID:    user.ID,
		FeedID:    feed.ID,
	})
	if err != nil {
		fmt.Printf("couldn't follow feed: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Feed created successfully:")
	fmt.Printf("%+v\n", feed)
	os.Exit(0)
	return nil
}

func handlerFeeds(s *state, cmd command) error {
	feeds, err := s.db.GetFeeds(context.Background())
	if err != nil {
		fmt.Printf("couldn't get feeds: %v\n", err)
		os.Exit(1)
	}

	if len(feeds) == 0 {
		fmt.Println("No feeds found.")
		os.Exit(0)
	}

	for _, feed := range feeds {
		user, err := s.db.GetUser(context.Background(), feed.UserID)
		if err != nil {
			fmt.Printf("couldn't get user for feed: %v\n", err)
			continue
		}
		fmt.Printf("* %s: %s (by %s)\n", feed.Name, feed.Url, user.Name)
	}
	os.Exit(0)
	return nil
}

func handlerUnfollow(s *state, cmd command, user database.User) error {
	if len(cmd.Args) != 1 {
		fmt.Printf("usage: %s <url>\n", cmd.Name)
		os.Exit(1)
	}
	url := cmd.Args[0]
	feed, err := s.db.GetFeedByURL(context.Background(), url)
	if err != nil {
		fmt.Printf("couldn't get feed: %v\n", err)
		os.Exit(1)
	}
	_, err = s.db.DeleteUserFeed(context.Background(), database.DeleteUserFeedParams{
		UserID: user.ID,
		FeedID: feed.ID,
	})
	if err != nil {
		fmt.Printf("couldn't unfollow feed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Feed unfollowed successfully")
	os.Exit(0)
	return nil
}