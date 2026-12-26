package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"sync"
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
	mu     sync.RWMutex
}

func NewTodoList() *TodoList {
	return &TodoList{
		todos:  make([]Todo, 0),
		nextID: 1,
	}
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
	l.mu.RLock()
	defer l.mu.RUnlock()

	data, err := json.MarshalIndent(l.todos, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(filename, data, 0600)
}

type createTodoRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
}

type updateTodoRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Done        *bool   `json:"done"`
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Printf("响应编码失败: %v", err)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func todoIDFromPath(path string) (int, bool) {
	idText := strings.TrimPrefix(path, "/todos/")
	if idText == path || idText == "" {
		return 0, false
	}
	id, err := strconv.Atoi(idText)
	return id, err == nil && id > 0
}

func APIHandler(list *TodoList, filename string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("/todos", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			writeJSON(w, http.StatusOK, list.All())
		case http.MethodPost:
			var request createTodoRequest
			decoder := json.NewDecoder(r.Body)
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&request); err != nil {
				writeError(w, http.StatusBadRequest, "请求体格式错误")
				return
			}

			request.Title = strings.TrimSpace(request.Title)
			request.Description = strings.TrimSpace(request.Description)
			if request.Title == "" {
				writeError(w, http.StatusBadRequest, "title不能为空")
				return
			}

			todo := list.Add(request.Title, request.Description)
			if err := list.Save(filename); err != nil {
				writeError(w, http.StatusInternalServerError, "保存待办事项失败")
				return
			}
			writeJSON(w, http.StatusCreated, todo)
		default:
			writeError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		}
	})

	mux.HandleFunc("/todos/", func(w http.ResponseWriter, r *http.Request) {
		id, ok := todoIDFromPath(r.URL.Path)
		if !ok {
			writeError(w, http.StatusBadRequest, "无效的待办事项ID")
			return
		}

		switch r.Method {
		case http.MethodGet:
			todo, found := list.Find(id)
			if !found {
				writeError(w, http.StatusNotFound, "待办事项不存在")
				return
			}
			writeJSON(w, http.StatusOK, todo)
		case http.MethodPatch:
			var request updateTodoRequest
			decoder := json.NewDecoder(r.Body)
			decoder.DisallowUnknownFields()
			if err := decoder.Decode(&request); err != nil {
				writeError(w, http.StatusBadRequest, "请求体格式错误")
				return
			}
			if request.Title != nil {
				title := strings.TrimSpace(*request.Title)
				if title == "" {
					writeError(w, http.StatusBadRequest, "title不能为空")
					return
				}
				request.Title = &title
			}

			todo, found := list.Update(id, request.Title, request.Description, request.Done)
			if !found {
				writeError(w, http.StatusNotFound, "待办事项不存在")
				return
			}
			if err := list.Save(filename); err != nil {
				writeError(w, http.StatusInternalServerError, "保存待办事项失败")
				return
			}
			writeJSON(w, http.StatusOK, todo)
		case http.MethodDelete:
			if !list.Delete(id) {
				writeError(w, http.StatusNotFound, "待办事项不存在")
				return
			}
			if err := list.Save(filename); err != nil {
				writeError(w, http.StatusInternalServerError, "保存待办事项失败")
				return
			}
			w.WriteHeader(http.StatusNoContent)
		default:
			writeError(w, http.StatusMethodNotAllowed, "不支持的请求方法")
		}
	})

	return mux
}

func main() {
	const (
		filename = "todos.json"
		address  = ":8080"
	)

	list, err := LoadTodoList(filename)
	if err != nil {
		log.Fatal("加载待办事项失败:", err)
	}

	log.Printf("TodoList API正在监听 http://localhost%s", address)
	if err := http.ListenAndServe(address, APIHandler(list, filename)); err != nil {
		log.Fatal(err)
	}
}
