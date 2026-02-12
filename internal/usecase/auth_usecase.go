package usecase

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"

	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
	"project-app-ecommerce-golang-tim-ubuntu/internal/data/repository"
	"project-app-ecommerce-golang-tim-ubuntu/internal/dto"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"
)

type AuthUseCase struct {
	repo   *repository.AuthRepository
	config *utils.Config
}

func NewAuthUseCase(repo repository.Repository, config *utils.Config) *AuthUseCase {
	return &AuthUseCase{
		repo:   repository.NewAuthRepository(repo),
		config: config,
	}
}

func (uc *AuthUseCase) Register(ctx context.Context, req *dto.RegisterRequest) (*dto.AuthResponse, error) {
	existingUser, err := uc.repo.FindUserByEmail(req.Email)
	if err == nil && existingUser.ID != "" {
		return nil, errors.New("email already registered")
	}

	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		utils.Error("Failed to hash password", zap.Error(err))
		return nil, errors.New("failed to process password")
	}

	customerRole, err := uc.repo.FindRoleByCode("CUST")
	if err != nil {
		return nil, errors.New("customer role not found")
	}

	user := &entity.User{
		BaseModel: entity.BaseModel{
			ID:        uuid.New().String(),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		RoleID:       customerRole.ID,
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: hashedPassword,
		IsActive:     true,
		IsVerified:   false,
	}

	if err := uc.repo.CreateUser(user); err != nil {
		utils.Error("Failed to create user", zap.Error(err))
		return nil, errors.New("failed to create user")
	}

	user.Role = customerRole

	// accessToken, err := utils.GenerateAccessToken(user.ID, user.Email, user.RoleID, uc.config)
	accessToken, err := utils.GenerateAccessToken(user.ID, user.Email, user.Role.Code, uc.config)
	if err != nil {
		return nil, errors.New("failed to generate access token")
	}

	refreshToken, err := utils.GenerateRefreshToken(user.ID, uc.config)
	if err != nil {
		return nil, errors.New("failed to generate refresh token")
	}

	ipAddress := ""
	if ip := ctx.Value("ip"); ip != nil {
		ipAddress = ip.(string)
	}

	tokenHash := repository.HashToken(refreshToken)
	session := &entity.Session{
		ID:             uuid.New().String(),
		UserID:         user.ID,
		TokenHash:      tokenHash,
		IPAddress:      ipAddress,
		IsActive:       true,
		ExpiresAt:      time.Now().Add(uc.config.JWT.RefreshTokenExpire),
		LastActivityAt: time.Now(),
		CreatedAt:      time.Now(),
	}

	if err := uc.repo.CreateSession(session); err != nil {
		utils.Error("Failed to create session", zap.Error(err))
	}

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         mapUserToDTO(user),
	}, nil
}

func (uc *AuthUseCase) Login(ctx context.Context, req *dto.LoginRequest) (*dto.AuthResponse, error) {
	user, err := uc.repo.FindUserByEmail(req.Email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("invalid email or password")
		}
		return nil, errors.New("failed to find user")
	}

	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	if !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		return nil, errors.New("invalid email or password")
	}

	// accessToken, err := utils.GenerateAccessToken(user.ID, user.Email, user.RoleID, uc.config)
	accessToken, err := utils.GenerateAccessToken(user.ID, user.Email, user.Role.Code, uc.config)
	if err != nil {
		return nil, errors.New("failed to generate access token")
	}

	refreshToken, err := utils.GenerateRefreshToken(user.ID, uc.config)
	if err != nil {
		return nil, errors.New("failed to generate refresh token")
	}

	ipAddress := ""
	if ip := ctx.Value("ip"); ip != nil {
		ipAddress = ip.(string)
	}

	tokenHash := repository.HashToken(refreshToken)
	session := &entity.Session{
		ID:             uuid.New().String(),
		UserID:         user.ID,
		TokenHash:      tokenHash,
		IPAddress:      ipAddress,
		IsActive:       true,
		ExpiresAt:      time.Now().Add(uc.config.JWT.RefreshTokenExpire),
		LastActivityAt: time.Now(),
		CreatedAt:      time.Now(),
	}

	if err := uc.repo.CreateSession(session); err != nil {
		utils.Error("Failed to create session", zap.Error(err))
	}

	if err := uc.repo.UpdateLastLogin(user.ID); err != nil {
		utils.Warn("Failed to update last login", zap.Error(err))
	}

	return &dto.AuthResponse{
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		User:         mapUserToDTO(user),
	}, nil
}

