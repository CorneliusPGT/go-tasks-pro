package handlers

import (
	"api-service/auth"
	"api-service/client"
	"api-service/model"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func TaskServiceError(w http.ResponseWriter) {
	http.Error(w, "не удалось связаться с сервисом задач", http.StatusBadGateway)
}

func GetUserId(w http.ResponseWriter, rc context.Context) (http.Header, bool) {
	userId := rc.Value(auth.UserIDKey)
	if userId == nil {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return nil, false
	}
	userIdStr := strconv.Itoa(userId.(int))
	headers := http.Header{}
	headers.Set("X-User-ID", userIdStr)
	return headers, true
}

func CreateTask(cl *client.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var task struct {
			Name string `json:"name"`
		}
		userIDVal := r.Context().Value(auth.UserIDKey)
		if userIDVal == nil {
			http.Error(w, "пользователь не авторизован", http.StatusUnauthorized)
			return
		}
		userID, ok := userIDVal.(int)
		if !ok {
			http.Error(w, "ошибка типа userID", http.StatusUnauthorized)
			return
		}
		if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
			http.Error(w, "неверный JSON", http.StatusBadRequest)
			return
		}
		if task.Name == "" {
			http.Error(w, "поле name обязательно", http.StatusBadRequest)
			return
		}
		bodyMap := map[string]any{"name": task.Name, "user_id": userID}
		fmt.Println(userID)
		jsonBody, _ := json.Marshal(bodyMap)
		buffer := bytes.NewBuffer(jsonBody)
		resp, err := cl.Post("/tasks", buffer, nil)
		if err != nil {
			TaskServiceError(w)
			return
		}
		defer resp.Body.Close()

		w.WriteHeader(resp.StatusCode)
		maps.Copy(w.Header(), resp.Header)
		io.Copy(w, resp.Body)
	}
}

func GetTaskList(cl *client.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		headers, ok := GetUserId(w, r.Context())
		if !ok {
			return
		}
		resp, err := cl.Get("/tasks", nil, headers)
		if err != nil {
			TaskServiceError(w)
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			http.Error(w, "ошибка от сервиса задач", resp.StatusCode)
			return
		}
		var tasks []model.Task
		if err := json.NewDecoder(resp.Body).Decode(&tasks); err != nil {
			http.Error(w, "неверный ответ от сервиса", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(tasks)
	}
}

func GetTaskById(cl *client.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		headers, ok := GetUserId(w, r.Context())
		if !ok {
			return
		}
		resp, err := cl.Get("/tasks/"+id, nil, headers)
		if err != nil {
			TaskServiceError(w)
			return
		}
		defer resp.Body.Close()
		w.WriteHeader(resp.StatusCode)
		maps.Copy(w.Header(), resp.Header)
		io.Copy(w, resp.Body)
	}
}

func DeleteTaskById(cl *client.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")
		headers, ok := GetUserId(w, r.Context())
		if !ok {
			return
		}
		resp, err := cl.Delete("/tasks/"+id, nil, headers)
		if err != nil {
			TaskServiceError(w)
			return
		}
		defer resp.Body.Close()
		w.WriteHeader(resp.StatusCode)
		maps.Copy(w.Header(), resp.Header)
		io.Copy(w, resp.Body)
	}
}

func CreateUser(cl *client.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var cred struct {
			Login    string `json:"login"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&cred); err != nil {
			http.Error(w, "неверный JSON", http.StatusBadRequest)
			return
		}
		if cred.Login == "" || cred.Password == "" {
			http.Error(w, "пустые пароль или логин", http.StatusBadRequest)
			return
		}
		hashed, _ := HashPassword(cred.Password)
		credMap := map[string]string{"login": cred.Login, "password": hashed}
		jsonBody, _ := json.Marshal(credMap)
		buffer := bytes.NewBuffer(jsonBody)
		resp, err := cl.Post("/user", buffer, nil)
		if err != nil {
			TaskServiceError(w)
			return
		}
		defer resp.Body.Close()
		w.WriteHeader(resp.StatusCode)
		maps.Copy(w.Header(), resp.Header)
		io.Copy(w, resp.Body)
	}
}

func Login(cl *client.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var cred struct {
			Login    string `json:"login"`
			Password string `json:"password"`
		}
		if err := json.NewDecoder(r.Body).Decode(&cred); err != nil {
			http.Error(w, "неверный JSON", http.StatusBadRequest)
			return
		}
		if cred.Login == "" || cred.Password == "" {
			http.Error(w, "пустые пароль или логин", http.StatusBadRequest)
			return
		}
		credMap := map[string]string{"login": cred.Login}
		jsonBody, _ := json.Marshal(credMap)
		buffer := bytes.NewBuffer(jsonBody)
		resp, err := cl.Post("/checkemail", buffer, nil)
		if err != nil {
			TaskServiceError(w)
			return
		}
		var user model.User
		json.NewDecoder(resp.Body).Decode(&user)
		if !CheckPassword(cred.Password, user.Password) {
			http.Error(w, "неправильный пароль или логин", http.StatusBadRequest)
			return
		}
		defer resp.Body.Close()
		jwt, err := auth.GenerateToken(user.ID)
		if err != nil {
			http.Error(w, "failed to generate token: "+err.Error(), 500)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{
			"token": jwt,
		})
	}
}
