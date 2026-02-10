package dto

type AuthResponse struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	User         *UserData `json:"user"`
}

type UserData struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	AvatarURL  string    `json:"avatar_url,omitempty"`
	IsVerified bool      `json:"is_verified"`
	Role       *RoleData `json:"role"`
}

type RoleData struct {
	ID   string `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}