func (uc *AuthUseCase) Logout(ctx context.Context, refreshToken string) error {
	tokenHash := repository.HashToken(refreshToken)

	if err := uc.repo.InvalidateSession(tokenHash); err != nil {
		return err
	}

	if err := uc.repo.BlacklistToken(ctx, refreshToken, uc.config.JWT.RefreshTokenExpire); err != nil {
		utils.Warn("Failed to blacklist token", zap.Error(err))
	}

	return nil
}

func (uc *AuthUseCase) LogoutAllSessions(ctx context.Context, userID string) error {
	return uc.repo.InvalidateAllUserSessions(userID)
}

func (uc *AuthUseCase) RefreshToken(ctx context.Context, refreshToken string) (*dto.AuthResponse, error) {
	tokenHash := repository.HashToken(refreshToken)

	session, err := uc.repo.FindSessionByToken(tokenHash)
	if err != nil {
		return nil, errors.New("invalid or expired refresh token")
	}

	user, err := uc.repo.FindUserByID(session.UserID)
	if err != nil {
		return nil, errors.New("user not found")
	}

	if !user.IsActive {
		return nil, errors.New("account is deactivated")
	}

	// newAccessToken, err := utils.GenerateAccessToken(user.ID, user.Email, user.RoleID, uc.config)
	newAccessToken, err := utils.GenerateAccessToken(user.ID, user.Email, user.Role.Code, uc.config)
	if err != nil {
		return nil, errors.New("failed to generate access token")
	}

	return &dto.AuthResponse{
		AccessToken:  newAccessToken,
		RefreshToken: refreshToken,
		User:         mapUserToDTO(user),
	}, nil
}

func (uc *AuthUseCase) ForgotPassword(ctx context.Context, req *dto.ForgotPasswordRequest) error {
	user, err := uc.repo.FindUserByEmail(req.Email)
	if err != nil {
		return nil
	}

	token := uuid.New().String()
	tokenHash := repository.HashToken(token)

	resetToken := &entity.PasswordResetToken{
		ID:        uuid.New().String(),
		UserID:    user.ID,
		TokenHash: tokenHash,
		ExpiresAt: time.Now().Add(1 * time.Hour),
		IsUsed:    false,
		CreatedAt: time.Now(),
	}

	if err := uc.repo.CreatePasswordResetToken(resetToken); err != nil {
		return errors.New("failed to create reset token")
	}

	if uc.config.App.Env == "development" {
		utils.Info("Password reset token created (Development Mode)",
			zap.String("email", user.Email),
			zap.String("token", token),
			zap.String("note", "Copy this token to test reset password"))
	} else {
		emailService := utils.NewEmailService(uc.config)
		go func() {
			if err := emailService.SendPasswordResetEmail(user.Email, token); err != nil {
				utils.Error("Failed to send reset email", zap.String("email", user.Email), zap.Error(err))
			}
		}()

		utils.Info("Password reset email sent", zap.String("email", user.Email))
	}

	return nil
}

func (uc *AuthUseCase) ResetPassword(ctx context.Context, req *dto.ResetPasswordRequest) error {
	tokenHash := repository.HashToken(req.Token)

	resetToken, err := uc.repo.FindPasswordResetToken(tokenHash)
	if err != nil {
		return errors.New("invalid or expired reset token")
	}

	hashedPassword, err := utils.HashPassword(req.NewPassword)
	if err != nil {
		return errors.New("failed to process password")
	}

	if err := uc.repo.UpdatePassword(resetToken.UserID, hashedPassword); err != nil {
		return errors.New("failed to update password")
	}

	if err := uc.repo.MarkTokenAsUsed(resetToken.ID); err != nil {
		utils.Warn("Failed to mark token as used", zap.Error(err))
	}

	if err := uc.repo.InvalidateAllUserSessions(resetToken.UserID); err != nil {
		utils.Warn("Failed to invalidate sessions", zap.Error(err))
	}

	return nil
}

func (uc *AuthUseCase) CheckEmail(ctx context.Context, email string) (bool, error) {
	_, err := uc.repo.FindUserByEmail(email)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

func mapUserToDTO(user *entity.User) *dto.UserData {
	userData := &dto.UserData{
		ID:         user.ID,
		Name:       user.Name,
		Email:      user.Email,
		AvatarURL:  user.AvatarURL,
		IsVerified: user.IsVerified,
	}

	if user.Role != nil {
		userData.Role = &dto.RoleData{
			ID:   user.Role.ID,
			Code: user.Role.Code,
			Name: user.Role.Name,
		}
	}

	return userData
}
