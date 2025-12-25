package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync/atomic"

	"github.com/remnikmart/chirpy/funcs"
	"github.com/remnikmart/chirpy/state"
)

// Health endpoint
func handlerHealthz(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(405)
		return
	}
	h := w.Header()
	h["Content-Type"] = []string{"text/plain; charset=utf-8"}
	w.Write([]byte("OK"))
}

// Metrics
type apiConfig struct {
	db             *state.State
	platform       string
	fileserverHits atomic.Int32
}

func (cfg *apiConfig) middlewareMetricsInc(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r)
		cfg.fileserverHits.Add(1)
	})
}

func (cfg *apiConfig) getCntHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(405)
		return
	}
	h := w.Header()
	h["Content-Type"] = []string{"text/plain; charset=utf-8"}
	cnt := cfg.fileserverHits.Load()
	fmt.Fprintf(w, "Hits: %d", cnt)
}

func (cfg *apiConfig) getCntHtmlHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(405)
		return
	}
	h := w.Header()
	h["Content-Type"] = []string{"text/html; charset=utf-8"}
	cnt := cfg.fileserverHits.Load()
	fmt.Fprintf(w, `<html>
  <body>
    <h1>Welcome, Chirpy Admin</h1>
    <p>Chirpy has been visited %d times!</p>
  </body>
</html>`, cnt)
}

func (cfg *apiConfig) postResetCntHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(405)
		return
	}
	cfg.fileserverHits.Store(0)
}

func (cfg *apiConfig) postResetDbData(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(405)
		return
	}
	if cfg.platform != "dev" {
		w.WriteHeader(403)
		return
	}
	err := cfg.db.DeleteAllUsers()
	if err != nil {
		cfg.returnBodyError(w, err, 400)
		return
	}
}

// func (cfg *apiConfig) postValidateChirpHandler(w http.ResponseWriter, r *http.Request) {
// 	if r.Method != http.MethodPost {
// 		w.WriteHeader(405)
// 		return
// 	}
// 	body, err := io.ReadAll(r.Body)
// 	if err != nil {
// 		cfg.returnBodyError(w, err, 400)
// 		return
// 	}
// 	var reqBody ChirpRequestBody
// 	err = json.Unmarshal(body, &reqBody)
// 	if err != nil {
// 		cfg.returnBodyError(w, err, 400)
// 		return
// 	}
// 	if len(reqBody.Body) > int(cfg.bodyLenLimit.Load()) {
// 		cfg.returnBodyError(w, errors.New("chirp is too long"), 400)
// 		return
// 	}
// 	cfg.returnBodyValid(w, reqBody.Body, 200)
// }

func (cfg *apiConfig) returnBodyError(w http.ResponseWriter, err error, code int) {
	w.WriteHeader(code)
	errBody := ChirpErrResponse{Error: err.Error()}
	errText, _ := json.Marshal(errBody)
	fmt.Fprint(w, string(errText))
}

func (cfg *apiConfig) returnBodyValid(w http.ResponseWriter, str string, code int) {
	w.WriteHeader(code)
	validText, _ := json.Marshal(ChirpValidResponse{CleanedBody: funcs.ClearWords(str,
		[]string{"kerfuffle", "sharbert", "fornax"})})
	fmt.Fprint(w, string(validText))
}
