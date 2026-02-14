package usecase

import (
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/repository"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"gorm.io/gorm"
)

// UseCase holds all use case dependencies
type UseCase struct {
	Repo                  repository.Repository
	Config                *utils.Config
	DB                    *gorm.DB
	StaffUseCase          StaffUseCaseInterface
	CategoryUsecase       CategoryUsecaseInterface
	DashboardAdminUseCase DashboardAdminUseCaseInterface
}

// NewUseCase creates a new use case instance with all dependencies
func NewUseCase(repo repository.Repository, cfg *utils.Config, db *gorm.DB) UseCase {
	return UseCase{
		Repo:                  repo,
		Config:                cfg,
		DB:                    db,
		StaffUseCase:          NewStaffUseCase(repo.StaffManagementRepo, cfg, db),
		CategoryUsecase:       NewCategoryUsecase(repo.CategoryRepo, cfg),
		DashboardAdminUseCase: NewDashboardAdminUseCase(repo.DashboardAdminRepo),
	}
}
