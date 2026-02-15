package usecase

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/repository"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"
)

type PromotionUseCase struct {
	repo        *repository.PromotionRepository
	productRepo *repository.ProductRepository
}

func NewPromotionUseCase(repo repository.Repository) *PromotionUseCase {
	return &PromotionUseCase{
		repo:        repository.NewPromotionRepository(repo),
		productRepo: repository.NewProductRepository(repo),
	}
}

func (uc *PromotionUseCase) Create(ctx context.Context, req *dto.CreatePromotionRequest) (*dto.PromotionResponse, error) {
	startDate, err := time.Parse(time.RFC3339, req.StartDate)
	if err != nil {
		utils.Warn("Invalid start date format", zap.Error(err))
		return nil, errors.New("invalid start date format, use RFC3339")
	}

	endDate, err := time.Parse(time.RFC3339, req.EndDate)
	if err != nil {
		utils.Warn("Invalid end date format", zap.Error(err))
		return nil, errors.New("invalid end date format, use RFC3339")
	}

	if endDate.Before(startDate) {
		return nil, errors.New("end date must be after start date")
	}

	if req.Type == "percentage" && req.DiscountValue > 100 {
		return nil, errors.New("percentage discount cannot exceed 100")
	}

	if req.Code != "" {
		existing, err := uc.repo.FindByCode(ctx, req.Code)
		if err == nil && existing != nil {
			return nil, errors.New("promotion code already exists")
		}
	}

	if req.Scope == "product" && len(req.ProductIDs) == 0 {
		return nil, errors.New("product IDs are required for product scope promotions")
	}

	promotion := &entity.Promotion{
		BaseModel: entity.BaseModel{
			ID:        uuid.New().String(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Name:          req.Name,
		Code:          req.Code,
		Type:          req.Type,
		Scope:         req.Scope,
		DiscountValue: req.DiscountValue,
		MinPurchase:   req.MinPurchase,
		MaxDiscount:   req.MaxDiscount,
		UsageLimit:    req.UsageLimit,
		UsagePerUser:  req.UsagePerUser,
		UsageCount:    0,
		IsActive:      req.IsActive,
		StartDate:     startDate,
		EndDate:       endDate,
	}

	if err := uc.repo.Create(ctx, promotion); err != nil {
		utils.Error("Failed to create promotion", zap.Error(err))
		return nil, errors.New("failed to create promotion")
	}

	if req.Scope == "product" && len(req.ProductIDs) > 0 {
		if err := uc.repo.AddProducts(ctx, promotion.ID, req.ProductIDs); err != nil {
			utils.Error("Failed to add products to promotion", zap.Error(err))
		}
	}

	createdPromotion, err := uc.repo.FindByID(ctx, promotion.ID)
	if err != nil {
		utils.Error("Failed to retrieve created promotion", zap.Error(err))
		return nil, errors.New("failed to retrieve created promotion")
	}

	return mapPromotionToDTO(createdPromotion), nil
}

func (uc *PromotionUseCase) GetByID(ctx context.Context, id string) (*dto.PromotionResponse, error) {
	promotion, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("promotion not found")
		}
		utils.Error("Failed to get promotion", zap.Error(err))
		return nil, errors.New("failed to get promotion")
	}

	return mapPromotionToDTO(promotion), nil
}

