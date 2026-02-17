package usecase

import (
	"context"
	"errors"
	"time"

	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/repository"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type CustomerUsecase struct {
	customerRepo repository.CustomerRepoInterface
}

type CustomerUsecaseInterface interface {
	AddAddress(ctx context.Context, userID string, req dto.AddressRequest) (*entity.Address, error)
	GetMyAddresses(ctx context.Context, userID string) ([]dto.AddressResponse, error)
	UpdateAddress(ctx context.Context, userID, addressID string, req dto.AddressUpdate) (*entity.Address, error)
	SetDefaultAddress(ctx context.Context, userID, addressID string) error
	DeleteAddress(ctx context.Context, userID, addressID string) error

	PreviewCheckout(ctx context.Context, userID string) (*dto.CheckoutPreviewResponse, error)
	CreateOrder(ctx context.Context, userID string, req dto.CreateOrderRequest) (*entity.Order, error)
	GetMyOrderHistory(ctx context.Context, userID string) ([]dto.OrderListResponse, error)
}

func NewCustomerUsecase(repo repository.CustomerRepoInterface) CustomerUsecaseInterface {
	return &CustomerUsecase{
		customerRepo: repo,
	}
}

func (u *CustomerUsecase) AddAddress(ctx context.Context, userID string, req dto.AddressRequest) (*entity.Address, error) {
	utils.Info("Adding address in usecase", zap.String("user_id", userID))

	isDef := false
	if req.IsDefault != nil {
		isDef = *req.IsDefault
	}

	address := &entity.Address{
		BaseModel:     entity.BaseModel{ID: uuid.NewString()},
		UserID:        userID,
		Label:         req.Label,
		RecipientName: req.RecipientName,
		PhoneNumber:   req.PhoneNumber,
		FullAddress:   req.FullAddress,
		City:          req.City,
		Province:      req.Province,
		PostalCode:    req.PostalCode,
		IsDefault:     isDef,
	}

	if err := u.customerRepo.CreateAddress(ctx, address); err != nil {
		return nil, err
	}

	return address, nil
}

func (u *CustomerUsecase) GetMyAddresses(ctx context.Context, userID string) ([]dto.AddressResponse, error) {
	addresses, err := u.customerRepo.GetAddressesByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	var res []dto.AddressResponse
	for _, a := range addresses {
		res = append(res, dto.AddressResponse{
			ID:            a.ID,
			Label:         a.Label,
			RecipientName: a.RecipientName,
			PhoneNumber:   a.PhoneNumber,
			FullAddress:   a.FullAddress,
			City:          a.City,
			IsDefault:     a.IsDefault,
		})
	}

	if res == nil {
		res = make([]dto.AddressResponse, 0)
	}
	return res, nil
}

func (u *CustomerUsecase) UpdateAddress(ctx context.Context, userID, addressID string, req dto.AddressUpdate) (*entity.Address, error) {
	utils.Info("Updating address in usecase",
		zap.String("address_id", addressID),
		zap.String("user_id", userID))

	existingAddress, err := u.customerRepo.GetAddressByIDAndUserID(ctx, userID, addressID)
	if err != nil {
		return nil, err
	}

	updateData := make(map[string]interface{})

	if req.Label != "" {
		updateData["label"] = req.Label
	}

	if req.RecipientName != "" {
		updateData["recipient_name"] = req.RecipientName
	}

	if req.PhoneNumber != "" {
		updateData["phone_number"] = req.PhoneNumber
	}

	if req.City != "" {
		updateData["city"] = req.City
	}

	if req.Province != "" {
		updateData["province"] = req.Province
	}

	if req.PostalCode != "" {
		updateData["postal_code"] = req.PostalCode
	}

	if req.FullAddress != "" {
		updateData["full_address"] = req.FullAddress
	}

	setAsDefault := false
	if req.IsDefault != nil {
		updateData["is_default"] = *req.IsDefault
		if *req.IsDefault == true {
			setAsDefault = true
		}
	}

	if len(updateData) == 0 {
		utils.Debug("No updates to perform", zap.String("address_id", addressID))
		return existingAddress, nil
	}

	if err := u.customerRepo.UpdateAddress(ctx, userID, addressID, updateData); err != nil {
		return nil, err
	}

	if setAsDefault {
		_ = u.customerRepo.SetDefaultAddress(ctx, userID, addressID)
	}

	updatedAddress, err := u.customerRepo.GetAddressByIDAndUserID(ctx, userID, addressID)
	if err != nil {
		utils.Warn("Address updated but failed to fetch detail", zap.Error(err))
		return nil, err
	}

	return updatedAddress, nil
}

