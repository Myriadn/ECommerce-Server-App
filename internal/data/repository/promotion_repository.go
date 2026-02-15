package repository

import (
	"context"
	"time"

	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type PromotionRepository struct {
	repo Repository
}

func NewPromotionRepository(repo Repository) *PromotionRepository {
	return &PromotionRepository{repo: repo}
}

func (r *PromotionRepository) Create(ctx context.Context, promotion *entity.Promotion) error {
	return r.repo.DB.WithContext(ctx).Create(promotion).Error
}

func (r *PromotionRepository) FindByID(ctx context.Context, id string) (*entity.Promotion, error) {
	var promotion entity.Promotion
	err := r.repo.DB.WithContext(ctx).
		Preload("PromotionProducts.Product.Images", func(db *gorm.DB) *gorm.DB {
			return db.Where("is_primary = ?", true).Order("sequence ASC").Limit(1)
		}).
		Where("id = ?", id).
		First(&promotion).Error
	return &promotion, err
}

func (r *PromotionRepository) FindByCode(ctx context.Context, code string) (*entity.Promotion, error) {
	var promotion entity.Promotion
	err := r.repo.DB.WithContext(ctx).
		Where("code = ?", code).
		First(&promotion).Error
	return &promotion, err
}

func (r *PromotionRepository) FindAll(ctx context.Context, page, pageSize int, isActive *bool, scope string) ([]entity.Promotion, int64, error) {
	var promotions []entity.Promotion
	var total int64

	query := r.repo.DB.WithContext(ctx).Model(&entity.Promotion{})

	if isActive != nil {
		query = query.Where("is_active = ?", *isActive)
	}

	if scope != "" {
		query = query.Where("scope = ?", scope)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.
		Preload("PromotionProducts.Product.Images", func(db *gorm.DB) *gorm.DB {
			return db.Where("is_primary = ?", true).Order("sequence ASC").Limit(1)
		}).
		Order("created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&promotions).Error

	return promotions, total, err
}

func (r *PromotionRepository) Update(ctx context.Context, promotion *entity.Promotion) error {
	return r.repo.DB.WithContext(ctx).Save(promotion).Error
}

func (r *PromotionRepository) Delete(ctx context.Context, id string) error {
	return r.repo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("promotion_id = ?", id).Delete(&entity.PromotionProduct{}).Error; err != nil {
			return err
		}

		return tx.Delete(&entity.Promotion{}, "id = ?", id).Error
	})
}

func (r *PromotionRepository) AddProducts(ctx context.Context, promotionID string, productIDs []string) error {
	return r.repo.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, productID := range productIDs {
			exists := false
			if err := tx.Model(&entity.PromotionProduct{}).
				Select("count(*) > 0").
				Where("promotion_id = ? AND product_id = ?", promotionID, productID).
				Find(&exists).Error; err != nil {
				return err
			}

			if !exists {
				pp := &entity.PromotionProduct{
					ID:          uuid.New().String(),
					PromotionID: promotionID,
					ProductID:   productID,
					CreatedAt:   time.Now(),
				}
				if err := tx.Create(pp).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func (r *PromotionRepository) RemoveProducts(ctx context.Context, promotionID string, productIDs []string) error {
	return r.repo.DB.WithContext(ctx).
		Where("promotion_id = ? AND product_id IN ?", promotionID, productIDs).
		Delete(&entity.PromotionProduct{}).Error
}

func (r *PromotionRepository) GetProductsByPromotionID(ctx context.Context, promotionID string) ([]entity.Product, error) {
	var products []entity.Product
	err := r.repo.DB.WithContext(ctx).
		Joins("INNER JOIN promotion_products ON promotion_products.product_id = products.id").
		Where("promotion_products.promotion_id = ?", promotionID).
		Preload("Images", func(db *gorm.DB) *gorm.DB {
			return db.Where("is_primary = ?", true).Order("sequence ASC").Limit(1)
		}).
		Find(&products).Error
	return products, err
}

func (r *PromotionRepository) FindActivePromotions(ctx context.Context) ([]entity.Promotion, error) {
	var promotions []entity.Promotion
	now := time.Now()
	err := r.repo.DB.WithContext(ctx).
		Where("is_active = ? AND start_date <= ? AND end_date >= ?", true, now, now).
		Preload("PromotionProducts.Product").
		Order("created_at DESC").
		Find(&promotions).Error
	return promotions, err
}

func (r *PromotionRepository) FindActivePromotionsByProductID(ctx context.Context, productID string) ([]entity.Promotion, error) {
	var promotions []entity.Promotion
	now := time.Now()
	err := r.repo.DB.WithContext(ctx).
		Joins("INNER JOIN promotion_products ON promotion_products.promotion_id = promotions.id").
		Where("promotion_products.product_id = ? AND promotions.is_active = ? AND promotions.start_date <= ? AND promotions.end_date >= ?",
			productID, true, now, now).
		Order("promotions.discount_value DESC").
		Find(&promotions).Error
	return promotions, err
}

func (r *PromotionRepository) IncrementUsageCount(ctx context.Context, promotionID string) error {
	return r.repo.DB.WithContext(ctx).
		Model(&entity.Promotion{}).
		Where("id = ?", promotionID).
		Update("usage_count", gorm.Expr("usage_count + ?", 1)).Error
}
