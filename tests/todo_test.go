package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"testing"

	"weichx/todolists/handler"
	"weichx/todolists/model"
	"weichx/todolists/storage"
)

func TestLoadTodoListFromMissingFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "todos.json")

	list, err := storage.Load(filename)
	if err != nil {
		t.Fatalf("LoadTodoList() error = %v", err)
	}
	if len(list.All()) != 0 {
		t.Fatalf("New todo list count = %d, want 0", len(list.All()))
	}
}

func TestSaveAndLoadTodoList(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "todos.json")

	list := model.NewTodoList()
	list.Add("Learn Go", "Understand file persistence")

	if err := storage.Save(list, filename); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := storage.Load(filename)
	if err != nil {
		t.Fatalf("LoadTodoList() error = %v", err)
	}

	todos := loaded.All()
	if len(todos) != 1 {
		t.Fatalf("Loaded todo count = %d, want 1", len(todos))
	}
	if todos[0].Title != "Learn Go" {
		t.Fatalf("Todo title = %q, want %q", todos[0].Title, "Learn Go")
	}
	if len(loaded.All()) != 1 {
		t.Fatalf("Loaded todo count = %d, want 1", len(loaded.All()))
	}
}

func TestAPIListCreateAndUpdate(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "todos.json")
	list := model.NewTodoList()
	apiHandler := handler.APIHandler(list, filename)

	createResponse := httptest.NewRecorder()
	createRequest := httptest.NewRequest(
		http.MethodPost,
		"/todos",
		bytes.NewBufferString(`{"title":"Learn HTTP","description":"Build an API"}`),
	)
	apiHandler.ServeHTTP(createResponse, createRequest)

	if createResponse.Code != http.StatusCreated {
		t.Fatalf("POST /todos status = %d, want %d", createResponse.Code, http.StatusCreated)
	}

	var created model.Todo
	if err := json.Unmarshal(createResponse.Body.Bytes(), &created); err != nil {
		t.Fatalf("Failed to parse create response: %v", err)
	}
	if created.ID != 1 || created.Done {
		t.Fatalf("Created todo = %+v", created)
	}

	updateResponse := httptest.NewRecorder()
	updateRequest := httptest.NewRequest(
		http.MethodPatch,
		"/todos/1",
		bytes.NewBufferString(`{"done":true}`),
	)
	apiHandler.ServeHTTP(updateResponse, updateRequest)

	if updateResponse.Code != http.StatusOK {
		t.Fatalf("PATCH /todos/1 status = %d, want %d", updateResponse.Code, http.StatusOK)
	}

	var updated model.Todo
	if err := json.Unmarshal(updateResponse.Body.Bytes(), &updated); err != nil {
		t.Fatalf("Failed to parse update response: %v", err)
	}
	if !updated.Done {
		t.Fatal("Todo should be completed after PATCH")
	}

	listResponse := httptest.NewRecorder()
	listRequest := httptest.NewRequest(http.MethodGet, "/todos", nil)
	apiHandler.ServeHTTP(listResponse, listRequest)

	var todos []model.Todo
	if err := json.Unmarshal(listResponse.Body.Bytes(), &todos); err != nil {
		t.Fatalf("Failed to parse todo list response: %v", err)
	}
	if len(todos) != 1 || !todos[0].Done {
		t.Fatalf("GET /todos response = %+v", todos)
	}
}

func TestAPINotFoundAndDelete(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "todos.json")
	list := model.NewTodoList()
	todo := list.Add("Todo to delete", "")
	apiHandler := handler.APIHandler(list, filename)

	deleteResponse := httptest.NewRecorder()
	deleteRequest := httptest.NewRequest(http.MethodDelete, "/todos/1", nil)
	apiHandler.ServeHTTP(deleteResponse, deleteRequest)

	if deleteResponse.Code != http.StatusNoContent {
		t.Fatalf("DELETE /todos/1 status = %d, want %d", deleteResponse.Code, http.StatusNoContent)
	}
	if len(list.All()) != 0 {
		t.Fatal("Todo list should be empty after deletion")
	}

	foundResponse := httptest.NewRecorder()
	foundRequest := httptest.NewRequest(http.MethodGet, "/todos/"+strconv.Itoa(todo.ID), nil)
	apiHandler.ServeHTTP(foundResponse, foundRequest)
	if foundResponse.Code == http.StatusOK {
		t.Fatal("Deleted todo should not be found")
	}
}
