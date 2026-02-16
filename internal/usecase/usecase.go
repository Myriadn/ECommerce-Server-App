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
	ProductUsecase        ProductUsecaseInterface
	ProductVariantUsecase ProductVariantUsecaseInterface
	ProductImageUsecase   ProductImageUsecaseInterface
	CartUsecase           CartUsecaseInterface
	DashboardAdminUseCase DashboardAdminUseCaseInterface
	PromotionUseCase      *PromotionUseCase
	OrderUsecase          OrderUsecaseInterface
	CustomerUsecase CustomerUsecaseInterface
}

// NewUseCase creates a new use case instance with all dependencies
func NewUseCase(repo repository.Repository, cfg *utils.Config, db *gorm.DB) UseCase {
	return UseCase{
		Repo:                  repo,
		Config:                cfg,
		DB:                    db,
		StaffUseCase:          NewStaffUseCase(repo.StaffManagementRepo, cfg, db),
		CategoryUsecase:       NewCategoryUsecase(repo.CategoryRepo, cfg),
		ProductUsecase:        NewProductUsecase(repo.ProductRepo, cfg),
		ProductVariantUsecase: NewProductVariantUsecase(repo.ProductVariantRepo, cfg),
		ProductImageUsecase:   NewProductImageUsecase(repo.ProductImageRepo, cfg),
		CartUsecase:           NewCartUsecase(repo.CartRepo, cfg),
		DashboardAdminUseCase: NewDashboardAdminUseCase(repo.DashboardAdminRepo),
		PromotionUseCase:      NewPromotionUseCase(repo),
		OrderUsecase:          NewOrderUsecase(repo.OrderRepo, cfg),
		CustomerUsecase: NewCustomerUsecase(repo.CustomerRepo),
	}
}