func (uc *PromotionUseCase) GetAll(ctx context.Context, page, pageSize int, isActive *bool, scope string) (*dto.PromotionListResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	promotions, total, err := uc.repo.FindAll(ctx, page, pageSize, isActive, scope)
	if err != nil {
		utils.Error("Failed to get promotions", zap.Error(err))
		return nil, errors.New("failed to get promotions")
	}

	promotionResponses := make([]dto.PromotionResponse, len(promotions))
	for i, promotion := range promotions {
		promotionResponses[i] = *mapPromotionToDTO(&promotion)
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))

	return &dto.PromotionListResponse{
		Data: promotionResponses,
		Pagination: dto.PaginationMeta{
			Page:       page,
			PageSize:   pageSize,
			TotalItems: total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *PromotionUseCase) Update(ctx context.Context, id string, req *dto.UpdatePromotionRequest) (*dto.PromotionResponse, error) {
	promotion, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("promotion not found")
		}
		utils.Error("Failed to get promotion", zap.Error(err))
		return nil, errors.New("failed to get promotion")
	}

	if req.Name != "" {
		promotion.Name = req.Name
	}

	if req.Code != "" && req.Code != promotion.Code {
		existing, err := uc.repo.FindByCode(ctx, req.Code)
		if err == nil && existing != nil && existing.ID != promotion.ID {
			return nil, errors.New("promotion code already exists")
		}
		promotion.Code = req.Code
	}

	if req.Type != "" {
		promotion.Type = req.Type
	}

	if req.Scope != "" {
		promotion.Scope = req.Scope
	}

	if req.DiscountValue > 0 {
		if promotion.Type == "percentage" && req.DiscountValue > 100 {
			return nil, errors.New("percentage discount cannot exceed 100")
		}
		promotion.DiscountValue = req.DiscountValue
	}

	if req.MinPurchase != nil {
		promotion.MinPurchase = *req.MinPurchase
	}

	if req.MaxDiscount != nil {
		promotion.MaxDiscount = *req.MaxDiscount
	}

	if req.UsageLimit != nil {
		promotion.UsageLimit = *req.UsageLimit
	}

	if req.UsagePerUser != nil {
		promotion.UsagePerUser = *req.UsagePerUser
	}

	if req.IsActive != nil {
		promotion.IsActive = *req.IsActive
	}

	if req.StartDate != "" {
		startDate, err := time.Parse(time.RFC3339, req.StartDate)
		if err != nil {
			return nil, errors.New("invalid start date format, use RFC3339")
		}
		promotion.StartDate = startDate
	}

	if req.EndDate != "" {
		endDate, err := time.Parse(time.RFC3339, req.EndDate)
		if err != nil {
			return nil, errors.New("invalid end date format, use RFC3339")
		}
		promotion.EndDate = endDate
	}

	if promotion.EndDate.Before(promotion.StartDate) {
		return nil, errors.New("end date must be after start date")
	}

	promotion.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, promotion); err != nil {
		utils.Error("Failed to update promotion", zap.Error(err))
		return nil, errors.New("failed to update promotion")
	}

	if len(req.ProductIDs) > 0 {
		if err := uc.repo.RemoveProducts(ctx, promotion.ID, []string{}); err != nil {
			utils.Warn("Failed to remove old products", zap.Error(err))
		}

		if err := uc.repo.AddProducts(ctx, promotion.ID, req.ProductIDs); err != nil {
			utils.Error("Failed to add products to promotion", zap.Error(err))
		}
	}

	updatedPromotion, err := uc.repo.FindByID(ctx, promotion.ID)
	if err != nil {
		utils.Error("Failed to retrieve updated promotion", zap.Error(err))
		return nil, errors.New("failed to retrieve updated promotion")
	}

	return mapPromotionToDTO(updatedPromotion), nil
}

func (uc *PromotionUseCase) Delete(ctx context.Context, id string) error {
	promotion, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("promotion not found")
		}
		utils.Error("Failed to get promotion", zap.Error(err))
		return errors.New("failed to get promotion")
	}

	if err := uc.repo.Delete(ctx, promotion.ID); err != nil {
		utils.Error("Failed to delete promotion", zap.Error(err))
		return errors.New("failed to delete promotion")
	}

	return nil
}

func (uc *PromotionUseCase) AddProducts(ctx context.Context, id string, req *dto.AddProductsToPromotionRequest) error {
	promotion, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("promotion not found")
		}
		return errors.New("failed to get promotion")
	}

	if promotion.Scope != "product" {
		return errors.New("can only add products to product-scoped promotions")
	}

	for _, productID := range req.ProductIDs {
		_, err := uc.productRepo.FindByID(ctx, productID)
		if err != nil {
			utils.Warn("Product not found", zap.String("product_id", productID))
			return errors.New("one or more products not found")
		}
	}

	if err := uc.repo.AddProducts(ctx, id, req.ProductIDs); err != nil {
		utils.Error("Failed to add products to promotion", zap.Error(err))
		return errors.New("failed to add products to promotion")
	}

	return nil
}

func (uc *PromotionUseCase) RemoveProducts(ctx context.Context, id string, req *dto.RemoveProductsFromPromotionRequest) error {
	promotion, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("promotion not found")
		}
		return errors.New("failed to get promotion")
	}

	if promotion.Scope != "product" {
		return errors.New("can only remove products from product-scoped promotions")
	}

	if err := uc.repo.RemoveProducts(ctx, id, req.ProductIDs); err != nil {
		utils.Error("Failed to remove products from promotion", zap.Error(err))
		return errors.New("failed to remove products from promotion")
	}

	return nil
}

func (uc *PromotionUseCase) GetActivePromotions(ctx context.Context) ([]dto.PromotionResponse, error) {
	promotions, err := uc.repo.FindActivePromotions(ctx)
	if err != nil {
		utils.Error("Failed to get active promotions", zap.Error(err))
		return nil, errors.New("failed to get active promotions")
	}

	responses := make([]dto.PromotionResponse, len(promotions))
	for i, promotion := range promotions {
		responses[i] = *mapPromotionToDTO(&promotion)
	}

	return responses, nil
}

