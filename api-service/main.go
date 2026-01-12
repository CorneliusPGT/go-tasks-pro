package main

import (
	"api-service/auth"
	"api-service/client"
	"api-service/handlers"
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
)

func main() {
	r := chi.NewRouter()
	srv := &http.Server{
		Addr:    ":8000",
		Handler: r,
	}

	cl := client.New("http://db-service:8001")

	log.Println("API-сервер запущен на :8000")

	r.Route("/api",
		func(r chi.Router) {
			r.Post("/register", handlers.CreateUser(cl))
			r.Post("/login", handlers.Login(cl))
			r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
			})

			r.Group(func(r chi.Router) {
				r.Use(auth.JWTMiddleware)
				r.Post("/tasks", handlers.CreateTask(cl))
				r.Get("/tasks", handlers.GetTaskList(cl))
				r.Get("/tasks/{id}", handlers.GetTaskById(cl))
				r.Delete("/tasks/{id}", handlers.DeleteTaskById(cl))
			})
		},
	)

	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("API-service listen error: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("API-serive shutdown error: %v", err)
	}
}
