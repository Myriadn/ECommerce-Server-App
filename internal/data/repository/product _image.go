package repository

import (
	"context"
	"errors"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ProductImageRepo struct {
	db *gorm.DB
}

type ProductImageRepoInterface interface {
	GetAllProductImage(ctx context.Context, productId string) ([]*entity.ProductImage, error)
	CreateProductImage(ctx context.Context, productImage *entity.ProductImage) error
	DeleteProductImage(ctx context.Context, id string) error
}

func NewProductImageRepo(db *gorm.DB) ProductImageRepoInterface {
	return &ProductImageRepo{
		db: db,
	}
}

func (r *ProductImageRepo) GetAllProductImage(ctx context.Context, productId string) ([]*entity.ProductImage, error) {
	var images []*entity.ProductImage

	result := r.db.WithContext(ctx).Model(&entity.ProductImage{}).Where("product_id = ?", productId).Find(&images)

	if result.Error != nil {
		utils.Error("Failed to fetch product image list", zap.Error(result.Error))
		return nil, result.Error
	}

	return images, nil
}

func (r *ProductImageRepo) CreateProductImage(ctx context.Context, productImage *entity.ProductImage) error {

	if err := r.db.WithContext(ctx).Create(productImage).Error; err != nil {
		utils.Error("Failed to create product image", zap.Error(err))
		return err
	}

	utils.Info("Product image created successfully",
		zap.String("product_image_id", productImage.ID),
		zap.String("image_url", productImage.ImageURL))
	return nil
}

func (r *ProductImageRepo) DeleteProductImage(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&entity.ProductImage{}, "id = ?", id)

	if result.Error != nil {
		utils.Error("Failed to delete product image",
			zap.String("product_image_id", id),
			zap.Error(result.Error))
		return result.Error
	}

	if result.RowsAffected == 0 {
		utils.Warn("Product image not found for deletion",
			zap.String("product_image_id", id))
		return errors.New("product image not found")
	}

	utils.Info("Product image deleted successfully",
		zap.String("product_image_id", id))
	return nil
}
