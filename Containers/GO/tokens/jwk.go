package tokens

import (
	"crypto/rsa"
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

//
// ===== Estructuras =====
//

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type JWTService struct {
	PrivateKey *rsa.PrivateKey
	PublicKey  *rsa.PublicKey `json:"public_key"`
	Issuer     string
}

//
// ===== Generar tokens (access + refresh) =====
//

func (j *JWTService) GetPublicKeyJWK() (interface{}, error) {
	if j.PublicKey == nil {
		return nil, errors.New("public key is nil")
	}
	return j.PublicKey, nil
}

func (j *JWTService) GenerateTokens(userID string) (*TokenPair, error) {
	if j.PrivateKey == nil {
		return nil, errors.New("private key is nil")
	}

	now := time.Now()

	// ==== Access Token =====
	accessClaims := jwt.MapClaims{
		"sub": userID,
		"iss": j.Issuer,
		"exp": now.Add(15 * time.Minute).Unix(),
		"iat": now.Unix(),
	}

	access := jwt.NewWithClaims(jwt.SigningMethodRS256, accessClaims)
	accessSigned, err := access.SignedString(j.PrivateKey)
	if err != nil {
		return nil, err
	}

	// ==== Refresh Token =====
	refreshClaims := jwt.MapClaims{
		"sub":  userID,
		"iss":  j.Issuer,
		"type": "refresh",
		"exp":  now.Add(30 * 24 * time.Hour).Unix(), // 30 días
		"iat":  now.Unix(),
	}

	refresh := jwt.NewWithClaims(jwt.SigningMethodRS256, refreshClaims)
	refreshSigned, err := refresh.SignedString(j.PrivateKey)
	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessSigned,
		RefreshToken: refreshSigned,
	}, nil
}

//
// ===== Renueva tokens (nuevo access + nuevo refresh) =====
//

func (j *JWTService) RenewTokens(refreshToken string) (*TokenPair, error) {
	if j.PrivateKey == nil || j.PublicKey == nil {
		return nil, errors.New("private or public key is nil")
	}

	// === 1. Validar token ===
	token, err := jwt.Parse(refreshToken, func(t *jwt.Token) (interface{}, error) {
		// Asegurar que usa RS256
		if _, ok := t.Method.(*jwt.SigningMethodRSA); !ok {
			return nil, errors.New("invalid signing method")
		}
		return j.PublicKey, nil
	})
	if err != nil {
		return nil, errors.New("refresh token inválido")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok || !token.Valid {
		return nil, errors.New("refresh token inválido")
	}

	// Debe ser tipo refresh
	if claims["type"] != "refresh" {
		return nil, errors.New("token no es refresh token")
	}

	userID, ok := claims["sub"].(string)
	if !ok {
		return nil, errors.New("refresh token sin sub")
	}

	now := time.Now()

	// === 2. Nuevo access token ===
	accessClaims := jwt.MapClaims{
		"sub": userID,
		"iss": j.Issuer,
		"exp": now.Add(15 * time.Minute).Unix(),
		"iat": now.Unix(),
	}

	access := jwt.NewWithClaims(jwt.SigningMethodRS256, accessClaims)
	accessSigned, err := access.SignedString(j.PrivateKey)
	if err != nil {
		return nil, err
	}

	// === 3. Nuevo refresh token ===
	refreshClaims := jwt.MapClaims{
		"sub":  userID,
		"iss":  j.Issuer,
		"type": "refresh",
		"exp":  now.Add(30 * 24 * time.Hour).Unix(),
		"iat":  now.Unix(),
	}

	refresh := jwt.NewWithClaims(jwt.SigningMethodRS256, refreshClaims)
	refreshSigned, err := refresh.SignedString(j.PrivateKey)
	if err != nil {
		return nil, err
	}

	return &TokenPair{
		AccessToken:  accessSigned,
		RefreshToken: refreshSigned,
	}, nil
}
