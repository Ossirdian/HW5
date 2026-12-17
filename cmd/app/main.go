package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-pet-shop/internal/config"
	"go-pet-shop/internal/handlers"
	"go-pet-shop/internal/handlers/order"
	"go-pet-shop/internal/handlers/product"
	"go-pet-shop/internal/handlers/user"
	"go-pet-shop/internal/lib/logger"
	"go-pet-shop/internal/storage/postgres"

	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
)

func main() {
	cfg := config.MustLoad()

	// Settings logger
	log := logger.SetupLogger(cfg.Env)
	log.Info("starting the project...", slog.String("env", cfg.Env))

	// Settings and started database
	ctx, cancel := context.WithTimeout(context.Background(), cfg.DatabaseTimeout)
	defer cancel()

	storage, err := postgres.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Error("failed to init storage", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer func() {
		if err := storage.Close(); err != nil {
			log.Error("failed to close storage", slog.String("error", err.Error()))
		}
		log.Info("storage closed")
	}()

	// Handlers
	orderHandler := order.New(log, storage)
	productHandler := product.New(log, storage)
	userHandler := user.New(log, storage)

	// Init router
	router := newRouter(log, userHandler)
	router.Get("/health", handlers.StatusHandler)
	router.Post("/orders", orderHandler.CreateOrder)
	router.Post("/checkout", orderHandler.PlaceOrder)
	router.Post("/orders/{id}/items", orderHandler.AddOrderItem)
	router.Get("/orders/{id}", orderHandler.GetOrderByID)
	router.Get("/users/{email}/orders", orderHandler.GetOrdersByUserEmail)
	router.Get("/users/{email}/history", userHandler.GetUserOrderHistory)
	router.Get("/products", productHandler.GetAllProducts)
	router.Get("/products/popular", productHandler.GetPopularProducts)
	router.Get("/products/{id}", productHandler.GetProductByID)
	router.Post("/products", productHandler.CreateProduct)
	router.Delete("/products/{id}", productHandler.DeleteProduct)
	router.Put("/products/{id}", productHandler.UpdateProduct)
	router.Get("/users", userHandler.GetAllUsers)
	router.Post("/users", userHandler.CreateUser)

	// Settings and started server
	srv := &http.Server{
		Addr:         cfg.Address,
		Handler:      router,
		ReadTimeout:  cfg.Timeout,
		WriteTimeout: cfg.Timeout,
		IdleTimeout:  cfg.IdleTimeout,
	}

	// Запуск сервера в горутине для graceful shutdown
	go func() {
		log.Info("Starting server on", slog.String("address", cfg.Address))
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Error("Server error", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	// Graceful shutdown
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	<-stop // Ждем сигнал завершения

	log.Info("Shutting down server...")

	ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Error("Server shutdown error", slog.String("error", err.Error()))
	}

	log.Info("Server stopped gracefully")
}

func newRouter(log *slog.Logger, userHandler *user.Handler) *chi.Mux {
	router := chi.NewRouter()
	router.Use(middleware.RequestID)
	router.Use(middleware.Recoverer)
	router.Use(logger.CustomLogger(log))
	router.Use(swaggerCORS)
	router.Get("/users/{email}", userHandler.GetUserByEmail)
	return router
}

func swaggerCORS(next http.Handler) http.Handler {
	const swaggerOrigin = "http://localhost:8081"

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Vary", "Origin")
		if r.Header.Get("Origin") != swaggerOrigin {
			next.ServeHTTP(w, r)
			return
		}

		w.Header().Set("Access-Control-Allow-Origin", swaggerOrigin)
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}
