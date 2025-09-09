package main

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

type taskRequest struct {
	Task string `json:"task"`
}

var task string = ""

func getTask(c echo.Context) error {
	response := "hello, " + task
	return c.String(http.StatusOK, response)
}

func postTask(c echo.Context) error {
	var req taskRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid request"})
	}
	task = req.Task
	if task == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid task"})
	}
	return c.JSON(http.StatusCreated, map[string]string{"task": task})
}

func main() {
	e := echo.New()

	e.Use(middleware.CORS())
	e.Use(middleware.Logger())

	e.GET("/tasks", getTask)
	e.POST("/tasks", postTask)

	e.Start("localhost:8080")
}
