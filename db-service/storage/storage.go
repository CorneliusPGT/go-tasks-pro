package storage

import (
	"context"
	"db-service/model"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Storage struct {
	Pool *pgxpool.Pool
}

func New(ctx context.Context) (*Storage, error) {
	dsn := os.Getenv("DB_DSN")
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return nil, fmt.Errorf("ошибка подключения к БД: %w", err)
	}
	_, err = pool.Exec(ctx, `
	CREATE TABLE IF NOT EXISTS users (
	id SERIAL PRIMARY KEY,
	login TEXT NOT NULL UNIQUE,
	password TEXT NOT NULL
	);
	CREATE TABLE IF NOT EXISTS tasks (
	id SERIAL PRIMARY KEY,
	name VARCHAR(100),
	user_id INT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
	created_at TIMESTAMP NOT NULL DEFAULT NOW(),
	updated_at TIMESTAMP NOT NULL DEFAULT NOW()
	);
	`)
	if err != nil {
		return nil, fmt.Errorf("ошибка создания таблицы к бд: %w", err)
	}
	err = pool.Ping(ctx)
	if err != nil {
		return nil, fmt.Errorf("не удалось пингануть БД: %w", err)
	}
	fmt.Println("Успешное подключение бд с помощью pgx")
	return &Storage{Pool: pool}, nil
}

func (s *Storage) CreateTask(ctx context.Context, name string, userId int) (int, error) {
	var taskID int
	err := s.Pool.QueryRow(ctx, `
	INSERT INTO tasks (name, user_id, created_at, updated_at)
	VALUES ($1, $2, $3, $3)
	RETURNING id
	`, name, userId, time.Now()).Scan(&taskID)
	if err != nil {
		return 0, fmt.Errorf("failed to create task: %w", err)
	}
	return taskID, nil
}

func (s *Storage) GetTask(ctx context.Context, id int, userID int) (*model.Task, error) {
	var t model.Task
	err := s.Pool.QueryRow(ctx, `
	SELECT id, name, created_at, updated_at FROM tasks WHERE id = $1 AND user_id = $2;
	`, id, userID).Scan(&t.ID, &t.Name, &t.CreatedAt, &t.UpdatedAt)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("task with id %d has not found: %w", id, err)
		}
		return nil, fmt.Errorf("failed to get task: %w", err)
	}
	return &t, nil
}

func (s *Storage) DeleteTask(ctx context.Context, id int, userID int) (int, error) {
	var idDel int
	err := s.Pool.QueryRow(ctx, `
	DELETE FROM tasks WHERE id = $1 AND user_id = $2
	RETURNING id;
	`, id, userID).Scan(&idDel)
	if err != nil {
		if err == pgx.ErrNoRows {
			return 0, fmt.Errorf("task with id %d has not found: %w", id, err)
		}
		return 0, fmt.Errorf("failed to delete task: %w", err)
	}
	return idDel, nil
}

func (s *Storage) CreateUser(ctx context.Context, login, password string) error {
	_, err := s.Pool.Exec(ctx, `
	INSERT INTO users (login, password)
	VALUES ($1, $2);
	`, login, password)
	if err != nil {
		return fmt.Errorf("failed to create a user: %w", err)
	}
	return nil
}

func (s *Storage) ListTask(ctx context.Context, userID int) ([]model.Task, error) {
	var tasks []model.Task
	res, err := s.Pool.Query(ctx, `
	SELECT id, name, created_at, updated_at FROM tasks WHERE user_id = $1;
	`, userID)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения из БД: %w", err)
	}
	defer res.Close()
	for res.Next() {
		var t model.Task
		if err := res.Scan(&t.ID, &t.Name, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("ошибка чтения данных: %w", err)
		}
		tasks = append(tasks, t)

	}
	return tasks, nil
}

func (s *Storage) GetTaskByUser(ctx context.Context, userID int) ([]model.Task, error) {
	var tasks []model.Task
	res, err := s.Pool.Query(ctx, `
	SELECT tasks.* FROM tasks JOIN user_tasks ON tasks.id = user_tasls.task_id WHERE user_tasks.user_id = $1
	`, userID)
	if err != nil {
		return nil, err
	}
	defer res.Close()

	for res.Next() {
		var task model.Task
		if err := res.Scan(&task.ID, &task.Name, &task.CreatedAt, &task.UpdatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err := res.Err(); err != nil {
		return nil, err
	}
	return tasks, nil
}

func (s *Storage) UserList(ctx context.Context) ([]model.User, error) {
	var users []model.User
	res, err := s.Pool.Query(ctx, `
	SELECT * FROM users;`)
	if err != nil {
		return nil, fmt.Errorf("ошибка чтения из БД: %w", err)
	}
	for res.Next() {
		var u model.User
		if res.Scan(&u.ID, &u.Login, &u.Password); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (s *Storage) GetUserByLogin(ctx context.Context, login string) (*model.User, error) {
	var newUser model.User
	err := s.Pool.QueryRow(ctx, `
SELECT * FROM users WHERE login = $1;
`, login).Scan(&newUser.ID, &newUser.Login, &newUser.Password)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, fmt.Errorf("не удалось найти пользователя по логину %s", login)
		}
		return nil, fmt.Errorf("ошибка при проверке логина")
	}
	return &newUser, nil

}

func (s *Storage) Close() {
	if s.Pool != nil {
		s.Pool.Close()
	}
}
