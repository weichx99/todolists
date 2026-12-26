package storage

import (
	"encoding/json"
	"os"

	"weichx/todolists/model"
)

func Load(filename string) (*model.TodoList, error) {
	data, err := os.ReadFile(filename)
	if os.IsNotExist(err) {
		return model.NewTodoList(), nil
	}
	if err != nil {
		return nil, err
	}

	var todos []model.Todo
	if err := json.Unmarshal(data, &todos); err != nil {
		return nil, err
	}
	if todos == nil {
		todos = make([]model.Todo, 0)
	}
	return model.FromTodos(todos), nil
}

func Save(list *model.TodoList, filename string) error {
	data, err := json.MarshalIndent(list.All(), "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filename, data, 0600)
}
