package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"weichx/todolists/model"
	"weichx/todolists/storage"
)

type createTodoRequest struct {
	Title       string `json:"title" binding:"required"`
	Description string `json:"description"`
}

type updateTodoRequest struct {
	Title       *string `json:"title"`
	Description *string `json:"description"`
	Done        *bool   `json:"done"`
}

func todoID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("id"))
	return id, err == nil && id > 0
}

func APIHandler(list *model.TodoList, filename string) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())

	todos := router.Group("/todos")
	todos.GET("", func(c *gin.Context) {
		c.JSON(http.StatusOK, list.All())
	})
	todos.POST("", func(c *gin.Context) {
		var request createTodoRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}

		request.Title = strings.TrimSpace(request.Title)
		request.Description = strings.TrimSpace(request.Description)
		if request.Title == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "title cannot be empty"})
			return
		}

		todo := list.Add(request.Title, request.Description)
		if err := storage.Save(list, filename); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save todo items"})
			return
		}
		c.JSON(http.StatusCreated, todo)
	})
	todos.GET("/:id", func(c *gin.Context) {
		id, ok := todoID(c)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo ID"})
			return
		}
		todo, found := list.Find(id)
		if !found {
			c.JSON(http.StatusNotFound, gin.H{"error": "Todo item not found"})
			return
		}
		c.JSON(http.StatusOK, todo)
	})
	todos.PATCH("/:id", func(c *gin.Context) {
		id, ok := todoID(c)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo ID"})
			return
		}

		var request updateTodoRequest
		if err := c.ShouldBindJSON(&request); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request body"})
			return
		}
		if request.Title != nil {
			title := strings.TrimSpace(*request.Title)
			if title == "" {
				c.JSON(http.StatusBadRequest, gin.H{"error": "title cannot be empty"})
				return
			}
			request.Title = &title
		}

		todo, found := list.Update(id, request.Title, request.Description, request.Done)
		if !found {
			c.JSON(http.StatusNotFound, gin.H{"error": "Todo item not found"})
			return
		}
		if err := storage.Save(list, filename); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save todo items"})
			return
		}
		c.JSON(http.StatusOK, todo)
	})
	todos.DELETE("/:id", func(c *gin.Context) {
		id, ok := todoID(c)
		if !ok {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid todo ID"})
			return
		}
		if !list.Delete(id) {
			c.JSON(http.StatusNotFound, gin.H{"error": "Todo item not found"})
			return
		}
		if err := storage.Save(list, filename); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save todo items"})
			return
		}
		c.Status(http.StatusNoContent)
	})

	return router
}
