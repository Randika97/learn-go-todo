package main

import (
	"log"
	"net/http"
	"os"
)

func main() {
	// default DB path (can be a path inside a mounted volume in Docker)
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "todos.db"
	}

	var store TodoStore
	sqliteStore, err := NewSQLiteStore(dbPath)
	if err != nil {
		log.Printf("failed to open sqlite store (%v), falling back to in-memory store", err)
		store = NewStore()
	} else {
		store = sqliteStore
	}

	h := NewHandler(store)

	mux := http.NewServeMux()
	mux.HandleFunc("/todos", h.HandleTodos)
	mux.HandleFunc("/todos/", h.HandleTodoByID)

	addr := ":8080"
	log.Printf("Starting server on %s (endpoints: GET/POST /todos, GET/PUT/DELETE /todos/{id})", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Fatalf("server failed: %v", err)
	}
}
