package server

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/remnikmart/chirpy/internal/auth"
	"github.com/remnikmart/chirpy/internal/database"
	"github.com/remnikmart/chirpy/state"
)

type user struct {
	secret string
	db     *state.State
}

func (u *user) handleUser(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		u.addUser(w, r)
	case http.MethodPut:
		u.updateUser(w, r)
	default:
		w.WriteHeader(405)
	}
}

func (u *user) addUser(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		u.returnUserApiError(w, err, 400)
		return
	}
	var reqBody UserCreateRequest
	err = json.Unmarshal(body, &reqBody)
	if err != nil {
		u.returnUserApiError(w, err, 400)
		return
	}
	var newUser *database.CreateUserRow
	newUser, err = u.db.AddUser(reqBody.Email, reqBody.Password)
	if err != nil {
		u.returnUserApiError(w, err, 400)
		return
	}
	u.returnUserCreateBody(w, state.ConvertCreateUserRowToUser(newUser), 201, "", "")
}

func (u *user) updateUser(w http.ResponseWriter, r *http.Request) {
	body, err := io.ReadAll(r.Body)
	if err != nil {
		u.returnUserApiError(w, err, 400)
		return
	}
	var reqBody UserCreateRequest
	err = json.Unmarshal(body, &reqBody)
	if err != nil {
		u.returnUserApiError(w, err, 400)
		return
	}
	headerAccessToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		u.returnUserApiError(w, err, 401)
		return
	}
	var userId uuid.UUID
	userId, err = auth.ValidateJWT(headerAccessToken, u.secret)
	if err != nil {
		u.returnUserApiError(w, err, 401)
		return
	}
	var user *database.UpdateUserRow
	user, err = u.db.UpdateUser(userId, reqBody.Email, reqBody.Password)
	if err != nil {
		u.returnUserApiError(w, err, 400)
		return
	}
	u.returnUserCreateBody(w, state.ConvertUpdateUserRowToUser(user), 200, "", "")
}

func (u *user) checkUserCreds(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(405)
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		u.returnUserApiError(w, err, 400)
		return
	}
	var reqBody UserCredentials
	err = json.Unmarshal(body, &reqBody)
	if err != nil {
		u.returnUserApiError(w, err, 400)
		return
	}
	var loggedUser *database.User
	loggedUser, err = u.db.CheckUserCreds(reqBody.Email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			u.returnUserApiError(w, err, 401)
		} else {
			u.returnUserApiError(w, err, 400)
		}
		return
	}
	var loggedIn bool
	loggedIn, err = auth.CheckPasswordHash(reqBody.Password, loggedUser.HashedPassword)
	if err != nil {
		u.returnUserApiError(w, err, 401)
		return
	}
	if !loggedIn {
		w.WriteHeader(401)
		return
	}
	ttl := reqBody.ExpiresInSeconds
	if ttl == 0 || ttl > 3600 {
		ttl = 3600
	}
	var authToken string
	authToken, err = auth.MakeJWT(loggedUser.ID, u.secret, time.Duration(ttl)*time.Second)
	if err != nil {
		u.returnUserApiError(w, err, 400)
		return
	}
	var refreshToken string
	refreshToken, _ = auth.MakeRefreshToken()
	_, err = u.db.AddRefreshToken(refreshToken, loggedUser.ID, 60*24*time.Hour)
	if err != nil {
		u.returnUserApiError(w, err, 400)
		return
	}
	u.returnUserCreateBody(w, loggedUser, 200, authToken, refreshToken)
}

func (u *user) refreshAccessToken(w http.ResponseWriter, r *http.Request) {
	headerRefreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		u.returnUserApiError(w, err, 401)
		return
	}
	var refreshToken *database.RefreshToken
	refreshToken, err = u.db.GetRefreshToken(headerRefreshToken)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			u.returnUserApiError(w, err, 401)
		} else {
			u.returnUserApiError(w, err, 400)
		}
		return
	}
	var authToken string
	authToken, err = auth.MakeJWT(refreshToken.UserID, u.secret, 3600*time.Second)
	if err != nil {
		u.returnUserApiError(w, err, 400)
		return
	}
	h := w.Header()
	h["Content-Type"] = []string{"text/json; charset=utf-8"}
	fmt.Fprintf(w, `{"token": "%s"}`, authToken)
}

func (u *user) revokeRefreshToken(w http.ResponseWriter, r *http.Request) {
	headerRefreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		u.returnUserApiError(w, err, 401)
		return
	}
	err = u.db.RevokeRefreshToken(headerRefreshToken)
	if err != nil {
		u.returnUserApiError(w, err, 400)
		return
	}
	w.WriteHeader(204)
}

func (u *user) returnUserApiError(w http.ResponseWriter, err error, code int) {
	w.WriteHeader(code)
	errBody := UserErrorResponse{Error: err.Error()}
	errText, _ := json.Marshal(errBody)
	fmt.Fprint(w, string(errText))
}

func (u *user) returnUserCreateBody(w http.ResponseWriter,
	dbUser *database.User, code int, token string, refreshToken string) {
	w.WriteHeader(code)
	isChirpyRed := dbUser.IsChirpyRed.Valid && dbUser.IsChirpyRed.Bool
	newUser := UserCreateResponse{Id: dbUser.ID.String(),
		CreatedAt:    dbUser.CreatedAt.Format(time.DateTime),
		UpdatedAt:    dbUser.CreatedAt.Format(time.DateTime),
		Email:        dbUser.Email,
		IsChirpyRed:  isChirpyRed,
		Token:        token,
		RefreshToken: refreshToken}
	bodyText, _ := json.Marshal(newUser)
	fmt.Fprint(w, string(bodyText))
}
