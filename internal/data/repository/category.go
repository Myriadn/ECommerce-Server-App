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

type CategoryRepo struct {
	db *gorm.DB
}

type CategoryRepoInterface interface {
	GetAllCategory(ctx context.Context, f dto.FilterRequest) ([]*entity.Category, int64, error)
	GetCategoryByID(ctx context.Context, id string) (*entity.Category, error)
	CreateCategory(ctx context.Context, category *entity.Category) error
	UpdateCategory(ctx context.Context, id string, data map[string]interface{}) error
	DeleteCategory(ctx context.Context, id string) error
}

func NewCategoryRepo(db *gorm.DB) CategoryRepoInterface{
	return &CategoryRepo{
		db: db,
	}
}

func (r *CategoryRepo) GetAllCategory(ctx context.Context, f dto.FilterRequest) ([]*entity.Category, int64, error) {
	var categories []*entity.Category
	var totalItems int64

	offset := (f.Page - 1) * f.Limit
	query := r.db.WithContext(ctx).Model(&entity.Category{})

	if err := query.Count(&totalItems).Error; err != nil {
		utils.Error("Failed to count categories",
			zap.Error(err))
		return nil, 0, err
	}

	// // pagination
	// if f.Limit <= 0 {
	// 	f.Limit = 10
	// }
	// if f.Page <= 0 {
	// 	f.Page = 1
	// }
	// offset := (f.Page - 1) * f.Limit

	result := query.Limit(f.Limit).Offset(offset).Find(&categories)

	if result.Error != nil {
		utils.Error("Failed to fetch category list", zap.Error(result.Error))
		return nil, 0, result.Error
	}

	// utils.Info("Category list fetched successfully",
	// 	zap.Int("count", len(categories)),
	// 	zap.Int64("total_items", totalItems),
	// 	zap.Int("page", f.Page),
	// 	zap.Int("limit", f.Limit))

	return categories, totalItems, nil
}

func (r *CategoryRepo) GetCategoryByID(ctx context.Context, id string) (*entity.Category, error) {
	var category entity.Category
	
	result := r.db.WithContext(ctx).First(&category, "id = ?", id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			utils.Warn("Category not found",
				zap.String("category_id", id))
			return nil, errors.New("category not found")
		}
		utils.Error("Failed to fetch category detail",
			zap.String("category_id", id),
			zap.Error(result.Error))
		return nil, result.Error
	}

	utils.Debug("Category detail fetched successfully",
		zap.String("category_id", id),
		zap.String("name", category.Name))
	return &category, nil
}

func (r *CategoryRepo) CreateCategory(ctx context.Context, category *entity.Category) error {
	// result := r.db.WithContext(ctx).Create(category)
	// if result.Error != nil {
	// 	utils.Error("Failed to create category",
	// 		zap.Error(result.Error))
	// 	return result.Error
	// }

	if err := r.db.WithContext(ctx).Create(category).Error; err != nil {
        utils.Error("Failed to create category", zap.Error(err))
        return err
    }

	utils.Info("Category created successfully",
		zap.String("category_id", category.ID),
		zap.String("name", category.Name))
	return nil
}

func (r *CategoryRepo) UpdateCategory(ctx context.Context, id string, data map[string]interface{}) error {
	result := r.db.WithContext(ctx).Model(&entity.Category{}).Where("id = ?", id).Updates(data)
	
	if result.Error != nil {
		utils.Error("Failed to update category",
			zap.String("category_id", id),
			zap.Error(result.Error))
		return result.Error
	}

	if result.RowsAffected == 0 {
		utils.Warn("Category not found for update",
			zap.String("category_id", id))
		return errors.New("category not found")
	}

	utils.Info("Category updated successfully",
		zap.String("category_id", id),
		zap.Int64("rows_affected", result.RowsAffected))
	return nil
}

func (r *CategoryRepo) DeleteCategory(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&entity.Category{}, "id = ?", id)

	if result.Error != nil {
		utils.Error("Failed to delete category",
			zap.String("category_id", id),
			zap.Error(result.Error))
		return result.Error
	}

	if result.RowsAffected == 0 {
		utils.Warn("Category not found for deletion",
			zap.String("category_id", id))
		return errors.New("category not found")
	}

	utils.Info("Category deleted successfully",
		zap.String("category_id", id))
	return nil
}