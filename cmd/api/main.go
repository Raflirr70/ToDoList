package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/Raflirr70/ToDoList.git/internal/config"
	httpDelivery "github.com/Raflirr70/ToDoList.git/internal/delivery/http"
	"github.com/Raflirr70/ToDoList.git/internal/delivery/http/handler"
	"github.com/Raflirr70/ToDoList.git/internal/repository"
	"github.com/Raflirr70/ToDoList.git/internal/usecase"
	"github.com/Raflirr70/ToDoList.git/pkg/database"
)

func main() {
	// 1. Muat Konfigurasi
	cfg := config.LoadConfig()

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 2. Inisialisasi Database PostgreSQL
	db, err := database.InitPostgres(cfg)
	if err != nil {
		log.Printf("⚠️  Database error: %v. Pastikan PostgreSQL menyala dan migrasi sudah dijalankan.", err)
	} else {
		defer db.Close()
	}

	// 3. Inisialisasi Repository
	userRepo := repository.NewPostgresUserRepository(db)
	todoRepo := repository.NewPostgresTodoListRepository(db)

	// Inisialisasi default user jika database tersambung
	if db != nil {
		_, _ = userRepo.EnsureDefaultUser()
	}

	// 4. Inisialisasi Usecase
	userUsecase := usecase.NewUserUsecase(userRepo)
	todoUsecase := usecase.NewTodoListUsecase(todoRepo, userRepo)

	// 5. Inisialisasi Handler
	userHandler := handler.NewUserHandler(userUsecase)
	todoHandler := handler.NewTodoListHandler(todoUsecase)

	// 6. Setup Gin & Routes (termasuk static HTML, CSS, JS)
	router := gin.Default()
	httpDelivery.SetupRoutes(router, todoHandler, userHandler)

	// 7. Jalankan Server
	serverAddr := ":" + cfg.AppPort
	log.Printf("🚀 Server ToDoList aktif di http://localhost:%s", cfg.AppPort)
	if err := router.Run(serverAddr); err != nil {
		log.Fatalf("❌ Gagal menyalakan server: %v", err)
	}
}
