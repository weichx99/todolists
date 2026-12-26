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
		t.Fatalf("新列表待办数量 = %d, 希望 0", len(list.All()))
	}
}

func TestSaveAndLoadTodoList(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "todos.json")

	list := model.NewTodoList()
	list.Add("学习 Go", "掌握文件持久化")

	if err := storage.Save(list, filename); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := storage.Load(filename)
	if err != nil {
		t.Fatalf("LoadTodoList() error = %v", err)
	}

	todos := loaded.All()
	if len(todos) != 1 {
		t.Fatalf("加载的待办数量 = %d, 希望 1", len(todos))
	}
	if todos[0].Title != "学习 Go" {
		t.Fatalf("待办标题 = %q, 希望 %q", todos[0].Title, "学习 Go")
	}
	if len(loaded.All()) != 1 {
		t.Fatalf("loaded 待办数量 = %d, 希望 1", len(loaded.All()))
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
		bytes.NewBufferString(`{"title":"学习 HTTP","description":"实现 API"}`),
	)
	apiHandler.ServeHTTP(createResponse, createRequest)

	if createResponse.Code != http.StatusCreated {
		t.Fatalf("POST /todos 状态码 = %d, 希望 %d", createResponse.Code, http.StatusCreated)
	}

	var created model.Todo
	if err := json.Unmarshal(createResponse.Body.Bytes(), &created); err != nil {
		t.Fatalf("解析创建响应失败: %v", err)
	}
	if created.ID != 1 || created.Done {
		t.Fatalf("创建的待办事项 = %+v", created)
	}

	updateResponse := httptest.NewRecorder()
	updateRequest := httptest.NewRequest(
		http.MethodPatch,
		"/todos/1",
		bytes.NewBufferString(`{"done":true}`),
	)
	apiHandler.ServeHTTP(updateResponse, updateRequest)

	if updateResponse.Code != http.StatusOK {
		t.Fatalf("PATCH /todos/1 状态码 = %d, 希望 %d", updateResponse.Code, http.StatusOK)
	}

	var updated model.Todo
	if err := json.Unmarshal(updateResponse.Body.Bytes(), &updated); err != nil {
		t.Fatalf("解析更新响应失败: %v", err)
	}
	if !updated.Done {
		t.Fatal("PATCH 后待办事项应为已完成")
	}

	listResponse := httptest.NewRecorder()
	listRequest := httptest.NewRequest(http.MethodGet, "/todos", nil)
	apiHandler.ServeHTTP(listResponse, listRequest)

	var todos []model.Todo
	if err := json.Unmarshal(listResponse.Body.Bytes(), &todos); err != nil {
		t.Fatalf("解析列表响应失败: %v", err)
	}
	if len(todos) != 1 || !todos[0].Done {
		t.Fatalf("GET /todos 响应 = %+v", todos)
	}
}

func TestAPINotFoundAndDelete(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "todos.json")
	list := model.NewTodoList()
	todo := list.Add("待删除事项", "")
	apiHandler := handler.APIHandler(list, filename)

	deleteResponse := httptest.NewRecorder()
	deleteRequest := httptest.NewRequest(http.MethodDelete, "/todos/1", nil)
	apiHandler.ServeHTTP(deleteResponse, deleteRequest)

	if deleteResponse.Code != http.StatusNoContent {
		t.Fatalf("DELETE /todos/1 状态码 = %d, 希望 %d", deleteResponse.Code, http.StatusNoContent)
	}
	if len(list.All()) != 0 {
		t.Fatal("删除后列表应为空")
	}

	foundResponse := httptest.NewRecorder()
	foundRequest := httptest.NewRequest(http.MethodGet, "/todos/"+strconv.Itoa(todo.ID), nil)
	apiHandler.ServeHTTP(foundResponse, foundRequest)
	if foundResponse.Code == http.StatusOK {
		t.Fatal("已删除的事项不应被找到")
	}
}
