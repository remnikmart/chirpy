package state

import "github.com/remnikmart/chirpy/internal/database"

func ConvertCreateUserRowToUser(userRow *database.CreateUserRow) *database.User {
	return &database.User{ID: userRow.ID,
		CreatedAt: userRow.CreatedAt, UpdatedAt: userRow.UpdatedAt,
		Email: userRow.Email, HashedPassword: "", IsChirpyRed: userRow.IsChirpyRed}
}

func ConvertUpdateUserRowToUser(userRow *database.UpdateUserRow) *database.User {
	return &database.User{ID: userRow.ID,
		CreatedAt: userRow.CreatedAt, UpdatedAt: userRow.UpdatedAt,
		Email: userRow.Email, HashedPassword: "", IsChirpyRed: userRow.IsChirpyRed}
}

func ConvertSetUsersChirpyRedRowToUser(userRow *database.SetUsersChirpyRedRow) *database.User {
	return &database.User{ID: userRow.ID,
		CreatedAt: userRow.CreatedAt, UpdatedAt: userRow.UpdatedAt,
		Email: userRow.Email, HashedPassword: "", IsChirpyRed: userRow.IsChirpyRed}
}
