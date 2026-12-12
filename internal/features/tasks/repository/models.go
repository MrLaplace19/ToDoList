package tasks_repository

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/MrLaplace19/ToDoList/internal/core/domain"
)

type TaskModel struct{
	ID int
	Version int

	Title string
	Description *string
	Completed bool
	CompletedAt *time.Time
	CreatedAt time.Time
	AuthorUserID int
}

func TaskDomainFromModel(model TaskModel) domain.Task{
	return domain.Task{
			ID: model.ID,
			Version: model.Version,
			Title: model.Title,
			Description: model.Description,
			Completed: model.Completed,
			CompletedAt: model.CompletedAt,
			CreatedAt: model.CreatedAt,
			AuthorUserID: model.AuthorUserID,
		}
}

func TasksDomainFromModels(models ...TaskModel) []domain.Task{
	domains := make([]domain.Task, len(models))

	for i,v := range models{
		domains[i] = TaskDomainFromModel(v)
	}

	return domains
}

func ModelFromByte(bytes ...byte) (*TaskModel, error){
	var models TaskModel
	if err := json.Unmarshal(bytes, &models);err!=nil{
		return nil, fmt.Errorf("unmarshall error: %w", err)
	}
	return &models, nil
}

func ByteFromModel(taskModel TaskModel) ([]byte, error){
	taskBytes, err := json.Marshal(taskModel)
	if err != nil{
		return nil, fmt.Errorf(
			"json marshal failed: %w", 
			err,
		)
	}
	return taskBytes, nil
}

func TaskModelFromDomain(taskDomain domain.Task) TaskModel{
	return TaskModel{
		ID: taskDomain.ID,
		Version: taskDomain.Version,
		Title: taskDomain.Title,
		Description: taskDomain.Description,
		Completed: taskDomain.Completed,
		CompletedAt: taskDomain.CompletedAt,
		CreatedAt: taskDomain.CreatedAt,
		AuthorUserID: taskDomain.AuthorUserID,
	}
}