func (u *CustomerUsecase) SetDefaultAddress(ctx context.Context, userID, addressID string) error {
	utils.Info("Setting default address in usecase", zap.String("address_id", addressID))
	return u.customerRepo.SetDefaultAddress(ctx, userID, addressID)
}

func (u *CustomerUsecase) DeleteAddress(ctx context.Context, userID, addressID string) error {
	utils.Info("Deleting address in usecase",
		zap.String("address_id", addressID))

	if err := u.customerRepo.DeleteAddress(ctx, userID, addressID); err != nil {
		return err
	}

	utils.Info("Address deleted successfully",
		zap.String("address_id", addressID))
	return nil
}

func (u *CustomerUsecase) PreviewCheckout(ctx context.Context, userID string) (*dto.CheckoutPreviewResponse, error) {
	utils.Debug("Previewing checkout in usecase", zap.String("user_id", userID))

	carts, err := u.customerRepo.GetCartItemsByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if len(carts) == 0 {
		return nil, errors.New("cart is empty")
	}

	response := &dto.CheckoutPreviewResponse{
		Items: make([]dto.CartItemResponse, 0),
	}

	for _, c := range carts {
		if c.Product == nil {
			continue
		}

		subTotal := c.Product.BasePrice * float64(c.Quantity)

		item := dto.CartItemResponse{
			CartID:      c.ID,
			VariantID:   c.ProductID,
			ProductName: c.Product.Name,
			Quantity:    c.Quantity,
			UnitPrice:   c.Product.BasePrice,
			SubTotal:    subTotal,
		}

		response.Items = append(response.Items, item)
		response.TotalItems += c.Quantity
		response.SubTotal += subTotal
	}

	response.ShippingCost = 15000
	response.DiscountAmount = 0
	response.FinalAmount = response.SubTotal + response.ShippingCost - response.DiscountAmount

	return response, nil
}

func (u *CustomerUsecase) CreateOrder(ctx context.Context, userID string, req dto.CreateOrderRequest) (*entity.Order, error) {
	utils.Info("Creating order checkout in usecase", zap.String("user_id", userID))

	preview, err := u.PreviewCheckout(ctx, userID)
	if err != nil {
		return nil, err
	}

	orderID := uuid.NewString()
	orderNumber := "ORD-" + time.Now().Format("20060102") + "-" + orderID[:6]

	var notesPtr *string
	if req.Notes != "" {
		notesPtr = &req.Notes
	}

	order := &entity.Order{
		BaseModel:       entity.BaseModel{ID: orderID},
		OrderNumber:     orderNumber,
		UserID:          userID,
		AddressID:       req.AddressID,
		Subtotal:        preview.SubTotal,
		ShippingCost:    preview.ShippingCost,
		DiscountAmount:  preview.DiscountAmount,
		FinalAmount:     preview.FinalAmount,
		Status:          "Created",
		PaymentMethodID: req.PaymentMethodID,
		PaymentStatus:   "Unpaid",
		Notes:           notesPtr,
	}

	var orderItems []*entity.OrderItem
	var cartIDs []string

	for _, item := range preview.Items {
		orderItem := &entity.OrderItem{
			ID:                  uuid.NewString(),
			OrderID:             orderID,
			ProductID:           item.VariantID,
			ProductNameSnapshot: item.ProductName,
			SKUSnapshot:         "N/A",
			Quantity:            item.Quantity,
			UnitPrice:           item.UnitPrice,
			Subtotal:            item.SubTotal,
		}
		orderItems = append(orderItems, orderItem)
		cartIDs = append(cartIDs, item.CartID)
	}

	if err := u.customerRepo.CreateOrderTransaction(ctx, order, orderItems, cartIDs); err != nil {
		utils.Error("Transaction failed to create order", zap.Error(err), zap.String("user_id", userID))
		return nil, err
	}

	return order, nil
}

func (u *CustomerUsecase) GetMyOrderHistory(ctx context.Context, userID string) ([]dto.OrderListResponse, error) {
	orders, err := u.customerRepo.GetCustomerOrders(ctx, userID)
	if err != nil {
		return nil, err
	}

	var res []dto.OrderListResponse
	for _, o := range orders {
		paymentMethod := "Unknown"
		if o.PaymentMethod != nil {
			paymentMethod = o.PaymentMethod.Name
		}

		res = append(res, dto.OrderListResponse{
			ID:            o.ID,
			OrderNumber:   o.OrderNumber,
			PaymentMethod: paymentMethod,
			FinalAmount:   o.FinalAmount,
			Status:        o.Status,
		})
	}

	if res == nil {
		res = make([]dto.OrderListResponse, 0)
	}
	return res, nil
}
