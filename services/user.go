package services

import (
	"context"
	"time"
)

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// getUser — критичный сервис, всегда ~10ms
func GetUser(ctx context.Context, userID string) (*User, error) {
	select {
	case <-time.After(10 * time.Millisecond):
		return &User{
			ID:   userID,
			Name: "John Doe",
		}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
