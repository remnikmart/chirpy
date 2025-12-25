package server

type ChirpRequestBody struct {
	Body string `json:"body"`
}

type ChirpErrResponse struct {
	Error string `json:"error"`
}

type ChirpValidResponse struct {
	CleanedBody string `json:"cleaned_body"`
}
