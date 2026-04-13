package main

import (
	"context"
	"fmt"
	"os"
	"strconv"

	"github.com/abhi267266/Gator/internal/database"
)

func handlerBrowse(s *state, cmd command, user database.User) error {
	limit := 2
	if len(cmd.Args) == 1 {
		parsedLimit, err := strconv.Atoi(cmd.Args[0])
		if err != nil {
			fmt.Printf("invalid limit: %v\n", err)
			os.Exit(1)
		}
		limit = parsedLimit
	}

	posts, err := s.db.GetPostsForUser(context.Background(), database.GetPostsForUserParams{
		UserID: user.ID,
		Limit:  int32(limit),
	})
	if err != nil {
		fmt.Printf("couldn't get posts: %v\n", err)
		os.Exit(1)
	}

	for _, post := range posts {
		fmt.Println("---")
		fmt.Printf("Title: %s\n", post.Title)
		fmt.Printf("Link: %s\n", post.Url)
		if post.PublishedAt.Valid {
			fmt.Printf("Published: %s\n", post.PublishedAt.Time.Format("Mon, 02 Jan 2006 15:04:05 MST"))
		}
		if post.Description.Valid {
			fmt.Printf("Description: %s\n", post.Description.String)
		}
	}
	fmt.Println("---")

	os.Exit(0)
	return nil
}
