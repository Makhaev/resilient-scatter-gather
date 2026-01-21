package services

import (
	"context"
	"time"
)

type Permissions struct {
	CanViewChat bool `json:"can_view_chat"`
}

// checkAccess — критичный, 50ms
func CheckAccess(ctx context.Context, userID string) (*Permissions, error) {
	select {
	case <-time.After(50 * time.Millisecond):
		return &Permissions{CanViewChat: true}, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
