package data

import (
	"fmt"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"
)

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

	if err := SeedPromotions(db); err != nil {
		return err
	}

	if err := SeedProducts(db); err != nil {
		return err
	}

	if err := SeedProductVariants(db); err != nil {
		return err
	}

	if err := SeedProductReviews(db); err != nil {
		return err
	}

	utils.Info("Database seeding completed successfully")
	return nil
}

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

func SeedUsers(db *gorm.DB) error {
	hashedPassword, err := utils.HashPassword("password123")
	if err != nil {
		utils.Error("Failed to hash password for seeding", zap.Error(err))
		return err
	}

	var adminRole, staffRole, customerRole entity.Role
	if err := db.Where("code = ?", "ADM").First(&adminRole).Error; err != nil {
		return err
	}
	if err := db.Where("code = ?", "STF").First(&staffRole).Error; err != nil {
		return err
	}
	if err := db.Where("code = ?", "CUST").First(&customerRole).Error; err != nil {
		return err
	}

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
			PasswordHash: hashedPassword,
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
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Budi Santoso",
			Email:        "budi.santoso@gmail.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Siti Nurhaliza",
			Email:        "siti.nurhaliza@gmail.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Ahmad Rizki",
			Email:        "ahmad.rizki@yahoo.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Dewi Lestari",
			Email:        "dewi.lestari@gmail.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Andi Wijaya",
			Email:        "andi.wijaya@outlook.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Rini Kusuma",
			Email:        "rini.kusuma@gmail.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Bambang Suprianto",
			Email:        "bambang.suprianto@yahoo.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Lina Hartono",
			Email:        "lina.hartono@gmail.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Eko Prasetyo",
			Email:        "eko.prasetyo@outlook.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Maya Sari",
			Email:        "maya.sari@gmail.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Rudi Hartono",
			Email:        "rudi.hartono@yahoo.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Putri Wulandari",
			Email:        "putri.wulandari@gmail.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Hendra Gunawan",
			Email:        "hendra.gunawan@gmail.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Ratna Sari",
			Email:        "ratna.sari@outlook.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Agus Setiawan",
			Email:        "agus.setiawan@gmail.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Indah Permata",
			Email:        "indah.permata@yahoo.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Fajar Nugroho",
			Email:        "fajar.nugroho@gmail.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Wulan Dari",
			Email:        "wulan.dari@gmail.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Dani Firmansyah",
			Email:        "dani.firmansyah@outlook.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Nina Rahayu",
			Email:        "nina.rahayu@gmail.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Irfan Hakim",
			Email:        "irfan.hakim@yahoo.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Lia Amelia",
			Email:        "lia.amelia@gmail.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Tono Sukirman",
			Email:        "tono.sukirman@gmail.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Yuni Astuti",
			Email:        "yuni.astuti@outlook.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Bayu Kurniawan",
			Email:        "bayu.kurniawan@gmail.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Fitri Handayani",
			Email:        "fitri.handayani@yahoo.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Joko Widodo",
			Email:        "joko.widodo@gmail.com",
			PasswordHash: hashedPassword,
			IsActive:     true,
			IsVerified:   true,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        uuid.New().String(),
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			RoleID:       customerRole.ID,
			Name:         "Sari Dewi",
			Email:        "sari.dewi@gmail.com",
			PasswordHash: hashedPassword,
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

func SeedCategories(db *gorm.DB) error {
	categories := []entity.Category{
		{
			ID:          "750e8400-e29b-41d4-a716-446655440001",
			Name:        "Electronics",
			Slug:        "electronics",
			Description: "Electronic devices and gadgets",
			// Sequence:    1,
			IsActive:  true,
			CreatedAt: time.Now(),
		},
		{
			ID:          "750e8400-e29b-41d4-a716-446655440002",
			Name:        "Fashion",
			Slug:        "fashion",
			Description: "Clothing and fashion items",
			// Sequence:    2,
			IsActive:  true,
			CreatedAt: time.Now(),
		},
		{
			ID:          "750e8400-e29b-41d4-a716-446655440003",
			Name:        "Home & Living",
			Slug:        "home-living",
			Description: "Home decor and furniture",
			// Sequence:    3,
			IsActive:  true,
			CreatedAt: time.Now(),
		},
		{
			ID:          "750e8400-e29b-41d4-a716-446655440004",
			Name:        "Sports",
			Slug:        "sports",
			Description: "Sports equipment and apparel",
			// Sequence:    4,
			IsActive:  true,
			CreatedAt: time.Now(),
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

func SeedBanners(db *gorm.DB) error {
	now := time.Now()
	endDate := now.AddDate(0, 1, 0)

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

func SeedPromotions(db *gorm.DB) error {
	now := time.Now()
	startDate := now.AddDate(0, 0, -7)
	endDate := now.AddDate(0, 1, 0)

	promotions := []entity.Promotion{
		{
			BaseModel: entity.BaseModel{
				ID:        "950e8400-e29b-41d4-a716-446655440001",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			Name:          "Flash Sale Electronics",
			Code:          "FLASH20",
			Type:          "percentage",
			Scope:         "product",
			DiscountValue: 20.0,
			MinPurchase:   100000,
			MaxDiscount:   50000,
			UsageLimit:    100,
			UsagePerUser:  1,
			UsageCount:    0,
			IsActive:      true,
			StartDate:     startDate,
			EndDate:       endDate,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        "950e8400-e29b-41d4-a716-446655440002",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			Name:          "New Year Sale",
			Code:          "NEWYEAR50",
			Type:          "fixed",
			Scope:         "global",
			DiscountValue: 50000,
			MinPurchase:   250000,
			MaxDiscount:   0,
			UsageLimit:    0,
			UsagePerUser:  1,
			UsageCount:    0,
			IsActive:      true,
			StartDate:     startDate,
			EndDate:       endDate,
		},
		{
			BaseModel: entity.BaseModel{
				ID:        "950e8400-e29b-41d4-a716-446655440003",
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			Name:          "Fashion Week Special",
			Code:          "FASHION30",
			Type:          "percentage",
			Scope:         "category",
			DiscountValue: 30.0,
			MinPurchase:   0,
			MaxDiscount:   100000,
			UsageLimit:    200,
			UsagePerUser:  2,
			UsageCount:    0,
			IsActive:      true,
			StartDate:     startDate,
			EndDate:       endDate,
		},
	}

	for _, promotion := range promotions {
		var existingPromotion entity.Promotion
		if err := db.Where("id = ?", promotion.ID).First(&existingPromotion).Error; err == gorm.ErrRecordNotFound {
			if err := db.Create(&promotion).Error; err != nil {
				utils.Error("Failed to seed promotion", zap.String("name", promotion.Name), zap.Error(err))
				return err
			}
			utils.Info("Promotion seeded", zap.String("name", promotion.Name))
		} else {
			utils.Debug("Promotion already exists", zap.String("name", promotion.Name))
		}
	}

	return nil
}

func SeedProducts(db *gorm.DB) error {
	var existingCount int64
	db.Model(&entity.Product{}).Count(&existingCount)
	if existingCount > 0 {
		utils.Debug("Products already seeded, skipping")
		return nil
	}

	rand.New(rand.NewSource(time.Now().UnixNano()))

	var categories []entity.Category
	if err := db.Find(&categories).Error; err != nil {
		utils.Error("Failed to fetch categories for seeding products", zap.Error(err))
		return err
	}

	if len(categories) == 0 {
		utils.Warn("No categories found, skipping product seeding")
		return nil
	}

	productTemplates := map[string][]struct {
		Name        string
		Description string
		PriceRange  [2]float64
	}{
		"Electronics": {
			{"Wireless Bluetooth Headphones", "Premium noise-cancelling wireless headphones with superior sound quality", [2]float64{500000, 2000000}},
			{"Smart LED TV 4K Ultra HD", "Crystal clear 4K display with smart features and streaming capabilities", [2]float64{3000000, 8000000}},
			{"Gaming Laptop High Performance", "Powerful gaming laptop with latest graphics card and high refresh rate display", [2]float64{10000000, 25000000}},
			{"Wireless Gaming Mouse", "Ergonomic wireless mouse with customizable RGB lighting", [2]float64{200000, 800000}},
			{"Mechanical Keyboard RGB", "Premium mechanical keyboard with customizable RGB backlight", [2]float64{500000, 1500000}},
			{"Portable Power Bank 20000mAh", "High-capacity power bank with fast charging support", [2]float64{150000, 500000}},
			{"Smartphone Latest Generation", "Latest flagship smartphone with advanced camera system", [2]float64{5000000, 15000000}},
			{"Smartwatch Fitness Tracker", "Advanced fitness tracking with heart rate monitor and GPS", [2]float64{1000000, 4000000}},
			{"Wireless Earbuds TWS", "True wireless earbuds with active noise cancellation", [2]float64{300000, 2000000}},
			{"USB-C Fast Charging Cable", "Durable braided cable with fast charging support", [2]float64{50000, 200000}},
		},
		"Fashion": {
			{"Premium Cotton T-Shirt", "Comfortable 100% cotton t-shirt with modern fit", [2]float64{100000, 300000}},
			{"Denim Jeans Slim Fit", "Classic denim jeans with comfortable stretch fabric", [2]float64{300000, 800000}},
			{"Leather Jacket Genuine", "Premium genuine leather jacket with modern design", [2]float64{1500000, 5000000}},
			{"Running Shoes Athletic", "Lightweight running shoes with cushioned sole", [2]float64{500000, 1500000}},
			{"Casual Sneakers Canvas", "Comfortable canvas sneakers for everyday wear", [2]float64{200000, 600000}},
			{"Formal Dress Shirt", "Professional dress shirt with wrinkle-free fabric", [2]float64{250000, 700000}},
			{"Women Handbag Designer", "Elegant designer handbag with premium materials", [2]float64{800000, 3000000}},
			{"Men Wallet Leather", "Genuine leather wallet with multiple card slots", [2]float64{150000, 500000}},
			{"Sunglasses Polarized", "UV protection polarized sunglasses with style", [2]float64{200000, 1000000}},
			{"Watch Analog Classic", "Classic analog watch with stainless steel band", [2]float64{500000, 2000000}},
		},
		"Home & Living": {
			{"Queen Size Bed Frame", "Sturdy wooden bed frame with modern design", [2]float64{2000000, 6000000}},
			{"Memory Foam Mattress", "Premium memory foam mattress for better sleep", [2]float64{3000000, 8000000}},
			{"Dining Table Set 6 Seater", "Elegant dining table with 6 comfortable chairs", [2]float64{3500000, 10000000}},
			{"Sofa 3 Seater Modern", "Comfortable modern sofa with premium fabric", [2]float64{4000000, 12000000}},
			{"Coffee Table Minimalist", "Minimalist coffee table with storage space", [2]float64{500000, 2000000}},
			{"Bookshelf Wall Mounted", "Space-saving wall mounted bookshelf", [2]float64{400000, 1200000}},
			{"LED Desk Lamp Adjustable", "Adjustable desk lamp with eye-care LED light", [2]float64{150000, 500000}},
			{"Area Rug Contemporary", "Soft contemporary area rug for living room", [2]float64{300000, 1500000}},
			{"Wall Art Canvas Print", "Beautiful canvas print for wall decoration", [2]float64{200000, 800000}},
			{"Indoor Plant Pot Set", "Decorative ceramic pot set for indoor plants", [2]float64{100000, 400000}},
		},
		"Sports": {
			{"Yoga Mat Premium", "Non-slip premium yoga mat with carrying strap", [2]float64{150000, 500000}},
			{"Dumbbell Set Adjustable", "Adjustable dumbbell set for home workout", [2]float64{500000, 2000000}},
			{"Basketball Official Size", "Official size basketball with superior grip", [2]float64{200000, 600000}},
			{"Soccer Ball Professional", "Professional grade soccer ball", [2]float64{250000, 700000}},
			{"Tennis Racket Carbon", "Lightweight carbon fiber tennis racket", [2]float64{800000, 3000000}},
			{"Resistance Bands Set", "Set of resistance bands for strength training", [2]float64{100000, 400000}},
			{"Jump Rope Speed", "High-speed jump rope for cardio workout", [2]float64{50000, 200000}},
			{"Swimming Goggles Anti-Fog", "Anti-fog swimming goggles with UV protection", [2]float64{100000, 400000}},
			{"Cycling Helmet Adjustable", "Safety certified adjustable cycling helmet", [2]float64{300000, 1000000}},
			{"Sports Water Bottle Insulated", "Insulated water bottle keeps drinks cold for 24 hours", [2]float64{150000, 500000}},
		},
	}

	productCount := 0

	for _, category := range categories {
		templates, exists := productTemplates[category.Name]
		if !exists {
			continue
		}

		for idx, template := range templates {
			now := time.Now()
			productID := uuid.New().String()

			priceMin := template.PriceRange[0]
			priceMax := template.PriceRange[1]
			basePrice := priceMin + rand.Float64()*(priceMax-priceMin)

			product := entity.Product{
				BaseModel: entity.BaseModel{
					ID:        productID,
					CreatedAt: now.AddDate(0, 0, -rand.Intn(90)),
					UpdatedAt: now,
				},
				CategoryID:   category.ID,
				Name:         template.Name,
				SKU:          fmt.Sprintf("SKU-%s-%03d", category.Slug, idx+1),
				Description:  template.Description,
				BasePrice:    basePrice,
				InitialStock: rand.Intn(500) + 50,
				IsPublished:  rand.Float32() > 0.1,
				IsFeatured:   rand.Float32() > 0.7,
				TotalSold:    rand.Intn(1000),
				AvgRating:    3.0 + rand.Float64()*2.0,
				ReviewCount:  rand.Intn(500),
			}

			if err := db.Create(&product).Error; err != nil {
				utils.Error("Failed to seed product", zap.String("name", product.Name), zap.Error(err))
				return err
			}

			imageCount := rand.Intn(3) + 2
			for i := range imageCount {
				imageID := uuid.New().String()

				productImage := entity.ProductImage{
					ID:        imageID,
					ProductID: productID,
					ImageURL:  "https://placehold.co/360x360",
					AltText:   fmt.Sprintf("%s - Image %d", product.Name, i+1),
					IsPrimary: i == 0,
					CreatedAt: now,
				}

				if err := db.Create(&productImage).Error; err != nil {
					utils.Error("Failed to seed product image", zap.String("product", product.Name), zap.Error(err))
				}
			}

			productCount++
			utils.Debug("Product seeded", zap.String("name", product.Name), zap.String("category", category.Name))
		}
	}

	utils.Info("Products seeded successfully", zap.Int("count", productCount))

	var promotionIDs []string
	db.Model(&entity.Promotion{}).Where("scope = ?", "product").Pluck("id", &promotionIDs)

	if len(promotionIDs) > 0 {
		var productIDs []string
		db.Model(&entity.Product{}).Where("is_published = ?", true).Limit(15).Pluck("id", &productIDs)

		if len(productIDs) > 0 {
			for _, promotionID := range promotionIDs {
				productsToAssign := min(rand.Intn(5)+3, len(productIDs))

				shuffled := make([]string, len(productIDs))
				copy(shuffled, productIDs)
				rand.Shuffle(len(shuffled), func(i, j int) {
					shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
				})

				for i := range productsToAssign {
					promotionProduct := entity.PromotionProduct{
						ID:          uuid.New().String(),
						PromotionID: promotionID,
						ProductID:   shuffled[i],
						CreatedAt:   time.Now(),
					}

					db.Create(&promotionProduct)
				}

				utils.Debug("Products assigned to promotion", zap.String("promotion_id", promotionID), zap.Int("count", productsToAssign))
			}
		}
	}

	return nil
}

func SeedProductVariants(db *gorm.DB) error {
	var existingCount int64
	db.Model(&entity.ProductVariant{}).Count(&existingCount)
	if existingCount > 0 {
		utils.Debug("Product variants already seeded, skipping")
		return nil
	}

	rand.New(rand.NewSource(time.Now().UnixNano()))

	var products []entity.Product
	if err := db.Find(&products).Error; err != nil {
		utils.Error("Failed to fetch products for seeding variants", zap.Error(err))
		return err
	}

	if len(products) == 0 {
		utils.Warn("No products found, skipping product variant seeding")
		return nil
	}

	colors := []string{"Black", "White", "Red", "Blue", "Green", "Yellow", "Gray", "Navy", "Brown", "Pink"}
	sizes := []string{"S", "M", "L", "XL", "XXL"}

	variantCount := 0
	now := time.Now()

	for _, product := range products {
		numVariants := rand.Intn(3) + 2

		variantTypes := []string{"color", "size", "color-size"}
		variantType := variantTypes[rand.Intn(len(variantTypes))]

		if variantType == "color" {
			shuffledColors := make([]string, len(colors))
			copy(shuffledColors, colors)
			rand.Shuffle(len(shuffledColors), func(i, j int) {
				shuffledColors[i], shuffledColors[j] = shuffledColors[j], shuffledColors[i]
			})

			for i := 0; i < numVariants && i < len(shuffledColors); i++ {
				color := shuffledColors[i]
				variant := entity.ProductVariant{
					BaseModel: entity.BaseModel{
						ID:        uuid.New().String(),
						CreatedAt: now,
						UpdatedAt: now,
					},
					ProductID:       product.ID,
					Name:            fmt.Sprintf("%s - %s", product.Name, color),
					SKU:             fmt.Sprintf("%s-COLOR-%s-%d", product.SKU, color, i+1),
					Stock:           rand.Intn(100) + 10,
					PriceAdjustment: 0,
					Color:           color,
					Title:           color,
					Type:            "color",
					IsActive:        true,
				}

				if err := db.Create(&variant).Error; err != nil {
					utils.Error("Failed to seed product variant", zap.String("product", product.Name), zap.Error(err))
					continue
				}

				variantCount++
			}
		} else if variantType == "size" {
			for i := 0; i < numVariants && i < len(sizes); i++ {
				size := sizes[i]
				variant := entity.ProductVariant{
					BaseModel: entity.BaseModel{
						ID:        uuid.New().String(),
						CreatedAt: now,
						UpdatedAt: now,
					},
					ProductID:       product.ID,
					Name:            fmt.Sprintf("%s - Size %s", product.Name, size),
					SKU:             fmt.Sprintf("%s-SIZE-%s", product.SKU, size),
					Stock:           rand.Intn(100) + 10,
					PriceAdjustment: 0,
					Size:            size,
					Title:           size,
					Type:            "size",
					IsActive:        true,
				}

				if err := db.Create(&variant).Error; err != nil {
					utils.Error("Failed to seed product variant", zap.String("product", product.Name), zap.Error(err))
					continue
				}

				variantCount++
			}
		} else {
			shuffledColors := make([]string, len(colors))
			copy(shuffledColors, colors)
			rand.Shuffle(len(shuffledColors), func(i, j int) {
				shuffledColors[i], shuffledColors[j] = shuffledColors[j], shuffledColors[i]
			})

			numColors := min(2, len(shuffledColors))
			numSizes := min(3, len(sizes))

			for i := 0; i < numColors; i++ {
				for j := 0; j < numSizes; j++ {
					color := shuffledColors[i]
					size := sizes[j]
					variant := entity.ProductVariant{
						BaseModel: entity.BaseModel{
							ID:        uuid.New().String(),
							CreatedAt: now,
							UpdatedAt: now,
						},
						ProductID:       product.ID,
						Name:            fmt.Sprintf("%s - %s %s", product.Name, color, size),
						SKU:             fmt.Sprintf("%s-%s-%s", product.SKU, color, size),
						Stock:           rand.Intn(100) + 10,
						PriceAdjustment: float64(rand.Intn(50000)),
						Color:           color,
						Size:            size,
						Title:           fmt.Sprintf("%s - %s", color, size),
						Type:            "color-size",
						IsActive:        true,
					}

					if err := db.Create(&variant).Error; err != nil {
						utils.Error("Failed to seed product variant", zap.String("product", product.Name), zap.Error(err))
						continue
					}

					variantCount++
				}
			}
		}

		utils.Debug("Product variants seeded", zap.String("product", product.Name), zap.Int("count", numVariants))
	}

	utils.Info("Product variants seeded successfully", zap.Int("count", variantCount))
	return nil
}

func SeedProductReviews(db *gorm.DB) error {
	var existingCount int64
	db.Model(&entity.ProductReview{}).Count(&existingCount)
	if existingCount > 0 {
		utils.Debug("Product reviews already seeded, skipping")
		return nil
	}

	rand.New(rand.NewSource(time.Now().UnixNano()))

	var users []entity.User
	if err := db.Where("role_id = ?", "550e8400-e29b-41d4-a716-446655440003").Find(&users).Error; err != nil {
		utils.Error("Failed to fetch users for seeding reviews", zap.Error(err))
		return err
	}

	if len(users) == 0 {
		utils.Warn("No users found, skipping product review seeding")
		return nil
	}

	var products []entity.Product
	if err := db.Where("is_published = ?", true).Find(&products).Error; err != nil {
		utils.Error("Failed to fetch products for seeding reviews", zap.Error(err))
		return err
	}

	if len(products) == 0 {
		utils.Warn("No products found, skipping product review seeding")
		return nil
	}

	reviewComments := []string{
		"Produk sangat bagus, sesuai dengan deskripsi. Pengiriman cepat dan packaging rapi.",
		"Kualitas produk mantap, worth it banget untuk harganya. Recommended!",
		"Barang sudah sampai dengan selamat. Kualitas oke, sesuai ekspektasi.",
		"Puas dengan pembelian ini. Produk original dan berkualitas tinggi.",
		"Pengiriman cepat, packaging aman. Produk sesuai gambar dan deskripsi.",
		"Sangat puas dengan produk ini. Kualitas premium dan harga terjangkau.",
		"Barang bagus, seller responsif. Terima kasih, pasti order lagi!",
		"Produk original, kualitas terjamin. Pengalaman berbelanja yang menyenangkan.",
		"Sesuai ekspektasi, bahkan lebih bagus dari foto. Highly recommended!",
		"Kualitas produk excellent. Packaging rapi dan pengiriman tepat waktu.",
		"Barang sesuai deskripsi. Harga worth it untuk kualitas sebagus ini.",
		"Produk berkualitas, pelayanan memuaskan. Will definitely buy again!",
		"Sangat recommended! Produk bagus, harga oke, pengiriman cepat.",
		"Puas banget sama produknya. Kualitas premium dengan harga yang reasonable.",
		"Produk original dan berkualitas. Packaging sangat rapi dan aman.",
		"Bagus sekali! Sesuai dengan ekspektasi, bahkan melebihi.",
		"Kualitas produk mantap jiwa! Pengiriman juga cepat banget.",
		"Produk memuaskan, seller fast response. Terima kasih banyak!",
		"Worth the price! Kualitas bagus dan authentic. Recommended seller.",
		"Barang sampai dengan kondisi sempurna. Produk sesuai deskripsi.",
		"Produknya bagus banget, tidak mengecewakan. Pasti repeat order!",
		"Sangat puas dengan kualitas produk. Pengiriman juga sangat cepat.",
		"Excellent product! Kualitas terbaik untuk harga segini.",
		"Barang original, kualitas oke punya. Packaging juga aman banget.",
		"Produk sesuai harapan. Pelayanan cepat dan memuaskan.",
	}

	reviewCount := 0
	now := time.Now()

	for _, product := range products {
		numReviews := rand.Intn(8) + 2

		if numReviews > len(users) {
			numReviews = len(users)
		}

		shuffledUsers := make([]entity.User, len(users))
		copy(shuffledUsers, users)
		rand.Shuffle(len(shuffledUsers), func(i, j int) {
			shuffledUsers[i], shuffledUsers[j] = shuffledUsers[j], shuffledUsers[i]
		})

		for i := 0; i < numReviews; i++ {
			user := shuffledUsers[i]

			rating := rand.Intn(3) + 3
			if rand.Float32() > 0.8 {
				rating = rand.Intn(5) + 1
			}

			var comment string
			if rand.Float32() > 0.2 {
				comment = reviewComments[rand.Intn(len(reviewComments))]
			}

			review := entity.ProductReview{
				BaseModel: entity.BaseModel{
					ID:        uuid.New().String(),
					CreatedAt: now.AddDate(0, 0, -rand.Intn(60)),
					UpdatedAt: now,
				},
				ProductID:  product.ID,
				UserID:     user.ID,
				Rating:     rating,
				Comment:    comment,
				IsVerified: rand.Float32() > 0.3,
			}

			if err := db.Create(&review).Error; err != nil {
				utils.Error("Failed to seed product review",
					zap.String("product", product.Name),
					zap.String("user", user.Name),
					zap.Error(err))
				continue
			}

			reviewCount++
		}

		totalReviews := int64(numReviews)
		var avgRating float64
		db.Model(&entity.ProductReview{}).
			Where("product_id = ?", product.ID).
			Select("COALESCE(AVG(rating), 0)").
			Scan(&avgRating)

		db.Model(&entity.Product{}).
			Where("id = ?", product.ID).
			Updates(map[string]interface{}{
				"review_count": totalReviews,
				"avg_rating":   avgRating,
			})

		utils.Debug("Product reviews seeded",
			zap.String("product", product.Name),
			zap.Int("count", numReviews),
			zap.Float64("avg_rating", avgRating))
	}

	utils.Info("Product reviews seeded successfully", zap.Int("count", reviewCount))
	return nil
}
