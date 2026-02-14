package repository

import (
	"context"
	"errors"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type CartRepo struct {
	db *gorm.DB
}

type CartRepoInterface interface {
	GetAllCart(ctx context.Context) ([]*entity.Cart, error)
	GetCartByID(ctx context.Context, id string) (*entity.Cart, error)
	CreateCart(ctx context.Context, cart *entity.Cart) error
	UpdateCart(ctx context.Context, id string, data map[string]interface{}) error
	DeleteCart(ctx context.Context, id string) error
}

func NewCartRepo(db *gorm.DB) CartRepoInterface {
	return &CartRepo{
		db: db,
	}
}

func (r *CartRepo) GetAllCart(ctx context.Context) ([]*entity.Cart, error) {
	var carts []*entity.Cart

	query := r.db.WithContext(ctx).Model(&entity.Cart{})

	result := query.Find(&carts)

	if result.Error != nil {
		utils.Error("Failed to fetch cart list", zap.Error(result.Error))
		return nil, result.Error
	}

	return carts, nil
}

func (r *CartRepo) GetCartByID(ctx context.Context, id string) (*entity.Cart, error) {
	var cart entity.Cart

	result := r.db.WithContext(ctx).First(&cart, "id = ?", id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			utils.Warn("Cart not found",
				zap.String("cart_id", id))
			return nil, errors.New("cart not found")
		}
		utils.Error("Failed to fetch cart detail",
			zap.String("cart_id", id),
			zap.Error(result.Error))
		return nil, result.Error
	}

	utils.Debug("Cart detail fetched successfully",
		zap.String("cart_id", id),
		zap.String("product_id", cart.ProductID))
	return &cart, nil
}

func (r *CartRepo) CreateCart(ctx context.Context, cart *entity.Cart) error {

	if err := r.db.WithContext(ctx).Create(cart).Error; err != nil {
		utils.Error("Failed to create cart", zap.Error(err))
		return err
	}

	utils.Info("Cart created successfully",
		zap.String("cart_id", cart.ID))
	return nil
}

func (r *CartRepo) UpdateCart(ctx context.Context, id string, data map[string]interface{}) error {
	result := r.db.WithContext(ctx).Model(&entity.Cart{}).Where("id = ?", id).Updates(data)

	if result.Error != nil {
		utils.Error("Failed to update cart",
			zap.String("cart_id", id),
			zap.Error(result.Error))
		return result.Error
	}

	if result.RowsAffected == 0 {
		utils.Warn("Cart not found for update",
			zap.String("cart_id", id))
		return errors.New("cart not found")
	}

	utils.Info("Cart updated successfully",
		zap.String("cart_id", id),
		zap.Int64("rows_affected", result.RowsAffected))
	return nil
}

func (r *CartRepo) DeleteCart(ctx context.Context, id string) error {
	result := r.db.WithContext(ctx).Delete(&entity.Cart{}, "id = ?", id)

	if result.Error != nil {
		utils.Error("Failed to delete cart",
			zap.String("cart_id", id),
			zap.Error(result.Error))
		return result.Error
	}

	if result.RowsAffected == 0 {
		utils.Warn("Cart not found for deletion",
			zap.String("cart_id", id))
		return errors.New("cart not found")
	}

	utils.Info("Cart deleted successfully",
		zap.String("cart_id", id))
	return nil
}
