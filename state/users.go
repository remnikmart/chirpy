package state

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/remnikmart/chirpy/internal/auth"
	"github.com/remnikmart/chirpy/internal/database"
)

func (s *State) AddUser(email string, password string) (*database.CreateUserRow, error) {
	cur, err := s.getQueries()
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	tm := time.Now()
	var hash string
	hash, err = auth.HashPassword(password)
	if err != nil {
		return nil, err
	}
	args := database.CreateUserParams{ID: uuid.New(),
		CreatedAt:      tm,
		UpdatedAt:      tm,
		Email:          email,
		HashedPassword: hash}
	var user database.CreateUserRow
	user, err = cur.CreateUser(ctx, args)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *State) UpdateUser(id uuid.UUID, email string, password string) (*database.UpdateUserRow, error) {
	cur, err := s.getQueries()
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	tm := time.Now()
	var hash string
	hash, err = auth.HashPassword(password)
	if err != nil {
		return nil, err
	}
	args := database.UpdateUserParams{ID: id,
		UpdatedAt:      tm,
		Email:          email,
		HashedPassword: hash}
	var user database.UpdateUserRow
	user, err = cur.UpdateUser(ctx, args)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *State) DeleteAllUsers() error {
	cur, err := s.getQueries()
	if err != nil {
		return err
	}
	ctx := context.Background()
	err = cur.DeleteAllUsers(ctx)
	if err != nil {
		return err
	}
	return nil
}

func (s *State) CheckUserCreds(email string) (
	*database.User, error) {
	cur, err := s.getQueries()
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	var res database.User
	res, err = cur.CheckUserCreds(ctx, email)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (s *State) SetUsersIsChirpyRed(userId uuid.UUID, isRed bool) (
	*database.SetUsersChirpyRedRow, error) {
	// Get queries and context
	cur, err := s.getQueries()
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	// Perform IsChirpyRed update
	args := database.SetUsersChirpyRedParams{ID: userId, IsChirpyRed: sql.NullBool{Valid: true,
		Bool: isRed}, UpdatedAt: time.Now()}
	var res database.SetUsersChirpyRedRow
	res, err = cur.SetUsersChirpyRed(ctx, args)
	if err != nil {
		return nil, err
	}
	return &res, nil
}
