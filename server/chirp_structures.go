package server

import "github.com/google/uuid"

type ChirpCreateRequest struct {
	Body   string    `json:"body"`
	UserId uuid.UUID `json:"user_id"`
}

type ChirpCreateResponse struct {
	Id        string `json:"id"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
	Body      string `json:"body"`
	UserId    string `json:"user_id"`
}

type ChirpGetAllResponse []ChirpCreateResponse

type ChirpCreateErrResponse struct {
	Error string `json:"error"`
}
