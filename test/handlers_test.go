package test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	httpHandlers "todolist/http"
	"todolist/todo"

	"github.com/gorilla/mux"
)

func setupRouter() *mux.Router {
	list := todo.NewList()
	handlers := httpHandlers.NewHttpHandlers(list)

	r := mux.NewRouter()
	r.HandleFunc("/tasks", handlers.HandleCreate).Methods(http.MethodPost)
	r.HandleFunc("/tasks/{id}", handlers.HandleGetTask).Methods(http.MethodGet)

	return r
}

func TestCreateTask_Success(t *testing.T) {
	router := setupRouter()

	body := map[string]string{
		"title":       "Test task",
		"description": "Test description",
	}

	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewReader(b))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201 Created, got %d", rec.Code)
	}
}

func TestCreateTask_ValidationError_EmptyTitle(t *testing.T) {
	router := setupRouter()

	body := map[string]string{
		"title":       "",
		"description": "desc",
	}

	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewReader(b))
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400 Bad Request, got %d", rec.Code)
	}
}

func TestGetTask_NotFound(t *testing.T) {
	router := setupRouter()

	req := httptest.NewRequest(http.MethodGet, "/tasks/999", nil)
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status 404 Not Found, got %d", rec.Code)
	}
}

func TestCreateTask_DuplicateCreation_NoConflict(t *testing.T) {
	router := setupRouter()

	body := map[string]string{
		"title":       "Same title",
		"description": "desc",
	}

	b, _ := json.Marshal(body)

	req1 := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewReader(b))
	rec1 := httptest.NewRecorder()
	router.ServeHTTP(rec1, req1)

	req2 := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewReader(b))
	rec2 := httptest.NewRecorder()
	router.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusCreated {
		t.Fatalf("expected status 201 Created on duplicate creation, got %d", rec2.Code)
	}
}
