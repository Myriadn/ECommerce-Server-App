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

type ProductImageUsecase struct {
	productImageRepo repository.ProductImageRepoInterface
	config           *utils.Config
}

type ProductImageUsecaseInterface interface {
	GetAllProductImage(ctx context.Context, productId string) ([]dto.ProductImageResponse, error)
	CreateProductImage(ctx context.Context, productId string, req dto.ProductImageCreate) (*entity.ProductImage, error)
	DeleteProductImage(ctx context.Context, id string) error
}

func NewProductImageUsecase(repo repository.ProductImageRepoInterface, config *utils.Config) ProductImageUsecaseInterface {
	return &ProductImageUsecase{
		productImageRepo: repo,
		config:           config,
	}
}

func (u *ProductImageUsecase) GetAllProductImage(ctx context.Context, productId string) ([]dto.ProductImageResponse, error) {
	utils.Debug("Getting all product image in usecase")

	productImageList, err := u.productImageRepo.GetAllProductImage(ctx, productId)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.ProductImageResponse, 0)
	for _, image := range productImageList {
		item := dto.ProductImageResponse{
			ID:        image.ID,
			ProductID: image.ProductID,
			ImageURL:  image.ImageURL,
			AltText:   image.AltText,
			IsPrimary: image.IsPrimary,
		}

		responses = append(responses, item)
	}

	return responses, nil
}

func (u *ProductImageUsecase) CreateProductImage(ctx context.Context, productId string, req dto.ProductImageCreate) (*entity.ProductImage, error) {
	utils.Info("Creating product image in usecase",
		zap.String("image_url", req.ImageURL))

	productImage := &entity.ProductImage{
		ID:        uuid.NewString(),
		ProductID: productId,
		ImageURL:  req.ImageURL,
		AltText:   req.AltText,
		IsPrimary: req.IsPrimary,
	}

	if err := u.productImageRepo.CreateProductImage(ctx, productImage); err != nil {
		utils.Error("Failed to create product image in repository", zap.Error(err))
		return nil, err
	}

	return productImage, nil
}

func (u *ProductImageUsecase) DeleteProductImage(ctx context.Context, id string) error {
	utils.Info("Deleting product image in usecase",
		zap.String("product_image_id", id))

	if err := u.productImageRepo.DeleteProductImage(ctx, id); err != nil {
		return err
	}

	utils.Info("Product image deleted successfully",
		zap.String("product_image_id", id))
	return nil
}
