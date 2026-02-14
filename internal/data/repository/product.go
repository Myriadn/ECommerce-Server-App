package repository

import (
	"context"
	"errors"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type ProductRepo struct {
	db *gorm.DB
}

type ProductRepoInterface interface {
	GetAllProduct(ctx context.Context, f dto.FilterRequest) ([]*entity.Product, int64, error)
	GetProductByID(ctx context.Context, id string) (*entity.Product, error)
	CreateProduct(ctx context.Context, product *entity.Product) error
	UpdateProduct(ctx context.Context, id string, data map[string]interface{}) error
	DeleteProduct(ctx context.Context, id string) error
}

func NewProductRepo(db *gorm.DB) ProductRepoInterface {
	return &ProductRepo{
		db: db,
	}
}

func (r *ProductRepo) GetAllProduct(ctx context.Context, f dto.FilterRequest) ([]*entity.Product, int64, error) {
	var products []*entity.Product
	var totalItems int64

	offset := (f.Page - 1) * f.Limit
	query := r.db.WithContext(ctx).Model(&entity.Product{})

	// search by name
	if f.Search != "" {
		query = query.Where("name ILIKE ?", "%"+f.Search+"%")
	}

	// filter by category
	if f.Category != "" {
		query = query.Where("category_id = ?", f.Category)
	}

	if err := query.Count(&totalItems).Error; err != nil {
		utils.Error("Failed to count products",
			zap.Error(err))
		return nil, 0, err
	}

	result := query.Limit(f.Limit).Offset(offset).Find(&products)

	if result.Error != nil {
		utils.Error("Failed to fetch product list", zap.Error(result.Error))
		return nil, 0, result.Error
	}

	return products, totalItems, nil
}

func (r *ProductRepo) GetProductByID(ctx context.Context, id string) (*entity.Product, error) {
	var product entity.Product

	result := r.db.WithContext(ctx).Preload("Category").Preload("Variants").Preload("Images").Where("id = ?", id).First(&product)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			utils.Warn("Product not found",
				zap.String("product_id", id))
			return nil, errors.New("product not found")
		}
		utils.Error("Failed to fetch product detail",
			zap.String("product_id", id),
			zap.Error(result.Error))
		return nil, result.Error
	}

	utils.Debug("Product detail fetched successfully",
		zap.String("product_id", id),
		zap.String("name", product.Name))
	return &product, nil
}

func (r *ProductRepo) CreateProduct(ctx context.Context, product *entity.Product) error {

	if err := r.db.WithContext(ctx).Create(product).Error; err != nil {
		utils.Error("Failed to create product", zap.Error(err))
		return err
	}

	if err := r.db.WithContext(ctx).Preload("Category").First(product, "id = ?", product.ID).Error; err != nil {
		return err
	}

	utils.Info("Product created successfully",
		zap.String("product_id", product.ID),
		zap.String("name", product.Name))
	return nil
}

func (r *ProductRepo) UpdateProduct(ctx context.Context, id string, data map[string]interface{}) error {
	result := r.db.WithContext(ctx).Model(&entity.Product{}).Where("id = ?", id).Updates(data)

	if result.Error != nil {
		utils.Error("Failed to update product",
			zap.String("product_id", id),
			zap.Error(result.Error))
		return result.Error
	}

	if result.RowsAffected == 0 {
		utils.Warn("Product not found for update",
			zap.String("product_id", id))
		return errors.New("product not found")
	}

	utils.Info("Product updated successfully",
		zap.String("product_id", id),
		zap.Int64("rows_affected", result.RowsAffected))
	return nil
}

func (r *ProductRepo) DeleteProduct(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&entity.Product{}, "id = ?", id)

	if result.Error != nil {
		utils.Error("Failed to delete product",
			zap.String("product_id", id),
			zap.Error(result.Error))
		return result.Error
	}

	if result.RowsAffected == 0 {
		utils.Warn("Product not found for deletion",
			zap.String("product_id", id))
		return errors.New("product not found")
	}

	utils.Info("Product deleted successfully",
		zap.String("product_id", id))
	return nil
}
