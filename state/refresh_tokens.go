package state

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/remnikmart/chirpy/internal/database"
)

func (s *State) AddRefreshToken(token string, userId uuid.UUID, ttl time.Duration) (*database.RefreshToken, error) {
	cur, err := s.getQueries()
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	tm := time.Now()
	expiresAt := tm.Add(ttl)
	revokedAt := sql.NullTime{Valid: false}
	args := database.CreateRefreshTokenParams{Token: token, CreatedAt: tm, UpdatedAt: tm, UserID: userId,
		ExpiresAt: expiresAt, RevokedAt: revokedAt}
	var refreshToken database.RefreshToken
	refreshToken, err = cur.CreateRefreshToken(ctx, args)
	if err != nil {
		return nil, err
	}
	return &refreshToken, nil
}

func (s *State) RevokeRefreshToken(token string) error {
	cur, err := s.getQueries()
	if err != nil {
		return err
	}
	ctx := context.Background()
	revokedAt := sql.NullTime{Time: time.Now(), Valid: true}
	args := database.RevokeRefreshTokenParams{Token: token, RevokedAt: revokedAt}
	err = cur.RevokeRefreshToken(ctx, args)
	if err != nil {
		return err
	}
	return nil
}

func (s *State) GetRefreshToken(token string) (*database.RefreshToken, error) {
	cur, err := s.getQueries()
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	var refreshToken database.RefreshToken
	refreshToken, err = cur.GetRefreshToken(ctx, token)
	if err != nil {
		return nil, err
	}
	return &refreshToken, nil
}
