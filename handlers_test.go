package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCreateAndGetTodo(t *testing.T) {
	s := NewStore()
	h := NewHandler(s)

	// create a todo
	payload := map[string]interface{}{"title": "buy milk"}
	b, _ := json.Marshal(payload)
	req := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewReader(b))
	w := httptest.NewRecorder()
	h.HandleTodos(w, req)
	if w.Result().StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 created; got %d", w.Result().StatusCode)
	}

	// list todos
	req2 := httptest.NewRequest(http.MethodGet, "/todos", nil)
	w2 := httptest.NewRecorder()
	h.HandleTodos(w2, req2)
	if w2.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200 ok; got %d", w2.Result().StatusCode)
	}

	var todos []Todo
	if err := json.NewDecoder(w2.Body).Decode(&todos); err != nil {
		t.Fatalf("failed to decode todos: %v", err)
	}
	if len(todos) != 1 || todos[0].Title != "buy milk" {
		t.Fatalf("unexpected todos content: %#v", todos)
	}
}

func TestPaginationAndSearch(t *testing.T) {
	s := NewStore()
	h := NewHandler(s)

	// create some todos
	titles := []string{"buy milk", "write code", "milk the cow", "read book"}
	for _, title := range titles {
		payload := map[string]interface{}{"title": title}
		b, _ := json.Marshal(payload)
		req := httptest.NewRequest(http.MethodPost, "/todos", bytes.NewReader(b))
		w := httptest.NewRecorder()
		h.HandleTodos(w, req)
		if w.Result().StatusCode != http.StatusCreated {
			t.Fatalf("expected 201 created; got %d", w.Result().StatusCode)
		}
	}

	// test pagination: limit=2 offset=1 -> should return the 2nd and 3rd todos by ID
	req := httptest.NewRequest(http.MethodGet, "/todos?limit=2&offset=1", nil)
	w := httptest.NewRecorder()
	h.HandleTodos(w, req)
	if w.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200 ok; got %d", w.Result().StatusCode)
	}
	var page []Todo
	if err := json.NewDecoder(w.Body).Decode(&page); err != nil {
		t.Fatalf("failed to decode page: %v", err)
	}
	if len(page) != 2 {
		t.Fatalf("expected 2 items on page; got %d", len(page))
	}

	// test search q=milk should return items containing milk
	req2 := httptest.NewRequest(http.MethodGet, "/todos?q=milk", nil)
	w2 := httptest.NewRecorder()
	h.HandleTodos(w2, req2)
	if w2.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200 ok; got %d", w2.Result().StatusCode)
	}
	var found []Todo
	if err := json.NewDecoder(w2.Body).Decode(&found); err != nil {
		t.Fatalf("failed to decode search results: %v", err)
	}
	if len(found) != 2 {
		t.Fatalf("expected 2 search results for 'milk'; got %d", len(found))
	}
}
