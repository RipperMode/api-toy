package handlers

import (
	"net/http"
	"sync"

	"api-test/internal/worker"

	"github.com/gin-gonic/gin"
)

type AsyncHandler struct {
	Queue  *worker.Queue
	nextID int64
	mu     sync.Mutex
}

func NewAsyncHandler(queue *worker.Queue) *AsyncHandler {
	return &AsyncHandler{Queue: queue}
}

func (h *AsyncHandler) Enqueue(c *gin.Context) {
	var body struct {
		Payload string `json:"payload"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || body.Payload == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "payload required"})
		return
	}

	h.mu.Lock()
	h.nextID++
	id := h.nextID
	h.mu.Unlock()

	job := worker.Job{ID: id, Payload: body.Payload}
	if !h.Queue.Enqueue(job) {
		c.JSON(http.StatusServiceUnavailable, gin.H{"error": "queue full"})
		return
	}

	c.JSON(http.StatusAccepted, gin.H{
		"status": "queued",
		"jobID":  id,
	})
}
