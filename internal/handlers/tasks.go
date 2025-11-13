package handlers

import (
	"net/http"

	"api-test/internal/store"

	"github.com/gin-gonic/gin"
)

type TaskHandler struct {
	// replace MemStore with the interface you need; keeping concrete for speed:
	SQL *store.SQLStore
}

func (h *TaskHandler) Create(c *gin.Context) {
	var input struct {
		Title string `json:"title" binding:"required"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid input"})
		return
	}
	ctx := c.Request.Context()
	t, err := h.SQL.Create(ctx, input.Title)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "db error"})
		return
	}
	c.JSON(http.StatusCreated, t)
}

func (h *TaskHandler) List(c *gin.Context) {
	ts, err := h.SQL.List(c.Request.Context())
	if err != nil {
		c.JSON(500, gin.H{"error": "db error"})
		return
	}
	c.JSON(http.StatusOK, ts)
}

func (h *TaskHandler) Get(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	t, found, err := h.SQL.Get(c.Request.Context(), id)
	if err != nil {
		c.JSON(500, gin.H{"error": "db error"})
		return
	}
	if !found {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	c.JSON(200, t)
}

func (h *TaskHandler) Update(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var input struct {
		Title string `json:"title"`
		Done  bool   `json:"done"`
	}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(400, gin.H{"error": "invalid input"})
		return
	}
	t, found, err := h.SQL.Update(c.Request.Context(), id, input.Title, input.Done)
	if err != nil {
		c.JSON(500, gin.H{"error": "db error"})
		return
	}
	if !found {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	c.JSON(200, t)
}

func (h *TaskHandler) Delete(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	okDel, err := h.SQL.Delete(c.Request.Context(), id)
	if err != nil {
		c.JSON(500, gin.H{"error": "db error"})
		return
	}
	if !okDel {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}
	c.Status(http.StatusNoContent)
}
