package handlers

import (
	"api-test/internal/worker"
	"fmt"

	"github.com/gin-gonic/gin"
)

func StreamHandler(queue *worker.Queue) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")

		for {
			select {
			case <-ctx.Done():
				return
			case msg := <-queue.Events():
				fmt.Fprintf(c.Writer, "data: %s\n\n", msg)
				c.Writer.Flush()
			}
		}
	}
}
