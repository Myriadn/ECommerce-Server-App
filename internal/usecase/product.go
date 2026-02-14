package usecase

import (
	"context"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/repository"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type ProductUsecase struct {
	productRepo repository.ProductRepoInterface
	config      *utils.Config
}

type ProductUsecaseInterface interface {
	GetAllProduct(ctx context.Context, f dto.FilterRequest) (*dto.PaginationResponse, error)
	GetProductByID(ctx context.Context, id string) (*dto.ProductResponse, error)
	CreateProduct(ctx context.Context, req dto.ProductCreateRequest) (*entity.Product, error)
	UpdateProduct(ctx context.Context, id string, req dto.ProductUpdateRequest) (*entity.Product, error)
	DeleteProduct(ctx context.Context, id string) error
}

func NewProductUsecase(repo repository.ProductRepoInterface, config *utils.Config) ProductUsecaseInterface {
	return &ProductUsecase{
		productRepo: repo,
		config:      config,
	}
}

func (u *ProductUsecase) GetAllProduct(ctx context.Context, f dto.FilterRequest) (*dto.PaginationResponse, error) {
	utils.Debug("Getting all product in usecase")

	if f.Page <= 0 {
		f.Page = 1
	}
	if f.Limit <= 0 {
		f.Limit = 10
	}

	productList, totalItems, err := u.productRepo.GetAllProduct(ctx, f)
	if err != nil {
		return nil, err
	}

	totalPages := (int(totalItems) + f.Limit - 1) / f.Limit

	response := &dto.PaginationResponse{
		Data:       productList,
		Page:       f.Page,
		Limit:      f.Limit,
		TotalItems: int(totalItems),
		TotalPages: totalPages,
	}

	return response, nil
}

func (u *ProductUsecase) GetProductByID(ctx context.Context, id string) (*dto.ProductResponse, error) {
	utils.Debug("Getting product by id in usecase")

	product, err := u.productRepo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}

	var imageResponses []dto.ProductImageResponse
	for _, image := range product.Images {
		imageResponses = append(imageResponses, dto.ProductImageResponse{
			ID:        image.ID,
			ProductID: image.ProductID,
			ImageURL:  image.ImageURL,
			AltText:   image.AltText,
			IsPrimary: image.IsPrimary,
		})
	}

	var variantResponses []dto.ProductVariantResponse
	for _, v := range product.Variants {
		variantResponses = append(variantResponses, dto.ProductVariantResponse{
			ID:        v.ID,
			ProductID: v.ProductID,
			Title:     v.Title,
			Type:      v.Type,
			IsActive:  v.IsActive,
		})
	}

	categoryName := ""
	if product.Category != nil {
		categoryName = product.Category.Name
	}

	response := &dto.ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Slug:        product.Slug,
		CategoryID:  product.CategoryID,
		Category:    categoryName,
		SKU:         product.SKU,
		Stock:       product.InitialStock,
		Description: product.Description,
		Price:       product.BasePrice,
		IsPublished: product.IsPublished,
		IsFeatured:  product.IsFeatured,

		TotalSold:   product.TotalSold,
		AvgRating:   product.AvgRating,
		ReviewCount: product.ReviewCount,

		Images:   imageResponses,
		Variants: variantResponses,
	}

	return response, nil
}

func (u *ProductUsecase) CreateProduct(ctx context.Context, req dto.ProductCreateRequest) (*entity.Product, error) {
	utils.Info("Creating product in usecase",
		zap.String("name", req.Name))

	productID := uuid.NewString()

	product := &entity.Product{
		BaseModel: entity.BaseModel{
			ID: productID,
		},
		Name:         req.Name,
		CategoryID:   req.CategoryID,
		SKU:          req.SKU,
		InitialStock: req.Stock,
		Description:  req.Description,
		BasePrice:    req.BasePrice,
		IsPublished:  false,
	}

	if err := u.productRepo.CreateProduct(ctx, product); err != nil {
		utils.Error("Failed to create product in repository", zap.Error(err))
		return nil, err
	}

	return product, nil
}

func (u *ProductUsecase) UpdateProduct(ctx context.Context, id string, req dto.ProductUpdateRequest) (*entity.Product, error) {
	utils.Info("Updating product in usecase",
		zap.String("product_id", id))

	existingProduct, err := u.productRepo.GetProductByID(ctx, id)
	if err != nil {
		return nil, err
	}

	updateData := make(map[string]interface{})

	if req.Name != "" {
		updateData["name"] = req.Name

		updateData["slug"] = utils.GenerateSlug(req.Name)
	}

	if req.CategoryID != "" {
		updateData["category_id"] = req.CategoryID
	}

	if req.SKU != "" {
		updateData["sku"] = req.SKU
	}

	if req.Stock != nil {
		updateData["initial_stock"] = req.Stock
	}

	if req.Description != "" {
		updateData["description"] = req.Description
	}

	if req.BasePrice != nil {
		updateData["base_price"] = req.BasePrice
	}

	if req.IsPublished != nil {
		updateData["is_published"] = req.IsPublished
	}

	if req.IsFeatured != nil {
		updateData["is_featured"] = req.IsFeatured
	}

	if len(updateData) == 0 {
		utils.Debug("No updates to perform", zap.String("product_id", id))
		return existingProduct, nil
	}

	if err := u.productRepo.UpdateProduct(ctx, id, updateData); err != nil {
		return nil, err
	}

	updatedProduct, err := u.productRepo.GetProductByID(ctx, id)
	if err != nil {
		utils.Warn("Product updated but failed to fetch detail", zap.Error(err))
		return nil, err
	}

	return updatedProduct, nil
}

func (u *ProductUsecase) DeleteProduct(ctx context.Context, id string) error {
	utils.Info("Deleting product in usecase",
		zap.String("product_id", id))

	if err := u.productRepo.DeleteProduct(ctx, id); err != nil {
		return err
	}

	utils.Info("Product deleted successfully",
		zap.String("product_id", id))
	return nil
}
