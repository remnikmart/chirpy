package server

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/google/uuid"
	"github.com/remnikmart/chirpy/internal/auth"
	"github.com/remnikmart/chirpy/state"
)

type webhook struct {
	secret   string
	polkaKey string
	db       *state.State
}

func (wh *webhook) setUsersIsChirpyRed(w http.ResponseWriter, r *http.Request) {
	// Check method is Post
	if r.Method != http.MethodPost {
		wh.returnApiError(w, errors.New("wrong http method"), 405)
		return
	}
	// Check API key
	apiKey, err := auth.GetApiKey(r.Header)
	if err != nil {
		wh.returnApiError(w, err, 401)
		return
	}
	if apiKey != wh.polkaKey {
		wh.returnApiError(w, errors.New("wrong Polka API key"), 401)
		return
	}
	// Get body from request
	body, err := io.ReadAll(r.Body)
	if err != nil {
		wh.returnApiError(w, err, 400)
		return
	}
	var reqBody WebhookEvent
	err = json.Unmarshal(body, &reqBody)
	if err != nil {
		wh.returnApiError(w, err, 400)
		return
	}
	// Check event type
	if reqBody.Event != "user.upgraded" {
		w.WriteHeader(204)
		return
	}
	// Get userId from body data
	var userId uuid.UUID
	userId, err = uuid.Parse(reqBody.Data.UserId)
	if err != nil {
		wh.returnApiError(w, err, 400)
		return
	}
	_, err = wh.db.SetUsersIsChirpyRed(userId, true)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			wh.returnApiError(w, err, 404)
		} else {
			wh.returnApiError(w, err, 400)
		}
		return
	}
	w.WriteHeader(204)
}

func (wh *webhook) returnApiError(w http.ResponseWriter, err error, code int) {
	w.WriteHeader(code)
	fmt.Fprintf(w, `{"error": "%s"}`, err.Error())
}
