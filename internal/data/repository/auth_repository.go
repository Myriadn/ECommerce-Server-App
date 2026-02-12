package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
	"project-app-ecommerce-golang-tim-ubuntu/pkg/utils"

	"go.uber.org/zap"
)

type AuthRepository struct {
	repo Repository
}

func NewAuthRepository(repo Repository) *AuthRepository {
	return &AuthRepository{repo: repo}
}

func (r *AuthRepository) FindRoleByCode(code string) (*entity.Role, error) {
	var role entity.Role
	err := r.repo.DB.Where("code = ?", code).First(&role).Error
	return &role, err
}

func (r *AuthRepository) CreateUser(user *entity.User) error {
	return r.repo.DB.Create(user).Error
}

func (r *AuthRepository) FindUserByEmail(email string) (*entity.User, error) {
	var user entity.User
	err := r.repo.DB.Preload("Role").Where("email = ?", email).First(&user).Error
	return &user, err
}

func (r *AuthRepository) FindUserByID(userID string) (*entity.User, error) {
	var user entity.User
	err := r.repo.DB.Preload("Role").Where("id = ?", userID).First(&user).Error
	return &user, err
}

func (r *AuthRepository) UpdateLastLogin(userID string) error {
	return r.repo.DB.Model(&entity.User{}).
		Where("id = ?", userID).
		Update("last_login_at", time.Now()).Error
}

func (r *AuthRepository) CreateSession(ctx context.Context, session *entity.Session) error {
	if err := r.repo.DB.WithContext(ctx).Create(session).Error; err != nil {
		return err
	}

	sessionJSON, err := json.Marshal(session)
	if err != nil {
		utils.Warn("Failed to marshal session for Redis", zap.Error(err))
		return nil
	}

	key := "session:" + session.TokenHash
	ttl := time.Until(session.ExpiresAt)

	if err := r.repo.SessionDB.Set(ctx, key, sessionJSON, ttl).Err(); err != nil {
		utils.Warn("Failed to store session in Redis", zap.Error(err))
	}

	return nil
}

func (r *AuthRepository) FindSessionByToken(ctx context.Context, tokenHash string) (*entity.Session, error) {
	key := "session:" + tokenHash

	val, err := r.repo.SessionDB.Get(ctx, key).Result()
	if err == nil {
		var session entity.Session
		if json.Unmarshal([]byte(val), &session) == nil {
			return &session, nil
		}
	}

	var session entity.Session
	err = r.repo.DB.WithContext(ctx).
		Where("token_hash = ? AND is_active = ? AND expires_at > ?", tokenHash, true, time.Now()).
		First(&session).Error

	if err == nil {
		sessionJSON, _ := json.Marshal(session)
		ttl := time.Until(session.ExpiresAt)
		if ttl > 0 {
			r.repo.SessionDB.Set(ctx, key, sessionJSON, ttl)
		}
	}

	return &session, err
}

func (r *AuthRepository) InvalidateSession(ctx context.Context, tokenHash string) error {
	key := "session:" + tokenHash
	if err := r.repo.SessionDB.Del(ctx, key).Err(); err != nil {
		utils.Warn("Failed to delete session from Redis", zap.Error(err))
	}

	return r.repo.DB.WithContext(ctx).
		Model(&entity.Session{}).
		Where("token_hash = ?", tokenHash).
		Update("is_active", false).Error
}

func (r *AuthRepository) InvalidateAllUserSessions(ctx context.Context, userID string) error {
	var sessions []entity.Session
	if err := r.repo.DB.WithContext(ctx).
		Where("user_id = ? AND is_active = ?", userID, true).
		Find(&sessions).Error; err != nil {
		return err
	}

	for _, session := range sessions {
		key := "session:" + session.TokenHash
		if err := r.repo.SessionDB.Del(ctx, key).Err(); err != nil {
			utils.Warn("Failed to delete session from Redis", zap.String("key", key), zap.Error(err))
		}
	}

	return r.repo.DB.WithContext(ctx).
		Model(&entity.Session{}).
		Where("user_id = ?", userID).
		Update("is_active", false).Error
}

func (r *AuthRepository) CreatePasswordResetToken(token *entity.PasswordResetToken) error {
	return r.repo.DB.Create(token).Error
}

func (r *AuthRepository) FindPasswordResetToken(tokenHash string) (*entity.PasswordResetToken, error) {
	var token entity.PasswordResetToken
	err := r.repo.DB.Preload("User.Role").
		Where("token_hash = ? AND is_used = ? AND expires_at > ?", tokenHash, false, time.Now()).
		First(&token).Error
	return &token, err
}

func (r *AuthRepository) MarkTokenAsUsed(tokenID string) error {
	return r.repo.DB.Model(&entity.PasswordResetToken{}).
		Where("id = ?", tokenID).
		Update("is_used", true).Error
}

func (r *AuthRepository) UpdatePassword(userID, newPasswordHash string) error {
	return r.repo.DB.Model(&entity.User{}).
		Where("id = ?", userID).
		Update("password_hash", newPasswordHash).Error
}

func (r *AuthRepository) BlacklistToken(ctx context.Context, token string, expiration time.Duration) error {
	key := "blacklist:" + HashToken(token)
	return r.repo.RedisClient.Set(ctx, key, "1", expiration).Err()
}

func (r *AuthRepository) IsTokenBlacklisted(ctx context.Context, token string) bool {
	key := "blacklist:" + HashToken(token)
	_, err := r.repo.RedisClient.Get(ctx, key).Result()
	return err == nil
}

func HashToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