func (uc *PromotionUseCase) GetProductsWithDiscount(ctx context.Context, page, pageSize int) ([]dto.ProductWithDiscountResponse, int64, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	now := time.Now()
	activePromotions, err := uc.repo.FindActivePromotions(ctx)
	if err != nil {
		utils.Error("Failed to get active promotions", zap.Error(err))
		return nil, 0, errors.New("failed to get active promotions")
	}

	productIDsMap := make(map[string][]entity.Promotion)
	for _, promotion := range activePromotions {
		if promotion.Scope == "product" {
			for _, pp := range promotion.PromotionProducts {
				productIDsMap[pp.ProductID] = append(productIDsMap[pp.ProductID], promotion)
			}
		}
	}

	productIDs := make([]string, 0, len(productIDsMap))
	for productID := range productIDsMap {
		productIDs = append(productIDs, productID)
	}

	if len(productIDs) == 0 {
		return []dto.ProductWithDiscountResponse{}, 0, nil
	}

	products, total, err := uc.productRepo.FindByIDs(ctx, productIDs, page, pageSize)
	if err != nil {
		utils.Error("Failed to get products", zap.Error(err))
		return nil, 0, errors.New("failed to get products")
	}

	responses := make([]dto.ProductWithDiscountResponse, len(products))
	for i, product := range products {
		promotions := productIDsMap[product.ID]

		var bestPromotion *entity.Promotion
		var maxDiscount float64 = 0

		for j := range promotions {
			promo := &promotions[j]
			if promo.IsActive && promo.StartDate.Before(now) && promo.EndDate.After(now) {
				var discount float64
				if promo.Type == "percentage" {
					discount = product.BasePrice * (promo.DiscountValue / 100)
					if promo.MaxDiscount > 0 && discount > promo.MaxDiscount {
						discount = promo.MaxDiscount
					}
				} else {
					discount = promo.DiscountValue
				}

				if discount > maxDiscount {
					maxDiscount = discount
					bestPromotion = promo
				}
			}
		}

		discountedPrice := product.BasePrice
		discountAmount := 0.0
		discountType := ""
		discountValue := 0.0

		if bestPromotion != nil {
			discountType = bestPromotion.Type
			discountValue = bestPromotion.DiscountValue

			if bestPromotion.Type == "percentage" {
				discountAmount = product.BasePrice * (bestPromotion.DiscountValue / 100)
				if bestPromotion.MaxDiscount > 0 && discountAmount > bestPromotion.MaxDiscount {
					discountAmount = bestPromotion.MaxDiscount
				}
			} else {
				discountAmount = bestPromotion.DiscountValue
			}

			discountedPrice = product.BasePrice - discountAmount
			if discountedPrice < 0 {
				discountedPrice = 0
			}
		}

		var images []dto.ProductImageShort
		for _, img := range product.Images {
			images = append(images, dto.ProductImageShort{
				ID:        img.ID,
				ImageURL:  img.ImageURL,
				IsPrimary: img.IsPrimary,
			})
		}

		responses[i] = dto.ProductWithDiscountResponse{
			ID:              product.ID,
			Name:            product.Name,
			SKU:             product.SKU,
			Slug:            product.Slug,
			Description:     product.Description,
			OriginalPrice:   product.BasePrice,
			DiscountedPrice: discountedPrice,
			DiscountAmount:  discountAmount,
			DiscountType:    discountType,
			DiscountValue:   discountValue,
			CategoryID:      product.CategoryID,
			IsPublished:     product.IsPublished,
			IsFeatured:      product.IsFeatured,
			TotalSold:       product.TotalSold,
			AvgRating:       product.AvgRating,
			ReviewCount:     product.ReviewCount,
			Images:          images,
			CreatedAt:       product.CreatedAt,
			UpdatedAt:       product.UpdatedAt,
		}
	}

	return responses, total, nil
}

func mapPromotionToDTO(promotion *entity.Promotion) *dto.PromotionResponse {
	response := &dto.PromotionResponse{
		ID:            promotion.ID,
		Name:          promotion.Name,
		Code:          promotion.Code,
		Type:          promotion.Type,
		Scope:         promotion.Scope,
		DiscountValue: promotion.DiscountValue,
		MinPurchase:   promotion.MinPurchase,
		MaxDiscount:   promotion.MaxDiscount,
		UsageLimit:    promotion.UsageLimit,
		UsagePerUser:  promotion.UsagePerUser,
		UsageCount:    promotion.UsageCount,
		IsActive:      promotion.IsActive,
		StartDate:     promotion.StartDate,
		EndDate:       promotion.EndDate,
		CreatedAt:     promotion.CreatedAt,
		UpdatedAt:     promotion.UpdatedAt,
	}

	if len(promotion.PromotionProducts) > 0 {
		products := make([]dto.PromotionProductShort, 0)
		for _, pp := range promotion.PromotionProducts {
			if pp.Product != nil {
				imageURL := ""
				if len(pp.Product.Images) > 0 {
					imageURL = pp.Product.Images[0].ImageURL
				}

				products = append(products, dto.PromotionProductShort{
					ID:       pp.Product.ID,
					Name:     pp.Product.Name,
					SKU:      pp.Product.SKU,
					Price:    pp.Product.BasePrice,
					ImageURL: imageURL,
				})
			}
		}
		response.Products = products
	}

	return response
}
