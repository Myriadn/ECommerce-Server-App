package usecase

import (
	"context"
	"errors"
	"math"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/repository"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"
)

type BannerUseCase struct {
	repo *repository.BannerRepository
}

func NewBannerUseCase(repo repository.Repository) *BannerUseCase {
	return &BannerUseCase{
		repo: repository.NewBannerRepository(repo),
	}
}

func (uc *BannerUseCase) Create(ctx context.Context, req *dto.CreateBannerRequest) (*dto.BannerResponse, error) {
	if req.Sequence == 0 {
		maxSeq, err := uc.repo.GetMaxSequence(ctx)
		if err != nil {
			utils.Warn("Failed to get max sequence, using 0", zap.Error(err))
			req.Sequence = 0
		} else {
			req.Sequence = maxSeq + 1
		}
	}

	banner := &entity.Banner{
		BaseModel: entity.BaseModel{
			ID:        uuid.New().String(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Title:    req.Title,
		Subtitle: req.Subtitle,
		ImageURL: req.ImageURL,
		Path:     req.Path,
		Sequence: req.Sequence,
		IsActive: req.IsActive,
	}

	if req.StartDate != nil {
		startDate, err := time.Parse(time.RFC3339, *req.StartDate)
		if err == nil {
			banner.StartDate = &startDate
		}
	}

	if req.EndDate != nil {
		endDate, err := time.Parse(time.RFC3339, *req.EndDate)
		if err == nil {
			banner.EndDate = &endDate
		}
	}

	if err := uc.repo.Create(ctx, banner); err != nil {
		utils.Error("Failed to create banner", zap.Error(err))
		return nil, errors.New("failed to create banner")
	}

	return mapBannerToDTO(banner), nil
}

func (uc *BannerUseCase) GetByID(ctx context.Context, id string) (*dto.BannerResponse, error) {
	banner, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("banner not found")
		}
		return nil, errors.New("failed to get banner")
	}

	return mapBannerToDTO(banner), nil
}

func (uc *BannerUseCase) GetAll(ctx context.Context, page, pageSize int, isActive *bool) (*dto.BannerListResponse, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	banners, total, err := uc.repo.FindAll(ctx, page, pageSize, isActive)
	if err != nil {
		utils.Error("Failed to get banners", zap.Error(err))
		return nil, errors.New("failed to get banners")
	}

	bannerResponses := make([]dto.BannerResponse, len(banners))
	for i, banner := range banners {
		bannerResponses[i] = *mapBannerToDTO(&banner)
	}

	totalPages := int(math.Ceil(float64(total) / float64(pageSize)))

	return &dto.BannerListResponse{
		Data: bannerResponses,
		Pagination: dto.PaginationMeta{
			Page:       page,
			PageSize:   pageSize,
			TotalItems: total,
			TotalPages: totalPages,
		},
	}, nil
}

func (uc *BannerUseCase) Update(ctx context.Context, id string, req *dto.UpdateBannerRequest) (*dto.BannerResponse, error) {
	banner, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("banner not found")
		}
		return nil, errors.New("failed to get banner")
	}

	if req.Title != "" {
		banner.Title = req.Title
	}
	if req.Subtitle != "" {
		banner.Subtitle = req.Subtitle
	}
	if req.ImageURL != "" {
		banner.ImageURL = req.ImageURL
	}
	if req.Path != "" {
		banner.Path = req.Path
	}
	if req.Sequence != nil {
		banner.Sequence = *req.Sequence
	}
	if req.IsActive != nil {
		banner.IsActive = *req.IsActive
	}

	if req.StartDate != nil {
		startDate, err := time.Parse(time.RFC3339, *req.StartDate)
		if err == nil {
			banner.StartDate = &startDate
		}
	}

	if req.EndDate != nil {
		endDate, err := time.Parse(time.RFC3339, *req.EndDate)
		if err == nil {
			banner.EndDate = &endDate
		}
	}

	banner.UpdatedAt = time.Now()

	if err := uc.repo.Update(ctx, banner); err != nil {
		utils.Error("Failed to update banner", zap.Error(err))
		return nil, errors.New("failed to update banner")
	}

	return mapBannerToDTO(banner), nil
}

func (uc *BannerUseCase) Delete(ctx context.Context, id string) error {
	banner, err := uc.repo.FindByID(ctx, id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("banner not found")
		}
		return errors.New("failed to get banner")
	}

	if err := uc.repo.Delete(ctx, banner.ID); err != nil {
		utils.Error("Failed to delete banner", zap.Error(err))
		return errors.New("failed to delete banner")
	}

	return nil
}

func (uc *BannerUseCase) GetActiveBanners(ctx context.Context) ([]dto.BannerResponse, error) {
	banners, err := uc.repo.FindActiveBanners(ctx)
	if err != nil {
		utils.Error("Failed to get active banners", zap.Error(err))
		return nil, errors.New("failed to get active banners")
	}

	responses := make([]dto.BannerResponse, len(banners))
	for i, banner := range banners {
		responses[i] = *mapBannerToDTO(&banner)
	}

	return responses, nil
}

func mapBannerToDTO(banner *entity.Banner) *dto.BannerResponse {
	return &dto.BannerResponse{
		ID:        banner.ID,
		Title:     banner.Title,
		Subtitle:  banner.Subtitle,
		ImageURL:  banner.ImageURL,
		Path:      banner.Path,
		Sequence:  banner.Sequence,
		IsActive:  banner.IsActive,
		StartDate: banner.StartDate,
		EndDate:   banner.EndDate,
		CreatedAt: banner.CreatedAt,
		UpdatedAt: banner.UpdatedAt,
	}
}
