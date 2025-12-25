package server

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path"
	"sort"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/remnikmart/chirpy/internal/auth"
	"github.com/remnikmart/chirpy/internal/database"
	"github.com/remnikmart/chirpy/state"
)

type chirp struct {
	db           *state.State
	bodyLenLimit atomic.Int32
	secret       string
}

func (c *chirp) handleChirp(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		c.addChirp(w, r)
	case http.MethodGet:
		tail := path.Base(r.URL.Path)
		if tail == "chirps" {
			c.getChirps(w, r)
		} else {
			c.getChirpById(w, tail)
		}
	case http.MethodDelete:
		tail := path.Base(r.URL.Path)
		if tail != "chirps" {
			c.deleteChirp(w, r, tail)
		} else {
			w.WriteHeader(405)
		}
	default:
		w.WriteHeader(405)
	}
}

func (c *chirp) addChirp(w http.ResponseWriter, r *http.Request) {
	bearer, err := auth.GetBearerToken(r.Header)
	if err != nil {
		c.returnChirpCreateError(w, err, 401)
		return
	}
	var uuid uuid.UUID
	uuid, err = auth.ValidateJWT(bearer, c.secret)
	if err != nil {
		c.returnChirpCreateError(w, err, 401)
		return
	}
	var body []byte
	body, err = io.ReadAll(r.Body)
	if err != nil {
		c.returnChirpCreateError(w, err, 400)
		return
	}
	var reqBody ChirpCreateRequest
	err = json.Unmarshal(body, &reqBody)
	if err != nil {
		c.returnChirpCreateError(w, err, 400)
		return
	}
	if len(reqBody.Body) > int(c.bodyLenLimit.Load()) {
		c.returnChirpCreateError(w, errors.New("chirp is too long"), 400)
		return
	}
	var newChirp *database.Chirp
	newChirp, err = c.db.AddChirp(reqBody.Body, uuid)
	if err != nil {
		c.returnChirpCreateError(w, err, 400)
		return
	}
	c.returnChirpCreateBody(w, newChirp, 201)
}

func (c *chirp) deleteChirp(w http.ResponseWriter, r *http.Request, chirpIdReq string) {
	// ChirpId from url path
	chirpId, err := uuid.Parse(chirpIdReq)
	if err != nil {
		c.returnChirpCreateError(w, err, 404)
		return
	}
	// Authorized UserId from header
	headerAccessToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		c.returnChirpCreateError(w, err, 401)
		return
	}
	var userId uuid.UUID
	userId, err = auth.ValidateJWT(headerAccessToken, c.secret)
	if err != nil {
		c.returnChirpCreateError(w, err, 401)
		return
	}
	// Check if the chirp exists and belongs to the user
	var chirp *database.Chirp
	chirp, err = c.db.GetChirpById(chirpId)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.returnChirpCreateError(w, err, 404)
		} else {
			c.returnChirpCreateError(w, err, 400)
		}
		return
	}
	if chirp.UserID != userId {
		c.returnChirpCreateError(w, errors.New("the chirp does not belong to the user"), 403)
	}
	// Try delete the chirp
	err = c.db.DeleteUsersChirp(chirpId, userId)
	if err != nil {
		c.returnChirpCreateError(w, err, 400)
		return
	}
	w.WriteHeader(204)
}

func (c *chirp) getChirps(w http.ResponseWriter, r *http.Request) {
	// Getting chirps
	var chirps *[]database.Chirp
	authorIdParam := r.URL.Query().Get("author_id")
	if authorIdParam != "" {
		authorId, err := uuid.Parse(authorIdParam)
		if err != nil {
			c.returnChirpCreateError(w, err, 400)
			return
		}
		chirps, err = c.db.GetUsersChirps(authorId)
		if err != nil {
			c.returnChirpCreateError(w, err, 400)
			return
		}
	} else {
		var err error
		chirps, err = c.db.GetAllChirps()
		if err != nil {
			c.returnChirpCreateError(w, err, 400)
			return
		}
	}
	// Check sorting param
	sortOrder := r.URL.Query().Get("sort")
	switch sortOrder {
	case "desc":
		sort.Slice(*chirps, func(i, j int) bool { return (*chirps)[j].CreatedAt.Before((*chirps)[i].CreatedAt) })
	default:
		sort.Slice(*chirps, func(i, j int) bool { return (*chirps)[i].CreatedAt.Before((*chirps)[j].CreatedAt) })
	}
	c.returnAllChirps(w, chirps, 200)
}

func (c *chirp) getChirpById(w http.ResponseWriter, chirpIdReq string) {
	chirpId, err := uuid.Parse(chirpIdReq)
	if err != nil {
		c.returnChirpCreateError(w, err, 404)
		return
	}
	chirp, err := c.db.GetChirpById(chirpId)
	if err != nil {
		c.returnChirpCreateError(w, err, 404)
		return
	}
	c.returnChirpCreateBody(w, chirp, 200)
}

func (c *chirp) returnChirpCreateError(w http.ResponseWriter, err error, code int) {
	w.WriteHeader(code)
	errBody := ChirpCreateErrResponse{Error: err.Error()}
	errText, _ := json.Marshal(errBody)
	fmt.Fprint(w, string(errText))
}

func (c *chirp) returnChirpCreateBody(w http.ResponseWriter, dbChirp *database.Chirp, code int) {
	w.WriteHeader(code)
	bodyText, _ := json.Marshal(c.dbChirpToRespChirp(*dbChirp))
	fmt.Fprint(w, string(bodyText))
}

func (c *chirp) returnAllChirps(w http.ResponseWriter, dbChirps *[]database.Chirp, code int) {
	var respChirps []ChirpCreateResponse
	for _, chirp := range *dbChirps {
		respChirps = append(respChirps, c.dbChirpToRespChirp(chirp))
	}
	bodyText, _ := json.Marshal(respChirps)
	fmt.Fprint(w, string(bodyText))
}

func (c *chirp) dbChirpToRespChirp(dbChirp database.Chirp) ChirpCreateResponse {
	return ChirpCreateResponse{Id: dbChirp.ID.String(),
		CreatedAt: dbChirp.CreatedAt.Format(time.DateTime),
		UpdatedAt: dbChirp.CreatedAt.Format(time.DateTime),
		Body:      dbChirp.Body,
		UserId:    dbChirp.UserID.String()}
}
