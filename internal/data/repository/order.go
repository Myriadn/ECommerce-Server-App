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

type OrderRepo struct {
	db *gorm.DB
}

type OrderRepoInterface interface {
	GetAllOrder(ctx context.Context, f dto.FilterRequest) ([]*entity.Order, int64, error)
	GetOrderByID(ctx context.Context, id string) (*entity.Order, error)
	UpdateOrder(ctx context.Context, id string, data map[string]interface{}) error
}

func NewOrderRepo(db *gorm.DB) OrderRepoInterface {
	return &OrderRepo{
		db: db,
	}
}

func (r *OrderRepo) GetAllOrder(ctx context.Context, f dto.FilterRequest) ([]*entity.Order, int64, error) {
	var orders []*entity.Order
	var totalItems int64

	offset := (f.Page - 1) * f.Limit
	query := r.db.WithContext(ctx).Model(&entity.Order{})

	if err := query.Count(&totalItems).Error; err != nil {
		utils.Error("Failed to count orders",
			zap.Error(err))
		return nil, 0, err
	}

	result := query.Preload("User").Preload("Address").Preload("PaymentMethod").
		Limit(f.Limit).Offset(offset).
		Order("created_at DESC").
		Find(&orders)

	if result.Error != nil {
		utils.Error("Failed to fetch order list", zap.Error(result.Error))
		return nil, 0, result.Error
	}

	return orders, totalItems, nil
}

func (r *OrderRepo) GetOrderByID(ctx context.Context, id string) (*entity.Order, error) {
	var order entity.Order

	result := r.db.WithContext(ctx).
		Preload("User").
		Preload("Address").
		Preload("PaymentMethod").
		Preload("Items").
		First(&order, "id = ?", id)

	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			utils.Warn("Order not found",
				zap.String("order_id", id))
			return nil, errors.New("order not found")
		}
		utils.Error("Failed to fetch order detail",
			zap.String("order_id", id),
			zap.Error(result.Error))
		return nil, result.Error
	}

	utils.Debug("Order detail fetched successfully",
		zap.String("order_id", id),
		zap.String("order_number", order.OrderNumber))
	return &order, nil
}

func (r *OrderRepo) UpdateOrder(ctx context.Context, id string, data map[string]interface{}) error {
	result := r.db.WithContext(ctx).Model(&entity.Order{}).Where("id = ?", id).Updates(data)

	if result.Error != nil {
		utils.Error("Failed to update order",
			zap.String("order_id", id),
			zap.Error(result.Error))
		return result.Error
	}

	if result.RowsAffected == 0 {
		utils.Warn("Order not found for update",
			zap.String("order_id", id))
		return errors.New("order not found")
	}

	utils.Info("Order updated successfully",
		zap.String("order_id", id),
		zap.Int64("rows_affected", result.RowsAffected))
	return nil
}
