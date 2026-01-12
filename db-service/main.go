package main

import (
	"context"
	"db-service/handlers"
	"db-service/storage"
	"db-service/usecase"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
)

func main() {
	ctx := context.Background()
	s, err := storage.New(ctx)

	if err != nil {
		log.Fatalf("Ошибка подключения к БД: %v", err)
	}
	tUc := usecase.NewTaskUsecase(s)
	defer s.Close()
	r := chi.NewRouter()
	srv := &http.Server{
		Addr:    ":8001",
		Handler: r,
	}
	log.Println("Сервер запущен на :8001")
	r.Post("/tasks", handlers.CreateTask(tUc))
	r.Get("/tasks/{id}", handlers.GetTaskById(tUc))
	r.Delete("/tasks/{id}", handlers.DeleteById(tUc))
	r.Get("/tasks", handlers.GetTaskList(tUc))
	r.Post("/user", handlers.CreateUser(tUc))
	r.Get("/userlist", handlers.GetUserList(tUc))
	r.Post("/checkemail", handlers.GetUserByLogin(tUc))
	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	go func() {
		if err := srv.ListenAndServe(); err != nil && http.ErrServerClosed != nil {
			log.Fatalf("DB-service listen err: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("DB-service shutdown error: %v", err)
	}
}
