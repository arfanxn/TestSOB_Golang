package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"

	"sob-test/config"
	"sob-test/controllers"
	"sob-test/database"
	"sob-test/middlewares"
	"sob-test/routers"
	"sob-test/services"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// DB (GORM) with retry logic
	log.Println("Connecting to database...")
	var dbConnected bool
	for i := 0; i < 30; i++ { // Retry for up to 30 seconds
		if err := database.Connect(cfg.DatabaseURL); err != nil {
			log.Printf("db connect attempt %d: %v", i+1, err)
			time.Sleep(1 * time.Second)
			continue
		}
		dbConnected = true
		break
	}
	if !dbConnected {
		log.Fatalf("failed to connect to database after 30 attempts")
	}
	log.Println("Database connected successfully")
	defer database.Close()

	// RabbitMQ with retry logic
	log.Println("Connecting to RabbitMQ...")
	var amqpConn *amqp.Connection
	var amqpConnected bool
	for i := 0; i < 30; i++ { // Retry for up to 30 seconds
		var err error
		amqpConn, err = amqp.Dial(cfg.RabbitURL)
		if err != nil {
			log.Printf("amqp dial attempt %d: %v", i+1, err)
			time.Sleep(1 * time.Second)
			continue
		}
		amqpConnected = true
		break
	}
	if !amqpConnected {
		log.Fatalf("failed to connect to RabbitMQ after 30 attempts")
	}
	log.Println("RabbitMQ connected successfully")
	defer amqpConn.Close()

	msgService := services.NewMessageService()
	tenants := services.NewTenantManager()

	tc := controllers.NewTenantController(amqpConn, msgService, tenants, cfg.Workers)

	jwtMid := &middlewares.JWTMiddleware{
		PublicKeyPEM: cfg.JWTPublic,
		Issuer:       cfg.JWTIssuer,
		Audience:     cfg.JWTAud,
	}

	router := routers.NewRouter(tc, jwtMid)

	srv := &http.Server{
		Addr:    ":" + cfg.HTTPPort,
		Handler: router,
	}

	go func() {
		log.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	// graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")

	ctxSh, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctxSh); err != nil {
		log.Printf("server shutdown err: %v", err)
	}

	// stop consumers
	tenants.StopAll()

	// allow a short grace for jobs to finish (workers themselves should drain)
	time.Sleep(500 * time.Millisecond)

	log.Println("shutdown complete")
}
