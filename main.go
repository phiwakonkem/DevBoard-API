package main

import (
	"net/http"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type Priority string
type Status string

const (
	Low    Priority = "low"
	Medium Priority = "medium"
	High   Priority = "high"

	Todo       Status = "todo"
	InProgress Status = "inprogress"
	Done       Status = "done"
)

type Task struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	Description string    `json:"description"`
	Priority    Priority  `json:"priority"`
	Status      Status    `json:"status"`
	CreatedAt   time.Time `json:"createdAt"`
}

type CreateTaskRequest struct {
	Title       string   `json:"title" binding:"required"`
	Description string   `json:"description"`
	Priority    Priority `json:"priority" binding:"required"`
	Status      Status   `json:"status" binding:"required"`
}

type MoveTaskRequest struct {
	Status Status `json:"status" binding:"required"`
}

var tasks = []Task{
	{ID: "1", Title: "Setup AfriHaul Domain", Description: "Entities and interfaces", Priority: High, Status: Done, CreatedAt: time.Now()},
	{ID: "2", Title: "Build Application Layer", Description: "CQRS with MediatR", Priority: High, Status: Done, CreatedAt: time.Now()},
	{ID: "3", Title: "Setup PostgreSQL", Description: "EF Core + migrations", Priority: Medium, Status: Done, CreatedAt: time.Now()},
	{ID: "4", Title: "Build API Controllers", Description: "Shipments and Carriers", Priority: High, Status: InProgress, CreatedAt: time.Now()},
	{ID: "5", Title: "Go backend for DevBoard", Description: "REST API with Gin", Priority: High, Status: InProgress, CreatedAt: time.Now()},
	{ID: "6", Title: "Angular frontend for AfriHaul", Description: "Shipper and Carrier dashboards", Priority: High, Status: Todo, CreatedAt: time.Now()},
}

func main() {
	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://localhost:4200"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE"},
		AllowHeaders:     []string{"Content-Type"},
		AllowCredentials: true,
	}))

	api := r.Group("/api")
	{
		api.GET("/tasks", getTasks)
		api.POST("/tasks", createTask)
		api.PATCH("/tasks/:id/move", moveTask)
		api.DELETE("/tasks/:id", deleteTask)
	}

	r.Run(":8080")
}

func getTasks(c *gin.Context) {
	c.JSON(http.StatusOK, tasks)
}

func createTask(c *gin.Context) {
	var req CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	task := Task{
		ID:          uuid.New().String(),
		Title:       req.Title,
		Description: req.Description,
		Priority:    req.Priority,
		Status:      req.Status,
		CreatedAt:   time.Now(),
	}
	tasks = append(tasks, task)
	c.JSON(http.StatusCreated, task)
}

func moveTask(c *gin.Context) {
	id := c.Param("id")
	var req MoveTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	for i, t := range tasks {
		if t.ID == id {
			tasks[i].Status = req.Status
			c.JSON(http.StatusOK, tasks[i])
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
}

func deleteTask(c *gin.Context) {
	id := c.Param("id")
	for i, t := range tasks {
		if t.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			c.JSON(http.StatusNoContent, nil)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "task not found"})
}