package repository

import (
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

// Repository holds all repository dependencies
type Repository struct {
	DB                  *gorm.DB
	RedisClient         *redis.Client
	SessionDB           *redis.Client
	StaffManagementRepo StaffManagementRepoInterface
	CategoryRepo        CategoryRepoInterface
	ProductRepo         ProductRepoInterface
	ProductVariantRepo  ProductVariantRepoInterface
	ProductImageRepo    ProductImageRepoInterface
	CartRepo            CartRepoInterface
	DashboardAdminRepo  DashboardAdminRepoInterface
	OrderRepo           OrderRepoInterface
	CustomerRepo        CustomerRepoInterface
}

// NewRepository creates a new repository instance
func NewRepository(db *gorm.DB, redisClient *redis.Client, sessionDB *redis.Client) Repository {
	return Repository{
		DB:                  db,
		RedisClient:         redisClient,
		SessionDB:           sessionDB,
		StaffManagementRepo: NewStaffManagementRepo(db),
		CategoryRepo:        NewCategoryRepo(db),
		ProductRepo:         NewProductRepo(db),
		ProductVariantRepo:  NewProductVariantRepo(db),
		ProductImageRepo:    NewProductImageRepo(db),
		CartRepo:            NewCartRepo(db),
		DashboardAdminRepo:  NewDashboardAdminRepo(db),
		OrderRepo:           NewOrderRepo(db),
		CustomerRepo:        NewCustomerRepo(db),
	}
}
