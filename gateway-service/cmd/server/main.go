package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"docuflow/gateway/internal/api"
	"docuflow/gateway/internal/model"
	"docuflow/gateway/internal/queue"
	"docuflow/gateway/internal/store"
)

func main() {
	log.Println("Starting DocuFlow Gateway Service...")

	// 1. Configuration (defaults with Env override)
	port := getEnv("PORT", "8080")
	processorURL := getEnv("PROCESSOR_URL", "http://localhost:5000")
	dbPath := getEnv("DATABASE_PATH", "./docuflow.db")
	staticDir := getEnv("STATIC_DIR", "./static")

	log.Printf("Config: Port=%s, ProcessorURL=%s, DB=%s, StaticDir=%s", port, processorURL, dbPath, staticDir)

	// 2. Initialize Database Store
	dbStore, err := store.NewStore(dbPath)
	if err != nil {
		log.Fatalf("Critical error initializing database store: %v", err)
	}
	defer func() {
		if err := dbStore.Close(); err != nil {
			log.Printf("Error closing DB: %v", err)
		}
	}()
	log.Println("Database connection established & schema verified.")

	// Initialize WebSocket Event Hub
	wsHub := api.NewHub()
	go wsHub.Run()
	log.Println("WebSocket Event Hub initialized and running.")

	// 3. Initialize & Start Dispatcher Worker Queue
	dispatcher := queue.NewDispatcher(dbStore, processorURL, 3, func(doc *model.Document) {
		event := map[string]interface{}{
			"event": "document_updated",
			"data":  doc,
		}
		bytes, err := json.Marshal(event)
		if err == nil {
			wsHub.Broadcast(bytes)
		}
	})
	dispatcher.Start()
	defer dispatcher.Stop()

	// 4. Wire Handlers and Setup Router
	handlers := api.NewHandlers(dbStore, dispatcher, wsHub)
	router := api.SetupRouter(handlers, staticDir)

	// 5. Setup Server
	serverAddr := fmt.Sprintf(":%s", port)
	srv := &http.Server{
		Addr:         serverAddr,
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// 6. Run Server in background
	go func() {
		log.Printf("Http Gateway Server listening on http://localhost:%s", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server listen failed: %v", err)
		}
	}()

	// 7. Graceful Shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("Shutting down Gateway Server gracefully...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("DocuFlow Gateway Service stopped successfully.")
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
