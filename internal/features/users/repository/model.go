package users_repository

import (
	"encoding/json"
	"fmt"

	"github.com/MrLaplace19/ToDoList/internal/core/domain"
)

type UserModel struct {
	ID          int
	Version     int
	FullName    string
	PhoneNumber *string
}

func UserModelFromDomain(userDomain domain.User) UserModel{
	return UserModel{
		ID: userDomain.ID,
		Version: userDomain.Version,
		FullName: userDomain.FullName,
		PhoneNumber: userDomain.PhoneNumber,
	}
}

func UserDomainsFromModel(users []UserModel) []domain.User {
	userDomains := make([]domain.User, len(users))
	for i, v := range users {
		userDomains[i] = UserDomainFromModel(v)
	}
	return userDomains
}

func ModelFromByte(bytes ...byte) (UserModel, error){
	var userModels UserModel
	if err := json.Unmarshal(bytes, &userModels);err!=nil{
		return UserModel{}, fmt.Errorf("unmarshall error: %w", err)
	}
	return userModels, nil
}

func ByteFromModel(userModel UserModel) ([]byte, error){
	userBytes, err := json.Marshal(userModel)
	if err != nil{
		return nil, fmt.Errorf(
			"json marshal failed: %w", 
			err,
		)
	}
	return userBytes, nil
}

func UserDomainFromModel(userModel UserModel) domain.User{
	return domain.User{
		ID: userModel.ID,
		Version: userModel.Version,

		FullName: userModel.FullName,
		PhoneNumber: userModel.PhoneNumber,
	}
}