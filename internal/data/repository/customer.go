package repository

import (
	"context"
	"errors"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

type CustomerRepo struct {
	db *gorm.DB
}

type CustomerRepoInterface interface {
	CreateAddress(ctx context.Context, address *entity.Address) error
	GetAddressesByUserID(ctx context.Context, userID string) ([]*entity.Address, error)
	SetDefaultAddress(ctx context.Context, userID, addressID string) error

	GetCartItemsByUserID(ctx context.Context, userID string) ([]*entity.Cart, error)
	GetCustomerOrders(ctx context.Context, userID string) ([]*entity.Order, error)

	CreateOrderTransaction(ctx context.Context, order *entity.Order, items []*entity.OrderItem, cartIDs []string) error
}

func NewCustomerRepo(db *gorm.DB) CustomerRepoInterface {
	return &CustomerRepo{
		db: db,
	}
}

func (r *CustomerRepo) CreateAddress(ctx context.Context, address *entity.Address) error {
	if err := r.db.WithContext(ctx).Create(address).Error; err != nil {
		utils.Error("Failed to create address", zap.Error(err))
		return err
	}
	return nil
}

func (r *CustomerRepo) GetAddressesByUserID(ctx context.Context, userID string) ([]*entity.Address, error) {
	var addresses []*entity.Address
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Order("is_default DESC").Find(&addresses).Error
	if err != nil {
		utils.Error("Failed to get addresses", zap.Error(err), zap.String("user_id", userID))
		return nil, err
	}
	return addresses, nil
}

func (r *CustomerRepo) SetDefaultAddress(ctx context.Context, userID, addressID string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&entity.Address{}).Where("user_id = ?", userID).Update("is_default", false).Error; err != nil {
			return err
		}

		if err := tx.Model(&entity.Address{}).Where("id = ? AND user_id = ?", addressID, userID).Update("is_default", true).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *CustomerRepo) GetCartItemsByUserID(ctx context.Context, userID string) ([]*entity.Cart, error) {
	var carts []*entity.Cart
	err := r.db.WithContext(ctx).
		Preload("Product").
		Where("user_id = ?", userID).Find(&carts).Error

	if err != nil {
		utils.Error("Failed to fetch cart items", zap.Error(err), zap.String("user_id", userID))
		return nil, err
	}
	return carts, nil
}

func (r *CustomerRepo) GetCustomerOrders(ctx context.Context, userID string) ([]*entity.Order, error) {
	var orders []*entity.Order
	err := r.db.WithContext(ctx).
		Preload("Items").
		Preload("PaymentMethod").
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&orders).Error

	if err != nil {
		utils.Error("Failed to fetch customer orders", zap.Error(err), zap.String("user_id", userID))
		return nil, err
	}
	return orders, nil
}

func (r *CustomerRepo) CreateOrderTransaction(ctx context.Context, order *entity.Order, items []*entity.OrderItem, cartIDs []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(order).Error; err != nil {
			return err
		}

		for _, item := range items {
			if err := tx.Create(item).Error; err != nil {
				return err
			}

			result := tx.Model(&entity.Product{}).
				Where("id = ? AND initial_stock >= ?", item.ProductID, item.Quantity).
				Update("initial_stock", gorm.Expr("initial_stock - ?", item.Quantity))

			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return errors.New("insufficient stock for product: " + item.ProductNameSnapshot)
			}
		}

		if len(cartIDs) > 0 {
			if err := tx.Where("id IN ?", cartIDs).Delete(&entity.Cart{}).Error; err != nil {
				return err
			}
		}

		return nil
	})
}
