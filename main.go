package main

import (
	"log"
	"net/http"
	"resilient-scatter-gather/handler"
)

func main() {
	http.HandleFunc("/chat_summary", handler.ChatSummaryHandler)

	log.Println("Server started at :8080")
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}
