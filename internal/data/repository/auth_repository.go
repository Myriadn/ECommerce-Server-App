package repository

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"

	"project-app-ecommerce-golang-tim-ubuntu/internal/data/entity"
)

type AuthRepository struct {
	repo Repository
}

func NewAuthRepository(repo Repository) *AuthRepository {
	return &AuthRepository{repo: repo}
}

func (r *AuthRepository) GetDB() interface{} {
	return r.repo.DB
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
	now := time.Now()
	return r.repo.DB.Model(&entity.User{}).Where("id = ?", userID).Update("last_login_at", now).Error
}

func (r *AuthRepository) CreateSession(session *entity.Session) error {
	if err := r.repo.DB.Create(session).Error; err != nil {
		return err
	}

	ctx := context.Background()
	sessionJSON, _ := json.Marshal(session)
	key := "session:" + session.TokenHash

	return r.repo.SessionDB.Set(ctx, key, sessionJSON, time.Until(session.ExpiresAt)).Err()
}

func (r *AuthRepository) FindSessionByToken(tokenHash string) (*entity.Session, error) {
	ctx := context.Background()
	key := "session:" + tokenHash

	val, err := r.repo.SessionDB.Get(ctx, key).Result()
	if err == nil {
		var session entity.Session
		if json.Unmarshal([]byte(val), &session) == nil {
			return &session, nil
		}
	}

	var session entity.Session
	err = r.repo.DB.Where("token_hash = ? AND is_active = ? AND expires_at > ?",
		tokenHash, true, time.Now()).First(&session).Error

	if err == nil {
		sessionJSON, _ := json.Marshal(session)
		r.repo.SessionDB.Set(ctx, key, sessionJSON, time.Until(session.ExpiresAt))
	}

	return &session, err
}

func (r *AuthRepository) InvalidateSession(tokenHash string) error {
	ctx := context.Background()
	key := "session:" + tokenHash
	r.repo.SessionDB.Del(ctx, key)

	return r.repo.DB.Model(&entity.Session{}).
		Where("token_hash = ?", tokenHash).
		Update("is_active", false).Error
}

func (r *AuthRepository) InvalidateAllUserSessions(userID string) error {
	ctx := context.Background()

	var sessions []entity.Session
	r.repo.DB.Where("user_id = ? AND is_active = ?", userID, true).Find(&sessions)

	for _, session := range sessions {
		key := "session:" + session.TokenHash
		r.repo.SessionDB.Del(ctx, key)
	}

	return r.repo.DB.Model(&entity.Session{}).
		Where("user_id = ?", userID).
		Update("is_active", false).Error
}

func (r *AuthRepository) CreatePasswordResetToken(token *entity.PasswordResetToken) error {
	return r.repo.DB.Create(token).Error
}

func (r *AuthRepository) FindPasswordResetToken(tokenHash string) (*entity.PasswordResetToken, error) {
	var token entity.PasswordResetToken
	err := r.repo.DB.Preload("User").
		Where("token_hash = ? AND is_used = ? AND expires_at > ?",
			tokenHash, false, time.Now()).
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
