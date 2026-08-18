package http

import (
	"github.com/gin-gonic/gin"

	"github.com/Raflirr70/ToDoList.git/internal/delivery/http/handler"
	"github.com/Raflirr70/ToDoList.git/internal/delivery/http/middleware"
)

// SetupRoutes mendaftarkan seluruh endpoint API dan aset statis Web UI
func SetupRoutes(r *gin.Engine, todoHandler *handler.TodoListHandler, userHandler *handler.UserHandler) {
	// 1. Pasang Middleware Global
	r.Use(middleware.RequestLogger())
	r.Use(middleware.CORSMiddleware())

	// 2. Serve Static Frontend Files (HTML, CSS, JS)
	r.Static("/css", "./web/css")
	r.Static("/js", "./web/js")
	r.StaticFile("/", "./web/index.html")
	r.StaticFile("/favicon.ico", "./web/favicon.ico")

	// 3. Health check endpoint
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status":  "ok",
			"message": "Server ToDoList Clean Architecture berjalan lancar!",
		})
	})

	// 4. Grouping Route API v1
	v1 := r.Group("/api/v1")
	{
		// Endpoint Todos
		todos := v1.Group("/todos")
		{
			todos.POST("", todoHandler.Create)              // POST /api/v1/todos
			todos.GET("", todoHandler.GetAll)               // GET /api/v1/todos
			todos.GET("/:id", todoHandler.GetByID)          // GET /api/v1/todos/:id
			todos.PUT("/:id", todoHandler.Update)           // PUT /api/v1/todos/:id
			todos.PATCH("/:id/toggle", todoHandler.ToggleStatus) // PATCH /api/v1/todos/:id/toggle
			todos.DELETE("/:id", todoHandler.Delete)        // DELETE /api/v1/todos/:id
		}

		// Endpoint Users
		users := v1.Group("/users")
		{
			users.POST("/register", userHandler.Register)   // POST /api/v1/users/register
			users.GET("", userHandler.GetAll)               // GET /api/v1/users
			users.GET("/default", userHandler.GetDefault)   // GET /api/v1/users/default
			users.GET("/:id", userHandler.GetByID)          // GET /api/v1/users/:id
		}
	}
}
