package main

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/abhi267266/Gator/internal/database"
	"github.com/google/uuid"
)

func handlerRegister(s *state, cmd command) error {
	if len(cmd.Args) == 0 {
		fmt.Println("Usage: register <name>")
		os.Exit(1)
	}

	name := cmd.Args[0]
	id := uuid.New()
	now := time.Now()

	user, err := s.db.CreateUser(context.Background(), database.CreateUserParams{
		ID:        id,
		Name:      name,
		CreatedAt: now,
		UpdatedAt: now,
	})
	if err != nil {
		if strings.Contains(err.Error(), "duplicate") || strings.Contains(err.Error(), "unique") {
			fmt.Println("User already exists")
			os.Exit(1)
		}
		return err
	}

	err = s.cfg.SetUser(name)
	if err != nil {
		return err
	}

	fmt.Printf("User %s created successfully\n", name)
	fmt.Printf("User data: %+v\n", user)
	return nil
}
