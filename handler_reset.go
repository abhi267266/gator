package main

import (
	"context"
	"fmt"
	"os"
)

func handlerReset(s *state, cmd command) error {
	err := s.db.DeleteUsers(context.Background())
	if err != nil {
		fmt.Printf("couldn't reset users table: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Database reset successfully!")
	os.Exit(0)
	return nil
}
