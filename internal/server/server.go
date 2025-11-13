package server

import (
	"database/sql"
	"net/http"
	"time"

	"api-test/internal/handlers"
	"api-test/internal/store"
	"api-test/internal/worker"

	"github.com/gin-gonic/gin"
)

func NewServer(db *sql.DB, queue *worker.Queue, port string) *http.Server {
	gin.SetMode(gin.ReleaseMode)

	r := gin.New()
	r.Use(gin.Recovery())

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	taskHandler := &handlers.TaskHandler{SQL: store.NewSQLStore(db)}
	r.POST("/tasks", taskHandler.Create)
	r.GET("/tasks", taskHandler.List)
	r.GET("/tasks/:id", taskHandler.Get)
	r.PUT("/tasks/:id", taskHandler.Update)
	r.DELETE("/tasks/:id", taskHandler.Delete)

	jobsHandler := handlers.NewJobsHandler(queue)
	r.POST("/jobs", jobsHandler.Enqueue)

	asyncHandler := handlers.NewAsyncHandler(queue)
	r.POST("/async", asyncHandler.Enqueue)

	return &http.Server{
		Addr:         ":" + port,
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

}
