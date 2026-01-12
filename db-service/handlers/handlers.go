package handlers

import (
	"db-service/usecase"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

var (
	ErrEmptyTaskName = errors.New("поле name обязательно")
	ErrBadJson       = errors.New("неверный JSON")
)

func CreateTask(tu *usecase.TaskUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name   string `json:"name"`
			UserId int    `json:"user_id"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, "неверный JSON", http.StatusBadRequest)
			return
		}
		taskID, err := tu.CreateTask(r.Context(), req.Name, req.UserId)
		if err != nil {
			if errors.Is(err, usecase.ErrEmptyTaskName) || errors.Is(err, usecase.ErrTaskNameTooLong) {
				http.Error(w, err.Error(), http.StatusBadRequest)

			} else {
				http.Error(w, "не удалось создать задачу", http.StatusInternalServerError)
			}
			return
		}
		response := map[string]int{"id": taskID}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(response)

	}
}

func GetTaskById(tu *usecase.TaskUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		userIdStr := r.Header.Get("X-User-ID")
		userID, err := strconv.Atoi(userIdStr)
		task, err := tu.GetTaskById(r.Context(), idStr, userID)
		if err != nil {
			switch {
			case errors.Is(err, usecase.ErrEmptyId), errors.Is(err, usecase.ErrWrongId):
				http.Error(w, err.Error(), http.StatusBadRequest)
			case errors.Is(err, usecase.ErrNotFoundTask):
				http.Error(w, err.Error(), http.StatusNotFound)
			default:
				http.Error(w, "не удалось получить задачу", http.StatusInternalServerError)
			}
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(task)
	}
}

func DeleteById(tu *usecase.TaskUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := chi.URLParam(r, "id")
		userIdStr := r.Header.Get("X-User-ID")
		userID, err := strconv.Atoi(userIdStr)
		idDel, err := tu.DeleteById(r.Context(), idStr, userID)
		if err != nil {
			switch {
			case errors.Is(err, usecase.ErrEmptyId), errors.Is(err, usecase.ErrWrongId):
				http.Error(w, err.Error(), http.StatusBadRequest)
			case errors.Is(err, usecase.ErrNotFoundTask):
				http.Error(w, err.Error(), http.StatusNotFound)
			default:
				http.Error(w, "не удалось удалить задачу", http.StatusInternalServerError)
			}
			return
		}
		response := map[string]int{"id": idDel}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(response)
	}
}

func GetTaskList(tu *usecase.TaskUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userIdStr := r.Header.Get("X-User-ID")
		userID, err := strconv.Atoi(userIdStr)
		taskList, err := tu.GetTaskList(r.Context(), userID)
		if err != nil {
			http.Error(w, "не удалось получить данные из БД", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(taskList)
	}
}

func GetUserList(tu *usecase.TaskUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userList, err := tu.GetUserList(r.Context())
		if err != nil {
			http.Error(w, "не удалось получить данные из БД", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(userList)
	}
}

func CreateUser(tu *usecase.TaskUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var cred struct {
			Login    string `json:"login"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&cred); err != nil {
			http.Error(w, "неверный JSON", http.StatusBadRequest)
			return
		}
		err := tu.CreateUser(r.Context(), cred.Login, cred.Password)
		if err != nil {
			switch {
			case errors.Is(err, usecase.ErrEmptyCredentials):
				http.Error(w, err.Error(), http.StatusBadRequest)
			case errors.Is(err, usecase.ErrCreateUser):
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}
		w.WriteHeader(http.StatusCreated)
	}
}

func GetUserByLogin(tu *usecase.TaskUsecase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var user struct {
			Login string `json:"login"`
		}
		if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
			http.Error(w, "неверный JSON", http.StatusBadRequest)
			return
		}
		newUser, err := tu.GetUserByLogin(r.Context(), user.Login)
		if err != nil {
			switch {
			case errors.Is(err, usecase.ErrEmptyCredentials):
				http.Error(w, err.Error(), http.StatusBadRequest)
			case errors.Is(err, usecase.ErrServer):
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(newUser)
	}
}
