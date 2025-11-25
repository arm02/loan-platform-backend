package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"arm02.github.io/loan-platform-backend/internal/app/usecase"
	"arm02.github.io/loan-platform-backend/internal/delivery/http"
	"arm02.github.io/loan-platform-backend/internal/domain"
	"arm02.github.io/loan-platform-backend/internal/infrastucture/cache"
	"arm02.github.io/loan-platform-backend/internal/infrastucture/db"
	"arm02.github.io/loan-platform-backend/internal/pkg/workerpool"
	"github.com/gofiber/fiber/v2"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

func main() {
	dsb := "investortrust:jakarta46@tcp(127.0.0.1:3306)/loan_db?charset=utf8mb4&parseTime=True&loc=Local"
	gormDB, err := gorm.Open(mysql.Open(dsb), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	gormDB.AutoMigrate(&domain.Loan{})

	redisClient := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})
	loadCache := cache.NewLoadCache(redisClient)

	wp := workerpool.NewWorkerPool(10)
	wp.Start()
	defer wp.Stop()

	loanRepo := db.NewLoanRepository(gormDB)
	loanService := usecase.NewLoanService(loanRepo, *wp)

	loanHandler := http.NewLoanHandler(loanService)

	app := fiber.New()

	app.Get("/health", func(c *fiber.Ctx) error {
		loan := &[]domain.Loan{{ID: 1, UserID: 101, Amount: 200000, Status: "SUCCESS"}, {ID: 2, UserID: 101, Amount: 300000, Status: "PENDING"}}
		for i := range *loan {
			loadCache.SetLoan(c.Context(), &(*loan)[i])
		}
		return c.JSON(fiber.Map{
			"status": "OK",
		})
	})
	app.Get("/get-cached/:id", func(c *fiber.Ctx) error {
		id, err := strconv.Atoi(c.Params("id"))
		if err != nil {
			log.Fatalf("id not found")
		}
		loan, err := loadCache.GetLoan(c.Context(), uint(id))
		if err != nil {
			log.Fatalf("error not found")
		}
		return c.JSON(fiber.Map{
			"status": "OK",
			"loan":   loan,
		})
	})
	app.Post("/loans", loanHandler.CreateLoan)
	app.Get("/loans", loanHandler.GetLoans)
	app.Get("/loans/:id", loanHandler.GetLoan)

	go func() {
		if err := app.Listen(":3000"); err != nil {
			log.Fatalf("failed to start server: %v", err)
		}
	}()

	log.Println("Server running on port 3000 ...")

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println(("Shutting down server ..."))

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server exiting")
}
