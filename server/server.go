package server

import (
	"fmt"
	"net/http"

	"github.com/remnikmart/chirpy/state"
)

type Server struct {
	port       int
	secret     string
	polkaKey   string
	apiConfig  *apiConfig
	userApi    *user
	chirpApi   *chirp
	webhookApi *webhook
	mux        *http.ServeMux
	db         *state.State
}

func NewServer(bodyLenLimit int32, port int, secret string, polkaKey string,
	db *state.State, platform string) *Server {
	cfg := apiConfig{platform: platform, db: db}
	users := user{db: db, secret: secret}
	chirps := chirp{db: db, secret: secret}
	chirps.bodyLenLimit.Store(bodyLenLimit)
	webhooks := webhook{db: db, secret: secret, polkaKey: polkaKey}
	mux := http.NewServeMux()
	s := Server{apiConfig: &cfg, userApi: &users, chirpApi: &chirps, webhookApi: &webhooks,
		mux: mux, port: port, secret: secret, polkaKey: polkaKey, db: db}
	s.InitHandlers()
	return &s
}

func (s *Server) InitHandlers() {
	// Metrics
	s.mux.HandleFunc("/api/healthz", handlerHealthz)

	s.mux.HandleFunc("/api/metrics", s.apiConfig.getCntHandler)
	s.mux.HandleFunc("/api/reset", s.apiConfig.postResetCntHandler)

	s.mux.HandleFunc("/admin/metrics", s.apiConfig.getCntHtmlHandler)
	s.mux.HandleFunc("/admin/reset", s.apiConfig.postResetDbData)

	//Users
	s.mux.HandleFunc("/api/users", s.userApi.handleUser)
	s.mux.HandleFunc("/api/login", s.userApi.checkUserCreds)
	s.mux.HandleFunc("/api/refresh", s.userApi.refreshAccessToken)
	s.mux.HandleFunc("/api/revoke", s.userApi.revokeRefreshToken)

	//Chirps
	// s.mux.HandleFunc("/api/validate_chirp", s.apiConfig.postValidateChirpHandler)
	s.mux.HandleFunc("/api/chirps", s.chirpApi.handleChirp)
	s.mux.HandleFunc("/api/chirps/", s.chirpApi.handleChirp)

	// Webhooks
	s.mux.HandleFunc("/api/polka/webhooks", s.webhookApi.setUsersIsChirpyRed)

	// File server
	fs := http.FileServer(http.Dir("./app/"))
	md := s.apiConfig.middlewareMetricsInc(fs)
	s.mux.Handle("/app/", http.StripPrefix("/app", md))
}

func (s *Server) Start() {
	http.ListenAndServe(fmt.Sprintf(":%d", s.port), s.mux)
}
