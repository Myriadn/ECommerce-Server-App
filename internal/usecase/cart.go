package usecase

import (
	"context"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/repository"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type CartUsecase struct {
	cartRepo repository.CartRepoInterface
	config   *utils.Config
}

type CartUsecaseInterface interface {
	GetAllCart(ctx context.Context, userId string) ([]dto.CartResponse, error)
	CreateCart(ctx context.Context, userId string, req dto.CartCreateRequest) (*entity.Cart, error)
	UpdateCart(ctx context.Context, id string, userId string, req dto.CartUpdateRequest) (*entity.Cart, error)
	DeleteCart(ctx context.Context, id string, userId string) error
}

func NewCartUsecase(repo repository.CartRepoInterface, config *utils.Config) CartUsecaseInterface {
	return &CartUsecase{
		cartRepo: repo,
		config:   config,
	}
}

func (u *CartUsecase) GetAllCart(ctx context.Context, userId string) ([]dto.CartResponse, error) {
	utils.Debug("Getting all cart in usecase", zap.String("user_id", userId))

	cartList, err := u.cartRepo.GetAllCart(ctx, userId)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.CartResponse, 0)
	for _, c := range cartList {
		item := dto.CartResponse{
			ID:        c.ID,
			UserID:    userId,
			ProductID: c.ProductID,
			Quantity:  c.Quantity,
		}
		responses = append(responses, item)
	}
	return responses, nil
}

func (u *CartUsecase) CreateCart(ctx context.Context, userId string, req dto.CartCreateRequest) (*entity.Cart, error) {
	utils.Info("Creating cart in usecase", zap.String("user_id", userId))

	cart := &entity.Cart{
		BaseModel: entity.BaseModel{ID: uuid.NewString()},
		UserID:    userId,
		ProductID: req.ProductID,
		Quantity:  req.Quantity,
	}

	if err := u.cartRepo.CreateCart(ctx, cart); err != nil {
		return nil, err
	}
	return cart, nil
}

func (u *CartUsecase) UpdateCart(ctx context.Context, id string, userId string, req dto.CartUpdateRequest) (*entity.Cart, error) {
	utils.Info("Updating cart in usecase", zap.String("cart_id", id))

	updateData := make(map[string]interface{})
	if req.Quantity != nil {
		updateData["quantity"] = *req.Quantity
	}

	if err := u.cartRepo.UpdateCart(ctx, id, userId, updateData); err != nil {
		return nil, err
	}

	updatedCart, err := u.cartRepo.GetCartByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return updatedCart, nil
}

func (u *CartUsecase) DeleteCart(ctx context.Context, id string, userId string) error {
	utils.Info("Deleting cart in usecase", zap.String("cart_id", id))
	return u.cartRepo.DeleteCart(ctx, id, userId)
}