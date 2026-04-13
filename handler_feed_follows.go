package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/abhi267266/Gator/internal/database"
	"github.com/google/uuid"
)

func handlerFollow(s *state, cmd command, user database.User) error {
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

	ff, err := s.db.CreateFeedFollow(context.Background(), database.CreateFeedFollowParams{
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

	fmt.Printf("Successfully followed %s as user %s\n", ff.FeedName, ff.UserName)
	os.Exit(0)
	return nil
}

func handlerFollowing(s *state, cmd command, user database.User) error {
	ffs, err := s.db.GetFeedFollowsForUser(context.Background(), user.ID)
	if err != nil {
		fmt.Printf("couldn't get feed follows: %v\n", err)
		os.Exit(1)
	}

	if len(ffs) == 0 {
		fmt.Println("No feed follows found.")
		os.Exit(0)
	}

	for _, ff := range ffs {
		fmt.Printf("* %s\n", ff.FeedName)
	}

	os.Exit(0)
	return nil
}
