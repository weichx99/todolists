package model

import "sync"

type Todo struct {
	ID          int    `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Done        bool   `json:"done"`
}

type TodoList struct {
	todos  []Todo
	nextID int
	mu     sync.RWMutex
}

func NewTodoList() *TodoList {
	return &TodoList{
		todos:  make([]Todo, 0),
		nextID: 1,
	}
}

func FromTodos(todos []Todo) *TodoList {
	list := NewTodoList()
	list.todos = append(list.todos, todos...)
	for _, todo := range todos {
		if todo.ID >= list.nextID {
			list.nextID = todo.ID + 1
		}
	}
	return list
}

func (l *TodoList) Add(title string, description string) Todo {
	l.mu.Lock()
	defer l.mu.Unlock()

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
	l.mu.RLock()
	defer l.mu.RUnlock()

	todos := make([]Todo, len(l.todos))
	copy(todos, l.todos)
	return todos
}

func (l *TodoList) Find(id int) (Todo, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	for _, todo := range l.todos {
		if todo.ID == id {
			return todo, true
		}
	}
	return Todo{}, false
}

func (l *TodoList) Update(id int, title *string, description *string, done *bool) (Todo, bool) {
	l.mu.Lock()
	defer l.mu.Unlock()

	for i := range l.todos {
		if l.todos[i].ID != id {
			continue
		}
		if title != nil {
			l.todos[i].Title = *title
		}
		if description != nil {
			l.todos[i].Description = *description
		}
		if done != nil {
			l.todos[i].Done = *done
		}
		return l.todos[i], true
	}
	return Todo{}, false
}

func (l *TodoList) Delete(id int) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	for i := range l.todos {
		if l.todos[i].ID == id {
			l.todos = append(l.todos[:i], l.todos[i+1:]...)
			return true
		}
	}
	return false
}
