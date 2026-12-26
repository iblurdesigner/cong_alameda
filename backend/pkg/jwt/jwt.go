package jwt

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	ErrInvalidToken      = errors.New("token inválido")
	ErrExpiredToken      = errors.New("token expirado")
	ErrInvalidPurpose    = errors.New("propósito del token inválido")
	ErrMissingPurpose    = errors.New("token sin propósito")
)

const (
	AccessTokenPurpose = "access"
	ResetTokenPurpose  = "password_reset"
)

type Claims struct {
	UserID  uuid.UUID `json:"user_id"`
	Email   string    `json:"email"`
	Rol     string    `json:"rol"`
	Purpose string    `json:"purpose"`
	jwt.RegisteredClaims
}

type JWTManager struct {
	secret     []byte
	expiryTime time.Duration
}

func NewJWTManager(secret string, expiryHours int) *JWTManager {
	return &JWTManager{
		secret:     []byte(secret),
		expiryTime: time.Duration(expiryHours) * time.Hour,
	}
}

func (m *JWTManager) GenerateToken(userID uuid.UUID, email, rol string) (string, error) {
	claims := &Claims{
		UserID:  userID,
		Email:   email,
		Rol:     rol,
		Purpose: AccessTokenPurpose,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(m.expiryTime)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "cong-alameda-backend",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

// ResetClaims represents the JWT claims for password reset tokens
type ResetClaims struct {
	UserID  uuid.UUID `json:"user_id"`
	Email   string    `json:"email"`
	Purpose string    `json:"purpose"`
	jwt.RegisteredClaims
}

// GenerateResetToken generates a password reset JWT with 15-minute expiry
func (m *JWTManager) GenerateResetToken(userID uuid.UUID, email string) (string, error) {
	claims := &ResetClaims{
		UserID:  userID,
		Email:   email,
		Purpose: ResetTokenPurpose,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(15 * time.Minute)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			NotBefore: jwt.NewNumericDate(time.Now()),
			Issuer:    "cong-alameda-backend",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(m.secret)
}

// ValidateResetToken validates a password reset token and returns its claims
func (m *JWTManager) ValidateResetToken(tokenString string) (*ResetClaims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &ResetClaims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return m.secret, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*ResetClaims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	if claims.Purpose == "" {
		return nil, ErrMissingPurpose
	}

	if claims.Purpose != ResetTokenPurpose {
		return nil, ErrInvalidPurpose
	}

	return claims, nil
}

func (m *JWTManager) ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, ErrInvalidToken
		}
		return m.secret, nil
	})

	if err != nil {
		if errors.Is(err, jwt.ErrTokenExpired) {
			return nil, ErrExpiredToken
		}
		return nil, ErrInvalidToken
	}

	claims, ok := token.Claims.(*Claims)
	if !ok || !token.Valid {
		return nil, ErrInvalidToken
	}

	// Only tokens explicitly issued as access tokens may authenticate requests.
	if claims.Purpose != AccessTokenPurpose {
		return nil, ErrInvalidPurpose
	}

	return claims, nil
}
