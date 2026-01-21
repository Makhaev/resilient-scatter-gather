package services

import (
	"context"
	"math/rand"
	"time"
)

type ContextData struct {
	Messages []string `json:"messages"`
}

// getContext — нестабильный, может быть медленный или падать
func GetContext(ctx context.Context, userID string) (*ContextData, error) {
	delay := time.Duration(100+rand.Intn(2900)) * time.Millisecond
	fail := rand.Intn(10) < 2 // 20% шанс упасть

	select {
	case <-time.After(delay):
		if fail {
			return nil, context.DeadlineExceeded
		}
		return &ContextData{
			Messages: []string{"Hello", "How are you?", "Reminder: Meeting at 3PM"},
		}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
