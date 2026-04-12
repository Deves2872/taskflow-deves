package main

import (
	"log"
	"net/http"

	"taskflow/internal/config"
	"taskflow/internal/db"
	"taskflow/internal/handler"
	"taskflow/internal/middleware"
	"taskflow/internal/repository"
	"taskflow/internal/service"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"

	_ "taskflow/docs"

	httpSwagger "github.com/swaggo/http-swagger"
)

// @title TaskFlow API
// @version 1.0
// @description Task management backend API
// @host localhost:8080
// @BasePath /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization

func main() {
	// ===== Load Config =====
	cfg := config.Load()

	// ===== Initialize DB =====
	dbPool := db.NewDB(cfg.DBURL)
	defer dbPool.Close()

	// ===== Router =====
	r := chi.NewRouter()

	// Global middleware
	r.Use(chiMiddleware.Logger)
	r.Use(chiMiddleware.Recoverer)
	r.Use(chiMiddleware.RequestID)
	r.Use(middleware.RecoverMiddleware)

	// ===== Public Routes =====

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("OK"))
	})

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	// ===== Dependency Injection =====

	userRepo := repository.NewUserRepository(dbPool)
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	authHandler := handler.NewAuthHandler(authService)

	projectRepo := repository.NewProjectRepository(dbPool)
	projectService := service.NewProjectService(projectRepo)
	projectHandler := handler.NewProjectHandler(projectService)

	taskRepo := repository.NewTaskRepository(dbPool)
	taskService := service.NewTaskService(taskRepo)
	taskHandler := handler.NewTaskHandler(taskService)

	authMiddleware := middleware.NewAuthMiddleware(cfg.JWTSecret)

	// ===== Auth Routes =====

	r.Route("/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
	})

	// ===== Protected Routes =====

	r.Route("/projects", func(r chi.Router) {
		r.Use(authMiddleware.Handler)

		r.Get("/", projectHandler.GetProjects)
		r.Post("/", projectHandler.CreateProject)

		r.Get("/{id}", projectHandler.GetProject)
		r.Put("/{id}", projectHandler.UpdateProject)
		r.Delete("/{id}", projectHandler.DeleteProject)

		// ===== Create/Get Tasks =====
		r.Get("/{id}/tasks", taskHandler.GetTasks)
		r.Post("/{id}/tasks", taskHandler.CreateTask)
	})

	r.Route("/tasks", func(r chi.Router) {
		r.Use(authMiddleware.Handler)

		r.Patch("/{id}", taskHandler.UpdateTask)
		r.Delete("/{id}", taskHandler.DeleteTask)
	})

	// ===== Start Server =====
	log.Println("Server running on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
