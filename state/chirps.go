package state

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/remnikmart/chirpy/internal/database"
)

func (s *State) AddChirp(body string, userId uuid.UUID) (*database.Chirp, error) {
	cur, err := s.getQueries()
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	tm := time.Now()
	args := database.CreateChirpParams{ID: uuid.New(), CreatedAt: tm, UpdatedAt: tm,
		Body: body, UserID: userId}
	var chirp database.Chirp
	chirp, err = cur.CreateChirp(ctx, args)
	if err != nil {
		return nil, err
	}
	return &chirp, nil
}

func (s *State) DeleteUsersChirp(id uuid.UUID, userId uuid.UUID) error {
	// Queries and context
	cur, err := s.getQueries()
	if err != nil {
		return err
	}
	ctx := context.Background()
	// Set params and perform query
	args := database.DeleteUsersChirpParams{ID: id, UserID: userId}
	err = cur.DeleteUsersChirp(ctx, args)
	if err != nil {
		return err
	}
	return nil
}

func (s *State) GetAllChirps() (*[]database.Chirp, error) {
	cur, err := s.getQueries()
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	var res []database.Chirp
	res, err = cur.GetAllChirps(ctx)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (s *State) GetUsersChirps(userId uuid.UUID) (*[]database.Chirp, error) {
	cur, err := s.getQueries()
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	var res []database.Chirp
	res, err = cur.GetUsersChirps(ctx, userId)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func (s *State) GetChirpById(chirpId uuid.UUID) (*database.Chirp, error) {
	cur, err := s.getQueries()
	if err != nil {
		return nil, err
	}
	ctx := context.Background()
	var res database.Chirp
	res, err = cur.GetChirpById(ctx, chirpId)
	if err != nil {
		return nil, err
	}
	return &res, nil
}
