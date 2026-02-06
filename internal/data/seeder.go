package data

import (
	"time"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"

	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"
)

// Seed runs all seeders
func Seed(db *gorm.DB) error {
	utils.Info("Starting database seeding")

	if err := SeedRoles(db); err != nil {
		return err
	}

	if err := SeedUsers(db); err != nil {
		return err
	}

	if err := SeedCategories(db); err != nil {
		return err
	}

	if err := SeedBanners(db); err != nil {
		return err
	}

	utils.Info("Database seeding completed successfully")
	return nil
}

// SeedRoles seeds initial roles
func SeedRoles(db *gorm.DB) error {
	roles := []entity.Role{
		{
			ID:          "550e8400-e29b-41d4-a716-446655440001",
			Code:        "ADM",
			Name:        "Administrator",
			Permissions: `["all"]`,
			CreatedAt:   time.Now(),
		},
		{
			ID:          "550e8400-e29b-41d4-a716-446655440002",
			Code:        "STF",
			Name:        "Staff",
			Permissions: `["products.read","products.write","orders.read","orders.update"]`,
			CreatedAt:   time.Now(),
		},
		{
			ID:          "550e8400-e29b-41d4-a716-446655440003",
			Code:        "CUST",
			Name:        "Customer",
			Permissions: `["orders.read","cart.write","wishlist.write"]`,
			CreatedAt:   time.Now(),
		},
	}

	for _, role := range roles {
		var existingRole entity.Role
		if err := db.Where("code = ?", role.Code).First(&existingRole).Error; err == gorm.ErrRecordNotFound {
			if err := db.Create(&role).Error; err != nil {
				utils.Error("Failed to seed role", zap.String("code", role.Code), zap.Error(err))
				return err
			}
			utils.Info("Role seeded", zap.String("code", role.Code))
		} else {
			utils.Debug("Role already exists", zap.String("code", role.Code))
		}
	}

	return nil
}

// SeedUsers seeds initial admin and staff users
func SeedUsers(db *gorm.DB) error {
	// Hash password: "password123"
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)

	// Get role IDs
	var adminRole, staffRole entity.Role
	db.Where("code = ?", "ADM").First(&adminRole)
	db.Where("code = ?", "STF").First(&staffRole)

	users := []entity.User{
		{
			BaseModel: entity.BaseModel{
				ID:        "650e8400-e29b-41d4-a716-446655440001",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       adminRole.ID,
			Name:         "Admin User",
			Email:        "admin@ecommerce.com",
			PasswordHash: string(hashedPassword),
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        "650e8400-e29b-41d4-a716-446655440002",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       staffRole.ID,
			Name:         "Staff User",
			Email:        "staff@ecommerce.com",
			PasswordHash: string(hashedPassword),
			IsActive:     true,
			IsVerified:   true,
		},
	}

	for _, user := range users {
		var existingUser entity.User
		if err := db.Where("email = ?", user.Email).First(&existingUser).Error; err == gorm.ErrRecordNotFound {
			if err := db.Create(&user).Error; err != nil {
				utils.Error("Failed to seed user", zap.String("email", user.Email), zap.Error(err))
				return err
			}
			utils.Info("User seeded", zap.String("email", user.Email))
		} else {
			utils.Debug("User already exists", zap.String("email", user.Email))
		}
	}

	return nil
}

// SeedCategories seeds initial product categories
func SeedCategories(db *gorm.DB) error {
	categories := []entity.Category{
		{
			ID:          "750e8400-e29b-41d4-a716-446655440001",
			Name:        "Electronics",
			Slug:        "electronics",
			Description: "Electronic devices and gadgets",
			Sequence:    1,
			IsActive:    true,
			CreatedAt:   time.Now(),
		},
		{
			ID:          "750e8400-e29b-41d4-a716-446655440002",
			Name:        "Fashion",
			Slug:        "fashion",
			Description: "Clothing and fashion items",
			Sequence:    2,
			IsActive:    true,
			CreatedAt:   time.Now(),
		},
		{
			ID:          "750e8400-e29b-41d4-a716-446655440003",
			Name:        "Home & Living",
			Slug:        "home-living",
			Description: "Home decor and furniture",
			Sequence:    3,
			IsActive:    true,
			CreatedAt:   time.Now(),
		},
		{
			ID:          "750e8400-e29b-41d4-a716-446655440004",
			Name:        "Sports",
			Slug:        "sports",
			Description: "Sports equipment and apparel",
			Sequence:    4,
			IsActive:    true,
			CreatedAt:   time.Now(),
		},
	}

	for _, category := range categories {
		var existingCategory entity.Category
		if err := db.Where("slug = ?", category.Slug).First(&existingCategory).Error; err == gorm.ErrRecordNotFound {
			if err := db.Create(&category).Error; err != nil {
				utils.Error("Failed to seed category", zap.String("slug", category.Slug), zap.Error(err))
				return err
			}
			utils.Info("Category seeded", zap.String("slug", category.Slug))
		} else {
			utils.Debug("Category already exists", zap.String("slug", category.Slug))
		}
	}

	return nil
}

// SeedBanners seeds initial banners
func SeedBanners(db *gorm.DB) error {
	now := time.Now()
	endDate := now.AddDate(0, 1, 0) // 1 month from now

	banners := []entity.Banner{
		{
			BaseModel: entity.BaseModel{
				ID:        "850e8400-e29b-41d4-a716-446655440001",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			Title:     "Welcome to Our Store",
			Subtitle:  "Get the best deals on electronics",
			ImageURL:  "https://via.placeholder.com/1200x400/FF6B6B/FFFFFF?text=Banner+1",
			Path:      "/products/electronics",
			Sequence:  1,
			IsActive:  true,
			StartDate: &now,
			EndDate:   &endDate,
		},
	}

	for _, banner := range banners {
		var existingBanner entity.Banner
		if err := db.Where("id = ?", banner.ID).First(&existingBanner).Error; err == gorm.ErrRecordNotFound {
			if err := db.Create(&banner).Error; err != nil {
				utils.Error("Failed to seed banner", zap.String("title", banner.Title), zap.Error(err))
				return err
			}
			utils.Info("Banner seeded", zap.String("title", banner.Title))
		} else {
			utils.Debug("Banner already exists", zap.String("title", banner.Title))
		}
	}

	return nil
}
