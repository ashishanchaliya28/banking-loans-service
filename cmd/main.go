package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/banking-superapp/loans-service/config"
	"github.com/banking-superapp/loans-service/handler"
	"github.com/banking-superapp/loans-service/repository"
	"github.com/banking-superapp/loans-service/service"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/gofiber/fiber/v2/middleware/requestid"
)

func main() {
	cfg := config.Load()

	mongoClient, err := repository.NewMongoClient(cfg.MongoAtlasURI)
	if err != nil {
		log.Fatalf("MongoDB connection failed: %v", err)
	}
	defer mongoClient.Disconnect(context.Background())

	db := mongoClient.Database("banking_loans")
	if err := repository.CreateIndexes(db); err != nil {
		log.Fatalf("Failed to create indexes: %v", err)
	}

	loanRepo := repository.NewLoanRepo(db)
	offerRepo := repository.NewOfferRepo(db)
	emiRepo := repository.NewEMIRepo(db)
	docRepo := repository.NewDocRepo(db)

	loanSvc := service.NewLoanService(loanRepo, offerRepo, emiRepo, docRepo)
	loanHandler := handler.NewLoanHandler(loanSvc)

	app := fiber.New(fiber.Config{
		AppName:      cfg.ServiceName,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 30 * time.Second,
	})

	app.Use(recover.New())
	app.Use(requestid.New())
	app.Use(logger.New())

	app.Get("/health", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok", "service": cfg.ServiceName})
	})

	v1 := app.Group("/v1")
	loans := v1.Group("/loans")
	loans.Get("/offers", loanHandler.GetOffers)
	loans.Post("/apply", loanHandler.ApplyLoan)
	loans.Get("/", loanHandler.GetLoans)
	loans.Get("/:id", loanHandler.GetLoan)
	loans.Post("/:id/documents", loanHandler.UploadDocument)
	loans.Get("/:id/schedule", loanHandler.GetEMISchedule)
	loans.Post("/:id/foreclose", loanHandler.Foreclose)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("Starting %s on port %s", cfg.ServiceName, cfg.Port)
		if err := app.Listen(":" + cfg.Port); err != nil {
			log.Fatalf("Server error: %v", err)
		}
	}()

	<-quit
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = app.ShutdownWithContext(ctx)
}
