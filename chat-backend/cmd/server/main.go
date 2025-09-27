package main

import (
	"log"
	"net/http"

	"chat-backend-llm/internal/api"
)

func main() {
	// WS endpoint
	http.HandleFunc("/ws", api.ChatWSHandler)

	// Health
	http.HandleFunc("/health", api.HealthHandler)

	addr := ":8086"
	log.Printf("🚀 WebSocket server running on ws://localhost%s/ws", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
