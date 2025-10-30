package services

import (
	"user-service/repositories"
	services "user-service/services/user"
)

type Regsitry struct {
	repository repositories.IRepositoryRegistry
}

type IServiceRegistry interface {
	GetUser() services.IUserSevice
}

func NewServiceRegistry(repository repositories.IRepositoryRegistry) IServiceRegistry {
	return &Regsitry{
		repository: repository,
	}
}

func (r *Regsitry) GetUser() services.IUserSevice {
	return services.NewUserService(r.repository)
}
