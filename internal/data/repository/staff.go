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

type StaffManagementRepo struct {
	db *gorm.DB
}

type StaffManagementRepoInterface interface {
	CreateNewStaffManagement(ctx context.Context, user *entity.User) error
	UpdateStaffManagement(ctx context.Context, id string, data map[string]interface{}) error
	GetDetailStaffManagement(ctx context.Context, id string) (*entity.User, error)
	DeleteStaffManagement(ctx context.Context, id string) error
	GetAllStaffManagement(ctx context.Context, f dto.FilterRequest) ([]*entity.User, int64, error)
	GetStaffByEmail(ctx context.Context, email string) (*entity.User, error)
}

func NewStaffManagementRepo(db *gorm.DB) StaffManagementRepoInterface {
	return &StaffManagementRepo{
		db: db,
	}
}

func (s *StaffManagementRepo) CreateNewStaffManagement(ctx context.Context, user *entity.User) error {
	utils.Info("Creating new staff",
		zap.String("email", user.Email),
		zap.String("name", user.Name),
		zap.String("role_id", user.RoleID))

	result := s.db.WithContext(ctx).Create(user)
	if result.Error != nil {
		utils.Error("Failed to create staff",
			zap.String("email", user.Email),
			zap.Error(result.Error))
		return result.Error
	}

	utils.Info("Staff created successfully",
		zap.String("staff_id", user.ID),
		zap.String("email", user.Email))
	return nil
}

func (s *StaffManagementRepo) UpdateStaffManagement(ctx context.Context, id string, data map[string]interface{}) error {
	utils.Info("Updating staff",
		zap.String("staff_id", id),
		zap.Any("updates", data))

	result := s.db.WithContext(ctx).Model(&entity.User{}).Where("id = ?", id).Updates(data)
	if result.Error != nil {
		utils.Error("Failed to update staff",
			zap.String("staff_id", id),
			zap.Error(result.Error))
		return result.Error
	}
	if result.RowsAffected == 0 {
		utils.Warn("Staff not found for update",
			zap.String("staff_id", id))
		return errors.New("staff not found")
	}

	utils.Info("Staff updated successfully",
		zap.String("staff_id", id),
		zap.Int64("rows_affected", result.RowsAffected))
	return nil
}

func (s *StaffManagementRepo) GetDetailStaffManagement(ctx context.Context, id string) (*entity.User, error) {
	utils.Debug("Fetching staff detail",
		zap.String("staff_id", id))

	var user entity.User
	result := s.db.WithContext(ctx).Preload("Role").First(&user, "id = ?", id)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			utils.Warn("Staff not found",
				zap.String("staff_id", id))
			return nil, errors.New("staff not found")
		}
		utils.Error("Failed to fetch staff detail",
			zap.String("staff_id", id),
			zap.Error(result.Error))
		return nil, result.Error
	}

	utils.Debug("Staff detail fetched successfully",
		zap.String("staff_id", id),
		zap.String("email", user.Email))
	return &user, nil
}

func (s *StaffManagementRepo) DeleteStaffManagement(ctx context.Context, id string) error {
	utils.Info("Deleting staff",
		zap.String("staff_id", id))

	result := s.db.WithContext(ctx).Delete(&entity.User{}, "id = ?", id)
	if result.Error != nil {
		utils.Error("Failed to delete staff",
			zap.String("staff_id", id),
			zap.Error(result.Error))
		return result.Error
	}
	if result.RowsAffected == 0 {
		utils.Warn("Staff not found for deletion",
			zap.String("staff_id", id))
		return errors.New("staff not found")
	}

	utils.Info("Staff deleted successfully",
		zap.String("staff_id", id))
	return nil
}

func (s *StaffManagementRepo) GetAllStaffManagement(ctx context.Context, f dto.FilterRequest) ([]*entity.User, int64, error) {
	utils.Debug("Fetching staff list",
		zap.Int("page", f.Page),
		zap.Int("limit", f.Limit),
		zap.String("sort_by", f.SortBy),
		zap.String("search", f.Search),
		zap.String("status", f.Status),
		zap.String("role", f.Value))

	var users []*entity.User
	var totalItems int64

	query := s.db.WithContext(ctx).Model(&entity.User{})

	// Filter by role if specified (only staff/admin roles)
	if f.Value != "" {
		// Map common role names to actual database values
		roleName := f.Value
		if f.Value == "admin" {
			roleName = "Administrator"
		} else if f.Value == "staff" {
			roleName = "Staff"
		}
		query = query.Joins("JOIN roles ON roles.id = users.role_id").
			Where("roles.name = ?", roleName)
	} else {
		// Default: only show staff and admin users
		query = query.Joins("JOIN roles ON roles.id = users.role_id").
			Where("roles.name IN ?", []string{"Administrator", "Staff"})
	}

	// Search by name or email
	if f.Search != "" {
		searchPattern := "%" + f.Search + "%"
		query = query.Where("users.name ILIKE ? OR users.email ILIKE ?", searchPattern, searchPattern)
	}

	// Filter by status (is_active)
	if f.Status != "" {
		if f.Status == "active" {
			query = query.Where("users.is_active = ?", true)
		} else if f.Status == "inactive" {
			query = query.Where("users.is_active = ?", false)
		}
	}

	if err := query.Count(&totalItems).Error; err != nil {
		utils.Error("Failed to count staff",
			zap.Error(err))
		return nil, 0, err
	}

	// Sorting
	switch f.SortBy {
	case "name_asc":
		query = query.Order("users.name ASC")
	case "name_desc":
		query = query.Order("users.name DESC")
	case "email_asc":
		query = query.Order("users.email ASC")
	case "email_desc":
		query = query.Order("users.email DESC")
	case "created_at_asc":
		query = query.Order("users.created_at ASC")
	case "created_at_desc":
		query = query.Order("users.created_at DESC")
	case "last_login_asc":
		query = query.Order("users.last_login_at ASC NULLS LAST")
	case "last_login_desc":
		query = query.Order("users.last_login_at DESC NULLS LAST")
	default:
		query = query.Order("users.created_at DESC")
	}

	// Pagination
	if f.Limit <= 0 {
		f.Limit = 10
	}
	if f.Page <= 0 {
		f.Page = 1
	}
	offset := (f.Page - 1) * f.Limit

	result := query.Preload("Role").
		Limit(f.Limit).
		Offset(offset).
		Find(&users)

	if result.Error != nil {
		utils.Error("Failed to fetch staff list",
			zap.Error(result.Error))
		return nil, 0, result.Error
	}

	utils.Info("Staff list fetched successfully",
		zap.Int("count", len(users)),
		zap.Int64("total_items", totalItems),
		zap.Int("page", f.Page),
		zap.Int("limit", f.Limit))

	return users, totalItems, nil
}

func (s *StaffManagementRepo) GetStaffByEmail(ctx context.Context, email string) (*entity.User, error) {
	utils.Debug("Fetching staff by email",
		zap.String("email", email))

	var user entity.User
	result := s.db.WithContext(ctx).Preload("Role").Where("email = ?", email).First(&user)
	if result.Error != nil {
		if errors.Is(result.Error, gorm.ErrRecordNotFound) {
			utils.Debug("Staff not found by email",
				zap.String("email", email))
			return nil, nil
		}
		utils.Error("Failed to fetch staff by email",
			zap.String("email", email),
			zap.Error(result.Error))
		return nil, result.Error
	}

	utils.Debug("Staff found by email",
		zap.String("email", email),
		zap.String("staff_id", user.ID))
	return &user, nil
}
