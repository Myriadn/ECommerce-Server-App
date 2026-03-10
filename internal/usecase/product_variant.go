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

type ProductVariantUsecase struct {
	productVariantRepo repository.ProductVariantRepoInterface
	config             *utils.Config
}

type ProductVariantUsecaseInterface interface {
	GetAllProductVariant(ctx context.Context, productId string) ([]dto.ProductVariantResponse, error)
	CreateProductVariant(ctx context.Context, productId string, req dto.ProductVariantCreate) (*entity.ProductVariant, error)
	DeleteProductVariant(ctx context.Context, id string) error
}

func NewProductVariantUsecase(repo repository.ProductVariantRepoInterface, config *utils.Config) ProductVariantUsecaseInterface {
	return &ProductVariantUsecase{
		productVariantRepo: repo,
		config:             config,
	}
}

func (u *ProductVariantUsecase) GetAllProductVariant(ctx context.Context, productId string) ([]dto.ProductVariantResponse, error) {
	utils.Debug("Getting all product variant in usecase")

	productVariantList, err := u.productVariantRepo.GetAllProductVariant(ctx, productId)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.ProductVariantResponse, 0)
	for _, variant := range productVariantList {
		item := dto.ProductVariantResponse{
			ID:              variant.ID,
			ProductID:       variant.ProductID,
			Name:            variant.Name,
			SKU:             variant.SKU,
			Stock:           variant.Stock,
			PriceAdjustment: variant.PriceAdjustment,
			Color:           variant.Color,
			Size:            variant.Size,
			Title:           variant.Title,
			Type:            variant.Type,
			IsActive:        variant.IsActive,
		}

		responses = append(responses, item)
	}

	return responses, nil
}

func (u *ProductVariantUsecase) CreateProductVariant(ctx context.Context, productId string, req dto.ProductVariantCreate) (*entity.ProductVariant, error) {
	utils.Info("Creating product variant in usecase",
		zap.String("name", req.Title))

	productVariantID := uuid.NewString()

	productVariant := &entity.ProductVariant{
		BaseModel: entity.BaseModel{
			ID: productVariantID,
		},
		ProductID:       productId,
		Name:            req.Name,
		SKU:             req.SKU,
		Stock:           req.Stock,
		PriceAdjustment: req.PriceAdjustment,
		Color:           req.Color,
		Size:            req.Size,
		Title:           req.Title,
		Type:            req.Type,
		IsActive:        req.IsActive,
	}

	if err := u.productVariantRepo.CreateProductVariant(ctx, productVariant); err != nil {
		utils.Error("Failed to create product variant in repository", zap.Error(err))
		return nil, err
	}

	return productVariant, nil
}

func (u *ProductVariantUsecase) DeleteProductVariant(ctx context.Context, id string) error {
	utils.Info("Deleting product variant in usecase",
		zap.String("product_variant_id", id))

	if err := u.productVariantRepo.DeleteProductVariant(ctx, id); err != nil {
		return err
	}

	utils.Info("Product variant deleted successfully",
		zap.String("product_variant_id", id))
	return nil
}
