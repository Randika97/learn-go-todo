package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// Handler bundles the store.
type Handler struct {
	store TodoStore
}

// NewHandler creates a Handler.
func NewHandler(s TodoStore) *Handler {
	return &Handler{store: s}
}

// HandleTodos handles requests to /todos for GET and POST.
// Supports optional query params: q (search), limit, offset for pagination.
func (h *Handler) HandleTodos(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		q := r.URL.Query().Get("q")
		limit := 0
		offset := 0
		if l := r.URL.Query().Get("limit"); l != "" {
			if v, err := strconv.Atoi(l); err == nil && v >= 0 {
				limit = v
			}
		}
		if o := r.URL.Query().Get("offset"); o != "" {
			if v, err := strconv.Atoi(o); err == nil && v >= 0 {
				offset = v
			}
		}
		todos, err := h.store.List(limit, offset, q)
		if err != nil {
			http.Error(w, "failed to list todos", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusOK, todos)
	case http.MethodPost:
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "failed to read body", http.StatusBadRequest)
			return
		}
		var t Todo
		if err := json.Unmarshal(body, &t); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(t.Title) == "" {
			http.Error(w, "title required", http.StatusBadRequest)
			return
		}
		created, err := h.store.Create(t)
		if err != nil {
			http.Error(w, "failed to create todo", http.StatusInternalServerError)
			return
		}
		writeJSON(w, http.StatusCreated, created)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

// HandleTodoByID handles GET/PUT/DELETE to /todos/{id}
func (h *Handler) HandleTodoByID(w http.ResponseWriter, r *http.Request) {
	// path expected: /todos/{id}
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) < 2 {
		http.NotFound(w, r)
		return
	}
	idStr := parts[1]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		t, ok, err := h.store.Get(id)
		if err != nil {
			http.Error(w, "failed to get todo", http.StatusInternalServerError)
			return
		}
		if !ok {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusOK, t)
	case http.MethodPut:
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "failed to read body", http.StatusBadRequest)
			return
		}
		var t Todo
		if err := json.Unmarshal(body, &t); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(t.Title) == "" {
			http.Error(w, "title required", http.StatusBadRequest)
			return
		}
		updated, ok, err := h.store.Update(id, t)
		if err != nil {
			http.Error(w, "failed to update todo", http.StatusInternalServerError)
			return
		}
		if !ok {
			http.NotFound(w, r)
			return
		}
		writeJSON(w, http.StatusOK, updated)
	case http.MethodDelete:
		ok, err := h.store.Delete(id)
		if err != nil {
			http.Error(w, "failed to delete todo", http.StatusInternalServerError)
			return
		}
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("failed to write json: %v", err)
	}
}
