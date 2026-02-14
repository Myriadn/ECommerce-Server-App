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
	GetAllCart(ctx context.Context) ([]dto.CartResponse, error)
	CreateCart(ctx context.Context, userId string, req dto.CartCreateRequest) (*entity.Cart, error)
	UpdateCart(ctx context.Context, id string, req dto.CartUpdateRequest) (*entity.Cart, error)
	DeleteCart(ctx context.Context, id string) error
}

func NewCartUsecase(repo repository.CartRepoInterface, config *utils.Config) CartUsecaseInterface {
	return &CartUsecase{
		cartRepo: repo,
		config:   config,
	}
}

func (u *CartUsecase) GetAllCart(ctx context.Context) ([]dto.CartResponse, error) {
	utils.Debug("Getting all cart in usecase")

	cartList, err := u.cartRepo.GetAllCart(ctx)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.CartResponse, 0)
	for _, c := range cartList {
		item := dto.CartResponse{
			ID:        c.ID,
			UserID:    c.UserID,
			ProductID: c.ProductID,
			Quantity:  c.Quantity,
		}

		responses = append(responses, item)
	}

	return responses, nil
}

func (u *CartUsecase) CreateCart(ctx context.Context, userId string, req dto.CartCreateRequest) (*entity.Cart, error) {
	utils.Info("Creating cart in usecase",
		zap.String("product_id", req.ProductID))

	cartID := uuid.NewString()

	cart := &entity.Cart{
		BaseModel: entity.BaseModel{
			ID: cartID,
		},
		UserID:    userId,
		ProductID: req.ProductID,
		Quantity:  req.Quantity,
	}

	if err := u.cartRepo.CreateCart(ctx, cart); err != nil {
		utils.Error("Failed to create cart in repository", zap.Error(err))
		return nil, err
	}

	return cart, nil
}

func (u *CartUsecase) UpdateCart(ctx context.Context, id string, req dto.CartUpdateRequest) (*entity.Cart, error) {
	utils.Info("Updating cart in usecase",
		zap.String("cart_id", id))

	existingCart, err := u.cartRepo.GetCartByID(ctx, id)
	if err != nil {
		return nil, err
	}

	updateData := make(map[string]interface{})

	if req.Quantity != nil {
		updateData["quantity"] = req.Quantity
	}

	if len(updateData) == 0 {
		utils.Debug("No updates to perform", zap.String("cart_id", id))
		return existingCart, nil
	}

	if err := u.cartRepo.UpdateCart(ctx, id, updateData); err != nil {
		return nil, err
	}

	updatedCart, err := u.cartRepo.GetCartByID(ctx, id)
	if err != nil {
		utils.Warn("Cart updated but failed to fetch detail", zap.Error(err))
		return nil, err
	}

	return updatedCart, nil
}

func (u *CartUsecase) DeleteCart(ctx context.Context, id string) error {
	utils.Info("Deleting cart in usecase",
		zap.String("cart_id", id))

	if err := u.cartRepo.DeleteCart(ctx, id); err != nil {
		return err
	}

	utils.Info("Cart deleted successfully",
		zap.String("cart_id", id))
	return nil
}
