package usecase

import (
	"context"
	"errors"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/repository"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"go.uber.org/zap"
)

type OrderUsecase struct {
	orderRepo repository.OrderRepoInterface
	config    *utils.Config
}

type OrderUsecaseInterface interface {
	GetAllOrder(ctx context.Context, f dto.FilterRequest) (*dto.PaginationResponse, error)
	GetOrderDetail(ctx context.Context, id string) (*dto.OrderDetailResponse, error)
	ProcessOrder(ctx context.Context, id string, req dto.ProcessOrderRequest) error
	CancelOrder(ctx context.Context, id string, req dto.CancelOrderRequest) error
}

func NewOrderUsecase(repo repository.OrderRepoInterface, config *utils.Config) OrderUsecaseInterface {
	return &OrderUsecase{
		orderRepo: repo,
		config:    config,
	}
}

func (u *OrderUsecase) GetAllOrder(ctx context.Context, f dto.FilterRequest) (*dto.PaginationResponse, error) {
	utils.Debug("Getting all order in usecase")

	if f.Page <= 0 {
		f.Page = 1
	}
	if f.Limit <= 0 {
		f.Limit = 10
	}

	orderList, totalItems, err := u.orderRepo.GetAllOrder(ctx, f)
	if err != nil {
		return nil, err
	}

	var dataResponses []dto.OrderListResponse
	for _, o := range orderList {
		userName := "Unknown"
		if o.User != nil {
			userName = o.User.Name
		}

		address := "No Address"
		if o.Address != nil {
			address = o.Address.Label
		}

		paymentMethod := "Unknown"
		if o.PaymentMethod != nil {
			paymentMethod = o.PaymentMethod.Name
		}

		dataResponses = append(dataResponses, dto.OrderListResponse{
			ID:            o.ID,
			OrderNumber:   o.OrderNumber,
			UserName:      userName,
			Address:       address,
			PaymentMethod: paymentMethod,
			FinalAmount:   o.FinalAmount,
			Status:        o.Status,
		})
	}

	if dataResponses == nil {
		dataResponses = make([]dto.OrderListResponse, 0)
	}

	totalPages := (int(totalItems) + f.Limit - 1) / f.Limit

	response := &dto.PaginationResponse{
		Data:       dataResponses,
		Page:       f.Page,
		Limit:      f.Limit,
		TotalItems: int(totalItems),
		TotalPages: totalPages,
	}

	return response, nil
}

func (u *OrderUsecase) GetOrderDetail(ctx context.Context, id string) (*dto.OrderDetailResponse, error) {
	utils.Debug("Getting order detail in usecase", zap.String("order_id", id))

	order, err := u.orderRepo.GetOrderByID(ctx, id)
	if err != nil {
		return nil, err
	}

	address := "No Address"
	if order.Address != nil {
		address = order.Address.Label
	}

	var items []dto.OrderItemResponse
	for _, item := range order.Items {
		items = append(items, dto.OrderItemResponse{
			ProductName: item.ProductNameSnapshot,
			Quantity:    item.Quantity,
			UnitPrice:   item.UnitPrice,
			TotalPrice:  item.Subtotal,
		})
	}

	if items == nil {
		items = make([]dto.OrderItemResponse, 0)
	}

	trackingNumber := ""
	if order.TrackingNumber != nil {
		trackingNumber = *order.TrackingNumber
	}

	paymentMethod := "Unknown"
	if order.PaymentMethod != nil {
		paymentMethod = order.PaymentMethod.Name
	}

	response := &dto.OrderDetailResponse{
		ID:             order.ID,
		OrderNumber:    order.OrderNumber,
		Address:        address,
		PaymentMethod:  paymentMethod,
		Status:         order.Status,
		TrackingNumber: trackingNumber,
		SubTotal:       order.Subtotal,
		Items:          items,
	}

	return response, nil
}

func (u *OrderUsecase) ProcessOrder(ctx context.Context, id string, req dto.ProcessOrderRequest) error {
	utils.Info("Processing order in usecase", zap.String("order_id", id))

	existingOrder, err := u.orderRepo.GetOrderByID(ctx, id)
	if err != nil {
		return err
	}

	updateData := make(map[string]interface{})

	if existingOrder.Status == "Created" {
		updateData["status"] = "Process"
	} else if existingOrder.Status == "Process" {
		if req.TrackingNumber == "" {
			utils.Warn("Process order failed: missing tracking number", zap.String("order_id", id))
			return errors.New("tracking number is required")
		}
		updateData["status"] = "Completed"

		updateData["tracking_number"] = &req.TrackingNumber
	} else {
		return errors.New("order cannot be processed from current status")
	}

	if err := u.orderRepo.UpdateOrder(ctx, id, updateData); err != nil {
		return err
	}

	return nil
}

func (u *OrderUsecase) CancelOrder(ctx context.Context, id string, req dto.CancelOrderRequest) error {
	utils.Info("Canceling order in usecase", zap.String("order_id", id))

	existingOrder, err := u.orderRepo.GetOrderByID(ctx, id)
	if err != nil {
		return err
	}

	if existingOrder.Status == "Completed" || existingOrder.Status == "Canceled" {
		utils.Warn("Cancel order failed: invalid status", zap.String("order_id", id), zap.String("status", existingOrder.Status))
		return errors.New("cannot cancel an already completed or canceled order")
	}

	updateData := make(map[string]interface{})
	updateData["status"] = "Canceled"

	if req.CancelReason != "" {
		updateData["cancel_reason"] = &req.CancelReason
	}

	if err := u.orderRepo.UpdateOrder(ctx, id, updateData); err != nil {
		return err
	}

	return nil
}
