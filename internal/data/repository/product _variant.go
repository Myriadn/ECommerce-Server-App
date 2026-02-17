package repository

import (
	"context"
	"errors"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ProductVariantRepo struct {
	db *gorm.DB
}

type ProductVariantRepoInterface interface {
	GetAllProductVariant(ctx context.Context, productId string) ([]*entity.ProductVariant, error)
	CreateProductVariant(ctx context.Context, productVariant *entity.ProductVariant) error
	DeleteProductVariant(ctx context.Context, id string) error
}

func NewProductVariantRepo(db *gorm.DB) ProductVariantRepoInterface {
	return &ProductVariantRepo{
		db: db,
	}
}

func (r *ProductVariantRepo) GetAllProductVariant(ctx context.Context, productId string) ([]*entity.ProductVariant, error) {
	var products []*entity.ProductVariant

	result := r.db.WithContext(ctx).Model(&entity.ProductVariant{}).Where("product_id = ?", productId).Find(&products)

	if result.Error != nil {
		utils.Error("Failed to fetch product variant list", zap.Error(result.Error))
		return nil, result.Error
	}

	return products, nil
}

func (r *ProductVariantRepo) CreateProductVariant(ctx context.Context, productVariant *entity.ProductVariant) error {

	if err := r.db.WithContext(ctx).Create(productVariant).Error; err != nil {
		utils.Error("Failed to create product variant", zap.Error(err))
		return err
	}

	utils.Info("Product variant created successfully",
		zap.String("product_variant_id", productVariant.ProductID),
		zap.String("name", productVariant.Title))
	return nil
}

func (r *ProductVariantRepo) DeleteProductVariant(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&entity.ProductVariant{}, "id = ?", id)

	if result.Error != nil {
		utils.Error("Failed to delete product variant",
			zap.String("product_variant_id", id),
			zap.Error(result.Error))
		return result.Error
	}

	if result.RowsAffected == 0 {
		utils.Warn("Product variant not found for deletion",
			zap.String("product_variant_id", id))
		return errors.New("product variant not found")
	}

	utils.Info("Product variant deleted successfully",
		zap.String("product_variant_id", id))
	return nil
}
