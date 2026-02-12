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

type CategoryUsecase struct {
	categoryRepo repository.CategoryRepoInterface
	config       *utils.Config
	// db           *gorm.DB
}

type CategoryUsecaseInterface interface {
	GetAllCategory(ctx context.Context, f dto.FilterRequest) (*dto.PaginationResponse, error)
	CreateCategory(ctx context.Context, req dto.CategoryCreateRequest) (*entity.Category, error)
	UpdateCategory(ctx context.Context, id string, req dto.CategoryUpdateRequest) (*entity.Category, error)
	DeleteCategory(ctx context.Context, id string) error
}

func NewCategoryUsecase(repo repository.CategoryRepoInterface, config *utils.Config) CategoryUsecaseInterface {
	return &CategoryUsecase{
		categoryRepo: repo,
		config:       config,
		// db: db,
	}
}

func (u *CategoryUsecase) GetAllCategory(ctx context.Context, f dto.FilterRequest) (*dto.PaginationResponse, error) {
	utils.Debug("Getting all category in usecase")

	if f.Page <= 0 {
		f.Page = 1
	}
	if f.Limit <= 0 {
		f.Limit = 10
	}

	categoryList, totalItems, err := u.categoryRepo.GetAllCategory(ctx, f)
	if err != nil {
		return nil, err
	}

	totalPages := (int(totalItems) + f.Limit - 1) / f.Limit

	response := &dto.PaginationResponse{
		Data:       categoryList,
		Page:       f.Page,
		Limit:      f.Limit,
		TotalItems: int(totalItems),
		TotalPages: totalPages,
	}

	return response, nil
}

func (u *CategoryUsecase) CreateCategory(ctx context.Context, req dto.CategoryCreateRequest) (*entity.Category, error) {
	utils.Info("Creating category in usecase",
		zap.String("name", req.Name))
	
	category := &entity.Category{
		ID: uuid.NewString(),
		Name: req.Name,
		Description: req.Description,
		IconURL: req.IconURL,
	}

	if err := u.categoryRepo.CreateCategory(ctx, category); err != nil {
		utils.Error("Failed to create category in repository", zap.Error(err))
		return nil, err
	}

	return category, nil
}

func (u *CategoryUsecase) UpdateCategory(ctx context.Context, id string, req dto.CategoryUpdateRequest) (*entity.Category, error) {
	utils.Info("Updating category in usecase",
		zap.String("category_id", id))

	existingCategory, err := u.categoryRepo.GetCategoryByID(ctx, id)
	if err != nil {
		return nil, err
	}

	updateData := make(map[string]interface{})

	if req.Name != "" {
		updateData["name"] = req.Name

		updateData["slug"] = utils.GenerateSlug(req.Name)
	}

	if req.Description != "" {
		updateData["description"] = req.Description
	}

	if req.IconURL != "" {
		updateData["icon_url"] = req.IconURL
	}

	if req.IsActive != nil {
		updateData["is_active"] = *req.IsActive
	}

	if len(updateData) == 0 {
		utils.Debug("No updates to perform", zap.String("category_id", id))
		return existingCategory, nil
	}

	if err := u.categoryRepo.UpdateCategory(ctx, id, updateData); err != nil {
		return nil, err
	}

	updatedCategory, err := u.categoryRepo.GetCategoryByID(ctx, id)
	if err != nil {
		utils.Warn("Category updated but failed to fetch detail", zap.Error(err))
		return nil, err
	}

	return updatedCategory, nil
}

func (u *CategoryUsecase) DeleteCategory(ctx context.Context, id string) error {
	utils.Info("Deleting category in usecase",
		zap.String("category_id", id))

	if err := u.categoryRepo.DeleteCategory(ctx, id); err != nil {
		return err
	}

	utils.Info("Category deleted successfully",
		zap.String("category_id", id))
	return nil
}