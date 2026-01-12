package usecase

import (
	"context"
	"db-service/model"
	"db-service/storage"
	"errors"
	"strconv"
)

type TaskUsecase struct {
	repo *storage.Storage
}

func NewTaskUsecase(repo *storage.Storage) *TaskUsecase {
	return &TaskUsecase{repo: repo}
}

var (
	ErrEmptyTaskName    = errors.New("имя задачи не может быть пустым")
	ErrTaskNameTooLong  = errors.New("имя задачи слишком длинное (макс. 100 символов)")
	ErrTaskLimit        = errors.New("превышен лимит задач для пользователя")
	ErrEmptyId          = errors.New("ID не может быть пустым")
	ErrWrongId          = errors.New("неправильный формат ID")
	ErrNotFoundTask     = errors.New("не удалось найти задачу по ID")
	ErrServer           = errors.New("не удалось получить данные из БД")
	ErrEmptyCredentials = errors.New("пароль или логин не могут быть пустыми")
	ErrCreateUser       = errors.New("не удалось создать пользователя")
)

func (u *TaskUsecase) CreateTask(ctx context.Context, name string, userId int) (int, error) {
	if name == "" {
		return 0, ErrEmptyTaskName
	}
	if len(name) > 100 {
		return 0, ErrTaskNameTooLong
	}
	taskID, err := u.repo.CreateTask(ctx, name, userId)
	if err != nil {
		return 0, err
	}
	return taskID, nil
}

func (u *TaskUsecase) GetTaskById(ctx context.Context, idStr string, userID int) (*model.Task, error) {
	if idStr == "" {
		return nil, ErrEmptyId
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		return nil, ErrWrongId
	}

	task, err := u.repo.GetTask(ctx, id, userID)
	if err != nil {
		return nil, ErrNotFoundTask
	}

	return task, nil
}

func (u *TaskUsecase) DeleteById(ctx context.Context, idStr string, userID int) (int, error) {
	if idStr == "" {
		return 0, ErrEmptyId
	}

	id, err := strconv.Atoi(idStr)
	if err != nil {
		return 0, ErrWrongId
	}
	idDel, err := u.repo.DeleteTask(ctx, id, userID)
	if err != nil {
		return 0, ErrNotFoundTask
	}
	return idDel, nil
}

func (u *TaskUsecase) GetTaskList(ctx context.Context, userID int) ([]model.Task, error) {
	taskList, err := u.repo.ListTask(ctx, userID)
	if err != nil {
		return nil, ErrServer
	}
	return taskList, nil
}

func (u *TaskUsecase) GetUserList(ctx context.Context) ([]model.User, error) {
	userList, err := u.repo.UserList(ctx)
	if err != nil {
		return nil, ErrServer
	}
	return userList, nil
}

/* func (u *TaskUsecase) GetTaskByUser(ctx context.Context, userIDStr string) ([]model.Task, error) {
	var tasks []model.Task
	if userIDStr == "" {
		return nil, ErrEmptyId
	}
	userID, err := strconv.Atoi(userIDStr)
	if err != nil {
		return nil, ErrEmptyId
	}
	if tasks, err = u.repo.GetTaskByUser(ctx, userID); err != nil {
		return nil, ErrServer
	}
	return tasks, nil
} */

func (u *TaskUsecase) CreateUser(ctx context.Context, login, password string) error {
	if login == "" || password == "" {
		return ErrEmptyCredentials
	}
	if err := u.repo.CreateUser(ctx, login, password); err != nil {
		return ErrCreateUser
	}
	return nil
}

func (u *TaskUsecase) GetUserByLogin(ctx context.Context, login string) (*model.User, error) {
	if login == "" {
		return nil, ErrEmptyCredentials
	}
	newUser, err := u.repo.GetUserByLogin(ctx, login)
	if err != nil {
		return nil, ErrServer
	}
	return newUser, nil
}
