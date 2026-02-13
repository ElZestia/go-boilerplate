package http

import (
	"time"

	"github.com/pengepulls/celestci-marshall/internal/auth/domain"
)

// ToAuthResponse converts application.AuthResponse to DTO AuthResponse
func ToAuthResponse(authResp *domain.AuthResponse) *AuthResponse {
	return &AuthResponse{
		User: UserResponse{
			ID:        authResp.UserID,
			Email:     authResp.Email,
			Name:      authResp.Name,
			Username:  authResp.Username,
			AvatarURL: authResp.AvatarURL,
		},
		AccessToken:      authResp.AccessToken,
		ExpiresAt:        authResp.AccessTokenExpiry.Format(time.RFC3339),
		RefreshToken:     authResp.RefreshToken,
		RefreshExpiresAt: authResp.RefreshTokenExpiry.Format(time.RFC3339),
	}
}
