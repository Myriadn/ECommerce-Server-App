package usecase

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net/smtp"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/repository"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type StaffUseCase struct {
	staffRepo repository.StaffManagementRepoInterface
	config    *utils.Config
	db        *gorm.DB
}

type StaffUseCaseInterface interface {
	CreateStaff(ctx context.Context, req dto.CreateStaffRequest) (*entity.User, error)
	UpdateStaff(ctx context.Context, id string, req dto.UpdateStaffRequest) (*entity.User, error)
	GetStaffDetail(ctx context.Context, id string) (*entity.User, error)
	DeleteStaff(ctx context.Context, id string) error
	GetAllStaff(ctx context.Context, filter dto.FilterRequest) (*dto.PaginationResponse, error)
}

func NewStaffUseCase(staffRepo repository.StaffManagementRepoInterface, config *utils.Config, db *gorm.DB) StaffUseCaseInterface {
	return &StaffUseCase{
		staffRepo: staffRepo,
		config:    config,
		db:        db,
	}
}

func (u *StaffUseCase) CreateStaff(ctx context.Context, req dto.CreateStaffRequest) (*entity.User, error) {
	utils.Info("Creating staff in usecase",
		zap.String("email", req.Email),
		zap.String("name", req.Name),
		zap.String("role_id", req.RoleID))

	existingStaff, err := u.staffRepo.GetStaffByEmail(ctx, req.Email)
	if err != nil {
		utils.Error("Failed to check existing staff email", zap.Error(err))
		return nil, err
	}

	// check is email already exists
	if existingStaff != nil {
		utils.Warn("Email already exists", zap.String("email", req.Email))
		return nil, errors.New("email already exists")
	}

	var role entity.Role
	if err := u.db.First(&role, "id = ?", req.RoleID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			utils.Warn("Role not found", zap.String("role_id", req.RoleID))
			return nil, errors.New("role not found")
		}
		utils.Error("Failed to fetch role", zap.Error(err))
		return nil, err
	}

	if role.Code != "ADM" && role.Code != "STF" {
		utils.Warn("Invalid role for staff creation", zap.String("role_code", role.Code))
		return nil, errors.New("role must be admin or staff")
	}

	randomPassword, err := generateRandomPassword(12)
	if err != nil {
		utils.Error("Failed to generate random password", zap.Error(err))
		return nil, errors.New("failed to generate password")
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(randomPassword), bcrypt.DefaultCost)
	if err != nil {
		utils.Error("Failed to hash password", zap.Error(err))
		return nil, errors.New("failed to hash password")
	}

	staff := &entity.User{
		RoleID:       req.RoleID,
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
		IsActive:     true,
		IsVerified:   false,
	}

	if err := u.staffRepo.CreateNewStaffManagement(ctx, staff); err != nil {
		utils.Error("Failed to create staff in repository", zap.Error(err))
		return nil, err
	}

	go func() {
		emailErr := u.sendPasswordEmail(staff.Email, staff.Name, randomPassword)
		if emailErr != nil {
			utils.Error("Failed to send password email",
				zap.String("email", staff.Email),
				zap.Error(emailErr))
		} else {
			utils.Info("Password email sent successfully",
				zap.String("email", staff.Email))
		}
	}()

	createdStaff, err := u.staffRepo.GetDetailStaffManagement(ctx, staff.ID)
	if err != nil {
		utils.Warn("Staff created but failed to fetch detail", zap.Error(err))
		return staff, nil
	}

	return createdStaff, nil
}

