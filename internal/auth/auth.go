package auth

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/alexedwards/argon2id"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

func HashPassword(password string) (string, error) {
	hash, err := argon2id.CreateHash(password, argon2id.DefaultParams)
	if err != nil {
		return "", err
	}
	return hash, nil
}

func CheckPasswordHash(password, hash string) (bool, error) {
	match, err := argon2id.ComparePasswordAndHash(password, hash)
	if err != nil {
		return false, err
	}
	return match, nil
}

func MakeJWT(userID uuid.UUID, tokenSecret string, expiresIn time.Duration) (string, error) {
	claims := jwt.RegisteredClaims{
		Issuer:    "chirpy",
		IssuedAt:  &jwt.NumericDate{Time: time.Now()},
		ExpiresAt: &jwt.NumericDate{Time: time.Now().Add(expiresIn)},
		Subject:   userID.String(),
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := t.SignedString([]byte(tokenSecret))
	if err != nil {
		return "", err
	}
	return signed, nil
}

func ValidateJWT(tokenString, tokenSecret string) (uuid.UUID, error) {
	var res uuid.UUID
	var claims jwt.RegisteredClaims
	t, err := jwt.ParseWithClaims(tokenString, &claims,
		func(token *jwt.Token) (any, error) {
			return []byte(tokenSecret), nil
		})
	if err != nil {
		return res, fmt.Errorf("ParseWithClaims: %w", err)
	}
	var subject string
	subject, err = t.Claims.GetSubject()
	if err != nil {
		return res, err
	}
	res, err = uuid.Parse(subject)
	if err != nil {
		return res, err
	}
	return res, nil
}

func GetBearerToken(headers http.Header) (string, error) {
	auth := headers.Get("Authorization")
	if auth == "" {
		return "", errors.New("authorisation block not found in the header")
	}
	parts := strings.Split(auth, " ")
	if strings.TrimSpace(parts[0]) != "Bearer" || len(parts) < 2 || parts[1] == "" {
		return "", errors.New("wrong Bearer in authorisation block")
	}
	return strings.TrimSpace(parts[1]), nil
}

func GetApiKey(headers http.Header) (string, error) {
	auth := headers.Get("Authorization")
	if auth == "" {
		return "", errors.New("authorisation block not found in the header")
	}
	parts := strings.Split(auth, " ")
	if strings.TrimSpace(parts[0]) != "ApiKey" || len(parts) < 2 || parts[1] == "" {
		return "", errors.New("wrong API key in authorisation block")
	}
	return strings.TrimSpace(parts[1]), nil
}

func MakeRefreshToken() (string, error) {
	key := make([]byte, 32)
	rand.Read(key)
	return hex.EncodeToString(key), nil
}
