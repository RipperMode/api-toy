package handlers

import (
	"math/rand"
	"net/http"
	"time"

	"api-test/internal/worker"

	"github.com/gin-gonic/gin"
)

type JobsHandler struct {
	Queue *worker.Queue
}

func NewJobsHandler(q *worker.Queue) *JobsHandler {
	return &JobsHandler{Queue: q}
}

func (h *JobsHandler) Enqueue(c *gin.Context) {
	count := 5
	for i := 0; i < count; i++ {
		id := time.Now().UnixNano() + int64(i)
		payload := randomString(5)
		h.Queue.Enqueue(worker.Job{ID: id, Payload: payload})
	}

	c.JSON(http.StatusAccepted, gin.H{"status": "queued", "count": count})
}

func randomString(n int) string {
	letters := []rune("abcdefghijklmnopqrstuvwxyz")
	rand.Seed(time.Now().UnixNano())
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}