func (u *StaffUseCase) UpdateStaff(ctx context.Context, id string, req dto.UpdateStaffRequest) (*entity.User, error) {
	utils.Info("Updating staff in usecase",
		zap.String("staff_id", id))

	existingStaff, err := u.staffRepo.GetDetailStaffManagement(ctx, id)
	if err != nil {
		return nil, err
	}

	updateData := make(map[string]interface{})

	if req.Name != "" {
		updateData["name"] = req.Name
	}

	if req.Email != "" {
		if req.Email != existingStaff.Email {
			emailExists, err := u.staffRepo.GetStaffByEmail(ctx, req.Email)
			if err != nil {
				utils.Error("Failed to check email existence", zap.Error(err))
				return nil, err
			}
			if emailExists != nil {
				utils.Warn("Email already exists", zap.String("email", req.Email))
				return nil, errors.New("email already exists")
			}
			updateData["email"] = req.Email
		}
	}

	if req.RoleID != "" {
		var role entity.Role
		if err := u.db.First(&role, "id = ?", req.RoleID).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				utils.Warn("Role not found", zap.String("role_id", req.RoleID))
				return nil, errors.New("role not found")
			}
			utils.Error("Failed to fetch role", zap.Error(err))
			return nil, err
		}

		if role.Code != "ADM" && role.Code != "STF" {
			utils.Warn("Invalid role for staff", zap.String("role_code", role.Code))
			return nil, errors.New("role must be admin or staff")
		}

		updateData["role_id"] = req.RoleID
	}

	if req.IsActive != nil {
		updateData["is_active"] = *req.IsActive
	}

	if req.AvatarURL != "" {
		updateData["avatar_url"] = req.AvatarURL
	}

	if len(updateData) == 0 {
		utils.Debug("No updates to perform", zap.String("staff_id", id))
		return existingStaff, nil
	}

	if err := u.staffRepo.UpdateStaffManagement(ctx, id, updateData); err != nil {
		return nil, err
	}

	updatedStaff, err := u.staffRepo.GetDetailStaffManagement(ctx, id)
	if err != nil {
		utils.Warn("Staff updated but failed to fetch detail", zap.Error(err))
		return nil, err
	}

	return updatedStaff, nil
}

func (u *StaffUseCase) GetStaffDetail(ctx context.Context, id string) (*entity.User, error) {
	utils.Debug("Getting staff detail in usecase",
		zap.String("staff_id", id))

	staff, err := u.staffRepo.GetDetailStaffManagement(ctx, id)
	if err != nil {
		return nil, err
	}

	if staff.Role != nil && staff.Role.Code != "ADM" && staff.Role.Code != "STF" {
		utils.Warn("User is not staff or admin",
			zap.String("staff_id", id),
			zap.String("role", staff.Role.Code))
		return nil, errors.New("user is not staff or admin")
	}

	return staff, nil
}

func (u *StaffUseCase) DeleteStaff(ctx context.Context, id string) error {
	utils.Info("Deleting staff in usecase",
		zap.String("staff_id", id))

	if err := u.staffRepo.DeleteStaffManagement(ctx, id); err != nil {
		return err
	}

	utils.Info("Staff deleted successfully",
		zap.String("staff_id", id))
	return nil
}

func (u *StaffUseCase) GetAllStaff(ctx context.Context, filter dto.FilterRequest) (*dto.PaginationResponse, error) {
	utils.Debug("Getting all staff in usecase")

	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 {
		filter.Limit = 10
	}

	staffList, totalItems, err := u.staffRepo.GetAllStaffManagement(ctx, filter)
	if err != nil {
		return nil, err
	}

	totalPages := (int(totalItems) + filter.Limit - 1) / filter.Limit

	response := &dto.PaginationResponse{
		Data:       staffList,
		Page:       filter.Page,
		Limit:      filter.Limit,
		TotalItems: int(totalItems),
		TotalPages: totalPages,
	}

	return response, nil
}

func generateRandomPassword(length int) (string, error) {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%^&*"
	password := make([]byte, length)

	for i := range password {
		num, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}
		password[i] = charset[num.Int64()]
	}

	return string(password), nil
}

func (u *StaffUseCase) sendPasswordEmail(to, name, password string) error {
	smtpHost := u.config.SMTP.Host
	smtpPort := u.config.SMTP.Port
	smtpUser := u.config.SMTP.Username
	smtpPass := u.config.SMTP.Password
	fromEmail := u.config.SMTP.FromEmail
	fromName := u.config.SMTP.FromName

	if smtpHost == "" || smtpUser == "" || smtpPass == "" {
		return errors.New("SMTP configuration is incomplete")
	}

	subject := "Your Register Staff or Admin Account Password"
	body := fmt.Sprintf(`Hello %s,

Your account has been created successfully.

Email: %s
Password: %s

Please login and change your password immediately.

Best regards,
%s Team`, name, to, password, fromName)

	message := fmt.Sprintf("From: %s <%s>\r\n", fromName, fromEmail)
	message += fmt.Sprintf("To: %s\r\n", to)
	message += fmt.Sprintf("Subject: %s\r\n", subject)
	message += "MIME-Version: 1.0\r\n"
	message += "Content-Type: text/plain; charset=UTF-8\r\n"
	message += "\r\n"
	message += body

	auth := smtp.PlainAuth("", smtpUser, smtpPass, smtpHost)

	addr := fmt.Sprintf("%s:%d", smtpHost, smtpPort)
	err := smtp.SendMail(addr, auth, fromEmail, []string{to}, []byte(message))
	if err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}
