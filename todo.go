package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Todo struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Done        bool   `json:"done"`
}

type TodoList struct {
	todos  []Todo
	nextID int
}

func NewTodoList() *TodoList {
	return &TodoList{
		todos:  make([]Todo, 0),
		nextID: 1,
	}
}

func (l *TodoList) Add(title string, description string) Todo {
	todo := Todo{
		ID:          l.nextID,
		Title:       title,
		Description: description,
		Done:        false,
	}

	l.todos = append(l.todos, todo)
	l.nextID++
	return todo
}

func (l *TodoList) All() []Todo {
	return l.todos
}

func (l *TodoList) showAll() {
	for _, todo := range l.todos {
		fmt.Printf("%d. %s - %s\n", todo.ID, todo.Title, todo.Description)
	}
}

func LoadTodoList(filename string) (*TodoList, error) {
	data, err := os.ReadFile(filename)
	if os.IsNotExist(err) {
		return NewTodoList(), nil
	}
	if err != nil {
		return nil, err
	}

	var todos []Todo
	if err := json.Unmarshal(data, &todos); err != nil {
		return nil, err
	}
	if todos == nil {
		todos = make([]Todo, 0)
	}

	list := &TodoList{
		todos:  todos,
		nextID: 1,
	}
	for _, todo := range todos {
		if todo.ID >= list.nextID {
			list.nextID = todo.ID + 1
		}
	}

	return list, nil
}

func (l *TodoList) Save(filename string) error {
	data, err := json.MarshalIndent(l.todos, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0600)
}

func main() {
	const filename = "todos.json"

	list, err := LoadTodoList(filename)
	if err != nil {
		fmt.Println("加载待办事项失败:", err)
		return
	}

	defer func() {
		if err := list.Save(filename); err != nil {
			fmt.Println("保存待办事项失败:", err)
		}
	}()

	list.showAll()
}
