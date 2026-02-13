package repository

import (
	"context"

	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
)

type BannerRepository struct {
	repo Repository
}

func NewBannerRepository(repo Repository) *BannerRepository {
	return &BannerRepository{repo: repo}
}

func (r *BannerRepository) Create(ctx context.Context, banner *entity.Banner) error {
	return r.repo.DB.WithContext(ctx).Create(banner).Error
}

func (r *BannerRepository) FindByID(ctx context.Context, id string) (*entity.Banner, error) {
	var banner entity.Banner
	err := r.repo.DB.WithContext(ctx).Where("id = ?", id).First(&banner).Error
	return &banner, err
}

func (r *BannerRepository) FindAll(ctx context.Context, page, pageSize int, isActive *bool) ([]entity.Banner, int64, error) {
	var banners []entity.Banner
	var total int64

	query := r.repo.DB.WithContext(ctx).Model(&entity.Banner{})

	if isActive != nil {
		query = query.Where("is_active = ?", *isActive)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * pageSize
	err := query.Order("sequence ASC, created_at DESC").
		Offset(offset).
		Limit(pageSize).
		Find(&banners).Error

	return banners, total, err
}

func (r *BannerRepository) Update(ctx context.Context, banner *entity.Banner) error {
	return r.repo.DB.WithContext(ctx).Save(banner).Error
}

func (r *BannerRepository) Delete(ctx context.Context, id string) error {
	return r.repo.DB.WithContext(ctx).Delete(&entity.Banner{}, "id = ?", id).Error
}

func (r *BannerRepository) FindActiveBanners(ctx context.Context) ([]entity.Banner, error) {
	var banners []entity.Banner
	err := r.repo.DB.WithContext(ctx).
		Where("is_active = ? AND (start_date IS NULL OR start_date <= NOW()) AND (end_date IS NULL OR end_date >= NOW())", true).
		Order("sequence ASC").
		Find(&banners).Error
	return banners, err
}

func (r *BannerRepository) GetMaxSequence(ctx context.Context) (int, error) {
	var maxSeq int
	err := r.repo.DB.WithContext(ctx).
		Model(&entity.Banner{}).
		Select("COALESCE(MAX(sequence), -1)").
		Scan(&maxSeq).Error
	return maxSeq, err
}
