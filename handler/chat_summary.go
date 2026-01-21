package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"resilient-scatter-gather/services"
	"time"
)

type ChatSummary struct {
	User        *services.User        `json:"user"`
	Context     *services.ContextData `json:"context,omitempty"`
	Permissions *services.Permissions `json:"permissions"`
}

func ChatSummaryHandler(w http.ResponseWriter, r *http.Request) {
	userID := r.URL.Query().Get("user_id")
	if userID == "" {
		http.Error(w, "user_id is required", http.StatusBadRequest)
		return
	}

	// общий SLA 200ms
	ctx, cancel := context.WithTimeout(r.Context(), 200*time.Millisecond)
	defer cancel()

	summary := &ChatSummary{}
	errChan := make(chan error, 2) // для критичных сервисов

	//  User
	go func() {
		user, err := services.GetUser(ctx, userID)
		if err != nil {
			errChan <- err
			return
		}
		summary.User = user
		errChan <- nil
	}()

	//  Permissions
	go func() {
		perms, err := services.CheckAccess(ctx, userID)
		if err != nil {
			errChan <- err
			return
		}
		summary.Permissions = perms
		errChan <- nil
	}()

	//  VectorMemory (не критичный)
	contextChan := make(chan *services.ContextData, 1)
	go func() {
		ctxData, _ := services.GetContext(ctx, userID)
		if ctxData != nil {
			contextChan <- ctxData
		}
	}()

	// ждём критичные сервисы
	for i := 0; i < 2; i++ {
		if err := <-errChan; err != nil {
			http.Error(w, "Critical service failed: "+err.Error(), http.StatusInternalServerError)
			return
		}
	}

	// проверяем VectorMemory (не критичный)
	select {
	case summary.Context = <-contextChan:
	default:
		// таймаут — отрубаем VectorMemory, продолжаем
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(summary)
}
