package main

import (
	"path/filepath"
	"testing"
)

func TestLoadTodoListFromMissingFile(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "todos.json")

	list, err := LoadTodoList(filename)
	if err != nil {
		t.Fatalf("LoadTodoList() error = %v", err)
	}
	if len(list.All()) != 0 {
		t.Fatalf("新列表待办数量 = %d, 希望 0", len(list.All()))
	}
}

func TestSaveAndLoadTodoList(t *testing.T) {
	filename := filepath.Join(t.TempDir(), "todos.json")

	list := NewTodoList()
	list.Add("学习 Go", "掌握文件持久化")

	if err := list.Save(filename); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := LoadTodoList(filename)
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
	if loaded.nextID != 2 {
		t.Fatalf("nextID = %d, 希望 2", loaded.nextID)
	}
}
