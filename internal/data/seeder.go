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

	if err := SeedPaymentMethods(db); err != nil {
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

	if err := SeedAddresses(db); err != nil {
		return err
	}

	if err := SeedOrders(db); err != nil {
		return err
	}

	if err := SeedCarts(db); err != nil {
		return err
	}

	if err := SeedWishlists(db); err != nil {
		return err
	}

	if err := SeedInventoryLogs(db); err != nil {
		return err
	}

	if err := SeedActivityLogs(db); err != nil {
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

func SeedPaymentMethods(db *gorm.DB) error {
	paymentMethods := []entity.PaymentMethod{
		{
			ID:          "650e8400-e29b-41d4-a716-446655440001",
			Code:        "BCA_VA",
			Name:        "BCA Virtual Account",
			Description: "Transfer melalui Virtual Account BCA",
			IconURL:     "/assets/payment-methods/bca.png",
			IsActive:    true,
			Sequence:    1,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "650e8400-e29b-41d4-a716-446655440002",
			Code:        "MANDIRI_VA",
			Name:        "Mandiri Virtual Account",
			Description: "Transfer melalui Virtual Account Mandiri",
			IconURL:     "/assets/payment-methods/mandiri.png",
			IsActive:    true,
			Sequence:    2,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "650e8400-e29b-41d4-a716-446655440003",
			Code:        "BNI_VA",
			Name:        "BNI Virtual Account",
			Description: "Transfer melalui Virtual Account BNI",
			IconURL:     "/assets/payment-methods/bni.png",
			IsActive:    true,
			Sequence:    3,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "650e8400-e29b-41d4-a716-446655440004",
			Code:        "BRI_VA",
			Name:        "BRI Virtual Account",
			Description: "Transfer melalui Virtual Account BRI",
			IconURL:     "/assets/payment-methods/bri.png",
			IsActive:    true,
			Sequence:    4,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "650e8400-e29b-41d4-a716-446655440005",
			Code:        "PERMATA_VA",
			Name:        "Permata Virtual Account",
			Description: "Transfer melalui Virtual Account Permata Bank",
			IconURL:     "/assets/payment-methods/permata.png",
			IsActive:    true,
			Sequence:    5,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "650e8400-e29b-41d4-a716-446655440006",
			Code:        "GOPAY",
			Name:        "GoPay",
			Description: "Pembayaran melalui GoPay E-Wallet",
			IconURL:     "/assets/payment-methods/gopay.png",
			IsActive:    true,
			Sequence:    6,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "650e8400-e29b-41d4-a716-446655440007",
			Code:        "OVO",
			Name:        "OVO",
			Description: "Pembayaran melalui OVO E-Wallet",
			IconURL:     "/assets/payment-methods/ovo.png",
			IsActive:    true,
			Sequence:    7,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "650e8400-e29b-41d4-a716-446655440008",
			Code:        "DANA",
			Name:        "DANA",
			Description: "Pembayaran melalui DANA E-Wallet",
			IconURL:     "/assets/payment-methods/dana.png",
			IsActive:    true,
			Sequence:    8,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "650e8400-e29b-41d4-a716-446655440009",
			Code:        "SHOPEEPAY",
			Name:        "ShopeePay",
			Description: "Pembayaran melalui ShopeePay E-Wallet",
			IconURL:     "/assets/payment-methods/shopeepay.png",
			IsActive:    true,
			Sequence:    9,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "650e8400-e29b-41d4-a716-446655440010",
			Code:        "LINKAJA",
			Name:        "LinkAja",
			Description: "Pembayaran melalui LinkAja E-Wallet",
			IconURL:     "/assets/payment-methods/linkaja.png",
			IsActive:    true,
			Sequence:    10,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "650e8400-e29b-41d4-a716-446655440011",
			Code:        "QRIS",
			Name:        "QRIS",
			Description: "Pembayaran menggunakan QRIS (Quick Response Code Indonesian Standard)",
			IconURL:     "/assets/payment-methods/qris.png",
			IsActive:    true,
			Sequence:    11,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "650e8400-e29b-41d4-a716-446655440012",
			Code:        "CREDIT_CARD",
			Name:        "Credit Card",
			Description: "Pembayaran menggunakan Kartu Kredit (Visa, Mastercard, JCB)",
			IconURL:     "/assets/payment-methods/credit-card.png",
			IsActive:    true,
			Sequence:    12,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "650e8400-e29b-41d4-a716-446655440013",
			Code:        "DEBIT_CARD",
			Name:        "Debit Card",
			Description: "Pembayaran menggunakan Kartu Debit",
			IconURL:     "/assets/payment-methods/debit-card.png",
			IsActive:    true,
			Sequence:    13,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "650e8400-e29b-41d4-a716-446655440014",
			Code:        "COD",
			Name:        "Cash on Delivery",
			Description: "Bayar di tempat saat barang diterima",
			IconURL:     "/assets/payment-methods/cod.png",
			IsActive:    true,
			Sequence:    14,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "650e8400-e29b-41d4-a716-446655440015",
			Code:        "INDOMARET",
			Name:        "Indomaret",
			Description: "Pembayaran di Indomaret terdekat",
			IconURL:     "/assets/payment-methods/indomaret.png",
			IsActive:    true,
			Sequence:    15,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
		{
			ID:          "650e8400-e29b-41d4-a716-446655440016",
			Code:        "ALFAMART",
			Name:        "Alfamart",
			Description: "Pembayaran di Alfamart terdekat",
			IconURL:     "/assets/payment-methods/alfamart.png",
			IsActive:    true,
			Sequence:    16,
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		},
	}

	for _, pm := range paymentMethods {
		var existingPM entity.PaymentMethod
		if err := db.Where("code = ?", pm.Code).First(&existingPM).Error; err == gorm.ErrRecordNotFound {
			if err := db.Create(&pm).Error; err != nil {
				utils.Error("Failed to seed payment method", zap.String("code", pm.Code), zap.Error(err))
				return err
			}
			utils.Info("Payment method seeded", zap.String("code", pm.Code))
		} else {
			utils.Debug("Payment method already exists", zap.String("code", pm.Code))
		}
	}

	utils.Info("Payment methods seeded successfully")
	return nil
}

func SeedAddresses(db *gorm.DB) error {
	var existingCount int64
	db.Model(&entity.Address{}).Count(&existingCount)
	if existingCount > 0 {
		utils.Debug("Addresses already seeded, skipping")
		return nil
	}

	// Get all customer users
	var customers []entity.User
	if err := db.Where("role_id = ?", "550e8400-e29b-41d4-a716-446655440003").Find(&customers).Error; err != nil {
		utils.Error("Failed to fetch customers for seeding addresses", zap.Error(err))
		return err
	}

	if len(customers) == 0 {
		utils.Warn("No customers found, skipping address seeding")
		return nil
	}

	addressLabels := []string{"Rumah", "Kantor", "Apartemen", "Kost", "Orang Tua"}
	cities := []struct {
		City     string
		Province string
	}{
		{"Jakarta Selatan", "DKI Jakarta"},
		{"Jakarta Barat", "DKI Jakarta"},
		{"Jakarta Timur", "DKI Jakarta"},
		{"Bandung", "Jawa Barat"},
		{"Surabaya", "Jawa Timur"},
		{"Medan", "Sumatera Utara"},
		{"Semarang", "Jawa Tengah"},
		{"Yogyakarta", "DI Yogyakarta"},
		{"Tangerang", "Banten"},
		{"Depok", "Jawa Barat"},
	}

	streetNames := []string{
		"Jl. Merdeka", "Jl. Sudirman", "Jl. Thamrin", "Jl. Gatot Subroto",
		"Jl. Ahmad Yani", "Jl. Diponegoro", "Jl. Veteran", "Jl. Imam Bonjol",
	}

	addressCount := 0
	now := time.Now()

	for _, customer := range customers {
		// Each customer gets 1-3 addresses
		numAddresses := rand.Intn(3) + 1

		for i := 0; i < numAddresses; i++ {
			city := cities[rand.Intn(len(cities))]
			label := addressLabels[rand.Intn(len(addressLabels))]
			street := streetNames[rand.Intn(len(streetNames))]
			houseNumber := rand.Intn(200) + 1

			address := entity.Address{
				BaseModel: entity.BaseModel{
					ID:        uuid.New().String(),
					CreatedAt: now.AddDate(0, 0, -rand.Intn(90)),
					UpdatedAt: now,
				},
				UserID:        customer.ID,
				Label:         label,
				RecipientName: customer.Name,
				PhoneNumber:   fmt.Sprintf("08%d", 1000000000+rand.Intn(900000000)),
				FullAddress:   fmt.Sprintf("%s No. %d, RT %02d/RW %02d", street, houseNumber, rand.Intn(20)+1, rand.Intn(20)+1),
				City:          city.City,
				Province:      city.Province,
				PostalCode:    fmt.Sprintf("%d", 10000+rand.Intn(90000)),
				IsDefault:     i == 0, // First address is default
			}

			if err := db.Create(&address).Error; err != nil {
				utils.Error("Failed to seed address", zap.String("user", customer.Name), zap.Error(err))
				continue
			}

			addressCount++
		}

		utils.Debug("Addresses seeded for customer",
			zap.String("customer", customer.Name),
			zap.Int("count", numAddresses))
	}

	utils.Info("Addresses seeded successfully", zap.Int("count", addressCount))
	return nil
}

func SeedOrders(db *gorm.DB) error {
	var existingCount int64
	db.Model(&entity.Order{}).Count(&existingCount)
	if existingCount > 0 {
		utils.Debug("Orders already seeded, skipping")
		return nil
	}

	// Get all customer users
	var customers []entity.User
	if err := db.Where("role_id = ?", "550e8400-e29b-41d4-a716-446655440003").Find(&customers).Error; err != nil {
		utils.Error("Failed to fetch customers for seeding orders", zap.Error(err))
		return err
	}

	if len(customers) == 0 {
		utils.Warn("No customers found, skipping order seeding")
		return nil
	}

	// Get payment methods
	var paymentMethods []entity.PaymentMethod
	if err := db.Where("is_active = ?", true).Find(&paymentMethods).Error; err != nil {
		utils.Error("Failed to fetch payment methods for seeding orders", zap.Error(err))
		return err
	}

	if len(paymentMethods) == 0 {
		utils.Warn("No payment methods found, skipping order seeding")
		return nil
	}

	// Get products with variants
	var products []entity.Product
	if err := db.Preload("Variants").Preload("Images").Where("is_published = ?", true).Find(&products).Error; err != nil {
		utils.Error("Failed to fetch products for seeding orders", zap.Error(err))
		return err
	}

	if len(products) == 0 {
		utils.Warn("No products found, skipping order seeding")
		return nil
	}

	statuses := []string{"Created", "Paid", "Processing", "Shipped", "Completed", "Canceled"}
	paymentStatuses := []string{"Unpaid", "Paid", "Refunded"}

	orderCount := 0
	itemCount := 0
	now := time.Now()

	for _, customer := range customers {
		// Get customer addresses
		var addresses []entity.Address
		if err := db.Where("user_id = ?", customer.ID).Find(&addresses).Error; err != nil {
			utils.Warn("No addresses found for customer", zap.String("customer", customer.Name))
			continue
		}

		if len(addresses) == 0 {
			continue
		}

		// Each customer gets 1-5 orders
		numOrders := rand.Intn(5) + 1

		for i := 0; i < numOrders; i++ {
			orderID := uuid.New().String()
			orderNumber := fmt.Sprintf("ORD-%s-%d", time.Now().Format("20060102"), 1000+orderCount)
			address := addresses[rand.Intn(len(addresses))]
			paymentMethod := paymentMethods[rand.Intn(len(paymentMethods))]
			status := statuses[rand.Intn(len(statuses))]
			paymentStatus := paymentStatuses[0] // Unpaid

			createdAt := now.AddDate(0, 0, -rand.Intn(90))

			// Determine payment status based on order status
			if status == "Paid" || status == "Processing" || status == "Shipped" || status == "Completed" {
				paymentStatus = "Paid"
			} else if status == "Canceled" {
				if rand.Float32() > 0.5 {
					paymentStatus = "Refunded"
				}
			}

			// Select 1-5 random products for order items
			numItems := rand.Intn(5) + 1
			var orderItems []entity.OrderItem
			subtotal := 0.0

			for j := 0; j < numItems; j++ {
				product := products[rand.Intn(len(products))]
				quantity := rand.Intn(3) + 1
				unitPrice := product.BasePrice
				variantName := ""
				var variantIDPtr *string

				// Use variant price if available
				if len(product.Variants) > 0 {
					variant := product.Variants[rand.Intn(len(product.Variants))]
					unitPrice = product.BasePrice + variant.PriceAdjustment
					variantName = variant.Name
					variantIDPtr = &variant.ID
				}

				itemSubtotal := unitPrice * float64(quantity)
				subtotal += itemSubtotal

				imageURL := ""
				if len(product.Images) > 0 {
					imageURL = product.Images[0].ImageURL
				}

				orderItem := entity.OrderItem{
					ID:                  uuid.New().String(),
					OrderID:             orderID,
					ProductID:           product.ID,
					ProductVariantID:    variantIDPtr,
					ProductNameSnapshot: product.Name,
					VariantNameSnapshot: variantName,
					SKUSnapshot:         product.SKU,
					ImageURLSnapshot:    imageURL,
					Quantity:            quantity,
					UnitPrice:           unitPrice,
					Subtotal:            itemSubtotal,
					DiscountAmount:      0,
					CreatedAt:           createdAt,
				}

				orderItems = append(orderItems, orderItem)
			}

			shippingCost := float64(rand.Intn(5)+1) * 10000 // 10k-50k
			discountAmount := 0.0
			if rand.Float32() > 0.7 {
				discountAmount = subtotal * 0.1 // 10% discount
			}

			finalAmount := subtotal + shippingCost - discountAmount

			var paidAtPtr *time.Time
			var shippedAtPtr *time.Time
			var deliveredAtPtr *time.Time
			trackingNumber := ""

			if paymentStatus == "Paid" {
				paidAt := createdAt.Add(time.Hour * time.Duration(rand.Intn(24)))
				paidAtPtr = &paidAt

				if status == "Shipped" || status == "Completed" {
					shippedAt := paidAt.Add(time.Hour * time.Duration(24+rand.Intn(48)))
					shippedAtPtr = &shippedAt
					trackingNumber = fmt.Sprintf("JNE%d", 1000000000+rand.Intn(900000000))

					if status == "Completed" {
						deliveredAt := shippedAt.Add(time.Hour * time.Duration(48+rand.Intn(72)))
						deliveredAtPtr = &deliveredAt
					}
				}
			}

			var trackingNumberPtr *string
			if trackingNumber != "" {
				trackingNumberPtr = &trackingNumber
			}

			carriers := []string{"JNE", "J&T", "SiCepat", "Ninja Express", "AnterAja"}
			var shippingCarrierPtr *string
			if status == "Shipped" || status == "Completed" {
				carrier := carriers[rand.Intn(len(carriers))]
				shippingCarrierPtr = &carrier
			}

			order := entity.Order{
				BaseModel: entity.BaseModel{
					ID:        orderID,
					CreatedAt: createdAt,
					UpdatedAt: now,
				},
				OrderNumber:     orderNumber,
				UserID:          customer.ID,
				AddressID:       address.ID,
				PaymentMethodID: paymentMethod.ID,
				Subtotal:        subtotal,
				ShippingCost:    shippingCost,
				DiscountAmount:  discountAmount,
				FinalAmount:     finalAmount,
				Status:          status,
				PaymentStatus:   paymentStatus,
				TrackingNumber:  trackingNumberPtr,
				ShippingCarrier: shippingCarrierPtr,
				PaidAt:          paidAtPtr,
				ShippedAt:       shippedAtPtr,
				DeliveredAt:     deliveredAtPtr,
			}

			// Create order
			if err := db.Create(&order).Error; err != nil {
				utils.Error("Failed to seed order",
					zap.String("order_number", orderNumber),
					zap.Error(err))
				continue
			}

			// Create order items
			for _, item := range orderItems {
				if err := db.Create(&item).Error; err != nil {
					utils.Error("Failed to seed order item",
						zap.String("order_number", orderNumber),
						zap.Error(err))
					continue
				}
				itemCount++
			}

			orderCount++
			utils.Debug("Order seeded",
				zap.String("customer", customer.Name),
				zap.String("order_number", orderNumber),
				zap.String("status", status),
				zap.Int("items", len(orderItems)))
		}
	}

	utils.Info("Orders seeded successfully",
		zap.Int("orders", orderCount),
		zap.Int("items", itemCount))
	return nil
}

func SeedCarts(db *gorm.DB) error {
	var existingCount int64
	db.Model(&entity.Cart{}).Count(&existingCount)
	if existingCount > 0 {
		utils.Debug("Carts already seeded, skipping")
		return nil
	}

	// Get all customer users
	var customers []entity.User
	if err := db.Where("role_id = ?", "550e8400-e29b-41d4-a716-446655440003").Find(&customers).Error; err != nil {
		utils.Error("Failed to fetch customers for seeding carts", zap.Error(err))
		return err
	}

	if len(customers) == 0 {
		utils.Warn("No customers found, skipping cart seeding")
		return nil
	}

	// Get active products
	var products []entity.Product
	if err := db.Where("is_published = ?", true).Find(&products).Error; err != nil {
		utils.Error("Failed to fetch products for seeding carts", zap.Error(err))
		return err
	}

	if len(products) == 0 {
		utils.Warn("No products found, skipping cart seeding")
		return nil
	}

	cartCount := 0
	now := time.Now()

	// 50% customers have items in cart
	// Get products with variants
	var productsWithVariants []entity.Product
	if err := db.Preload("Variants").Where("is_published = ?", true).Find(&productsWithVariants).Error; err != nil {
		utils.Error("Failed to fetch products with variants for seeding carts", zap.Error(err))
		return err
	}

	for _, customer := range customers {
		if rand.Float32() > 0.5 {
			continue
		}

		// Each customer gets 1-5 items in cart
		numItems := rand.Intn(5) + 1

		for i := 0; i < numItems; i++ {
			product := productsWithVariants[rand.Intn(len(productsWithVariants))]
			quantity := rand.Intn(3) + 1

			var variantIDPtr *string
			if len(product.Variants) > 0 {
				variant := product.Variants[rand.Intn(len(product.Variants))]
				variantIDPtr = &variant.ID
			}

			cart := entity.Cart{
				BaseModel: entity.BaseModel{
					ID:        uuid.New().String(),
					CreatedAt: now.AddDate(0, 0, -rand.Intn(7)),
					UpdatedAt: now,
				},
				UserID:           customer.ID,
				ProductID:        product.ID,
				ProductVariantID: variantIDPtr,
				Quantity:         quantity,
			}

			if err := db.Create(&cart).Error; err != nil {
				utils.Error("Failed to seed cart", zap.String("user", customer.Name), zap.Error(err))
				continue
			}

			cartCount++
		}

		utils.Debug("Cart items seeded for customer",
			zap.String("customer", customer.Name),
			zap.Int("items", numItems))
	}

	utils.Info("Carts seeded successfully", zap.Int("count", cartCount))
	return nil
}

func SeedWishlists(db *gorm.DB) error {
	var existingCount int64
	db.Model(&entity.Wishlist{}).Count(&existingCount)
	if existingCount > 0 {
		utils.Debug("Wishlists already seeded, skipping")
		return nil
	}

	// Get all customer users
	var customers []entity.User
	if err := db.Where("role_id = ?", "550e8400-e29b-41d4-a716-446655440003").Find(&customers).Error; err != nil {
		utils.Error("Failed to fetch customers for seeding wishlists", zap.Error(err))
		return err
	}

	if len(customers) == 0 {
		utils.Warn("No customers found, skipping wishlist seeding")
		return nil
	}

	// Get active products
	var products []entity.Product
	if err := db.Where("is_published = ?", true).Find(&products).Error; err != nil {
		utils.Error("Failed to fetch products for seeding wishlists", zap.Error(err))
		return err
	}

	if len(products) == 0 {
		utils.Warn("No products found, skipping wishlist seeding")
		return nil
	}

	wishlistCount := 0
	now := time.Now()

	// 70% customers have wishlist items
	for _, customer := range customers {
		if rand.Float32() > 0.7 {
			continue
		}

		// Each customer gets 1-10 items in wishlist
		numItems := rand.Intn(10) + 1

		// Track added products to avoid duplicates
		addedProducts := make(map[string]bool)

		for i := 0; i < numItems; i++ {
			product := products[rand.Intn(len(products))]

			// Skip if already added
			if addedProducts[product.ID] {
				continue
			}

			wishlist := entity.Wishlist{
				ID:        uuid.New().String(),
				UserID:    customer.ID,
				ProductID: product.ID,
				CreatedAt: now.AddDate(0, 0, -rand.Intn(30)),
			}

			if err := db.Create(&wishlist).Error; err != nil {
				utils.Error("Failed to seed wishlist", zap.String("user", customer.Name), zap.Error(err))
				continue
			}

			addedProducts[product.ID] = true
			wishlistCount++
		}

		utils.Debug("Wishlist items seeded for customer",
			zap.String("customer", customer.Name),
			zap.Int("items", len(addedProducts)))
	}

	utils.Info("Wishlists seeded successfully", zap.Int("count", wishlistCount))
	return nil
}

func SeedInventoryLogs(db *gorm.DB) error {
	var existingCount int64
	db.Model(&entity.InventoryLog{}).Count(&existingCount)
	if existingCount > 0 {
		utils.Debug("Inventory logs already seeded, skipping")
		return nil
	}

	// Get all product variants
	var variants []entity.ProductVariant
	if err := db.Find(&variants).Error; err != nil {
		utils.Error("Failed to fetch product variants for seeding inventory logs", zap.Error(err))
		return err
	}

	if len(variants) == 0 {
		utils.Warn("No product variants found, skipping inventory log seeding")
		return nil
	}

	// Get admin/staff users for log entries
	var adminUsers []entity.User
	if err := db.Where("role_id IN ?", []string{
		"550e8400-e29b-41d4-a716-446655440001", // Admin
		"550e8400-e29b-41d4-a716-446655440002", // Staff
	}).Find(&adminUsers).Error; err != nil {
		utils.Error("Failed to fetch admin users for inventory logs", zap.Error(err))
		return err
	}

	if len(adminUsers) == 0 {
		utils.Warn("No admin users found, skipping inventory log seeding")
		return nil
	}

	logTypes := []string{"INITIAL", "ADJUSTMENT", "RESTOCK", "SALE", "RETURN", "DAMAGE"}
	logCount := 0
	now := time.Now()

	for _, variant := range variants {
		// Create initial stock log
		initialLog := entity.InventoryLog{
			ID:               uuid.New().String(),
			ProductVariantID: variant.ID,
			UserID:           adminUsers[0].ID,
			QuantityBefore:   0,
			QuantityAfter:    variant.Stock,
			QuantityChange:   variant.Stock,
			Type:             "INITIAL",
			ReferenceID:      fmt.Sprintf("INIT-%s", variant.ID[:8]),
			Description:      "Initial stock entry",
			CreatedAt:        now.AddDate(0, 0, -rand.Intn(180)),
		}

		if err := db.Create(&initialLog).Error; err != nil {
			utils.Error("Failed to seed inventory log", zap.Error(err))
			continue
		}
		logCount++

		// Add 1-3 additional logs for some variants
		if rand.Float32() > 0.6 {
			numLogs := rand.Intn(3) + 1
			currentStock := variant.Stock

			for i := 0; i < numLogs; i++ {
				logType := logTypes[rand.Intn(len(logTypes))]
				var change int
				var description string

				switch logType {
				case "ADJUSTMENT":
					change = rand.Intn(20) - 10
					description = "Stock adjustment by admin"
				case "RESTOCK":
					change = rand.Intn(50) + 10
					description = fmt.Sprintf("Restock from supplier - PO-%d", rand.Intn(10000))
				case "SALE":
					change = -(rand.Intn(5) + 1)
					description = fmt.Sprintf("Sold via order ORD-%d", rand.Intn(10000))
				case "RETURN":
					change = rand.Intn(3) + 1
					description = "Customer return"
				case "DAMAGE":
					change = -(rand.Intn(5) + 1)
					description = "Damaged goods write-off"
				default:
					change = 0
					description = "Unknown adjustment"
				}

				before := currentStock
				after := currentStock + change
				if after < 0 {
					after = 0
				}

				log := entity.InventoryLog{
					ID:               uuid.New().String(),
					ProductVariantID: variant.ID,
					UserID:           adminUsers[rand.Intn(len(adminUsers))].ID,
					QuantityBefore:   before,
					QuantityAfter:    after,
					QuantityChange:   change,
					Type:             logType,
					ReferenceID:      fmt.Sprintf("%s-%d", logType[:3], rand.Intn(100000)),
					Description:      description,
					CreatedAt:        initialLog.CreatedAt.Add(time.Hour * time.Duration(rand.Intn(24*(i+1)))),
				}

				if err := db.Create(&log).Error; err != nil {
					utils.Error("Failed to seed inventory log", zap.Error(err))
					continue
				}

				currentStock = after
				logCount++
			}
		}
	}

	utils.Info("Inventory logs seeded successfully", zap.Int("count", logCount))
	return nil
}

func SeedActivityLogs(db *gorm.DB) error {
	var existingCount int64
	db.Model(&entity.ActivityLog{}).Count(&existingCount)
	if existingCount > 0 {
		utils.Debug("Activity logs already seeded, skipping")
		return nil
	}

	// Get all users
	var users []entity.User
	if err := db.Find(&users).Error; err != nil {
		utils.Error("Failed to fetch users for seeding activity logs", zap.Error(err))
		return err
	}

	if len(users) == 0 {
		utils.Warn("No users found, skipping activity log seeding")
		return nil
	}

	entityTypes := []string{"order", "product", "user", "cart", "wishlist", "address", "review"}
	actions := []string{"create", "update", "delete", "view", "login", "logout"}
	devices := []string{"Chrome Browser", "Firefox Browser", "Safari Browser", "Mobile App", "Edge Browser"}
	locations := []string{"Jakarta", "Bandung", "Surabaya", "Medan", "Semarang", "Yogyakarta"}

	logCount := 0
	now := time.Now()

	// Create 5-15 logs per user
	for _, user := range users {
		numLogs := rand.Intn(11) + 5

		for i := 0; i < numLogs; i++ {
			entityType := entityTypes[rand.Intn(len(entityTypes))]
			action := actions[rand.Intn(len(actions))]

			// Generate realistic old and new values
			oldValues := "{}"
			newValues := "{}"
			description := ""

			if action == "create" {
				oldValues = "{}"
				newValues = fmt.Sprintf(`{"status":"created","timestamp":"%s"}`, time.Now().Format(time.RFC3339))
				description = fmt.Sprintf("User created new %s", entityType)
			} else if action == "update" {
				oldValues = `{"status":"old_value"}`
				newValues = `{"status":"new_value"}`
				description = fmt.Sprintf("User updated %s", entityType)
			} else if action == "delete" {
				oldValues = `{"status":"active"}`
				newValues = `{"status":"deleted"}`
				description = fmt.Sprintf("User deleted %s", entityType)
			} else if action == "login" {
				description = "User logged in"
				entityType = "session"
			} else if action == "logout" {
				description = "User logged out"
				entityType = "session"
			} else {
				description = fmt.Sprintf("User viewed %s", entityType)
			}

			log := entity.ActivityLog{
				ID:          uuid.New().String(),
				UserID:      user.ID,
				EntityType:  entityType,
				EntityID:    uuid.New().String(),
				Action:      action,
				OldValues:   oldValues,
				NewValues:   newValues,
				IPAddress:   fmt.Sprintf("192.168.%d.%d", rand.Intn(255), rand.Intn(255)),
				UserAgent:   fmt.Sprintf("Mozilla/5.0 (%s)", devices[rand.Intn(len(devices))]),
				DeviceName:  devices[rand.Intn(len(devices))],
				Location:    locations[rand.Intn(len(locations))],
				Description: description,
				CreatedAt:   now.AddDate(0, 0, -rand.Intn(60)).Add(time.Hour * time.Duration(rand.Intn(24))),
			}

			if err := db.Create(&log).Error; err != nil {
				utils.Error("Failed to seed activity log", zap.Error(err))
				continue
			}

			logCount++
		}
	}

	utils.Info("Activity logs seeded successfully", zap.Int("count", logCount))
	return nil
}
