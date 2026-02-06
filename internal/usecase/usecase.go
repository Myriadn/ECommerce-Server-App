package usecase

import "project-app-ecommerce-golang-tim-ubuntu/internal/data/repository"

// BaseUseCase holds common dependencies for all use cases
type BaseUseCase struct {
	Repo repository.Repository
}

func NewBaseUseCase(repo repository.Repository) BaseUseCase {
	return BaseUseCase{Repo: repo}
}
