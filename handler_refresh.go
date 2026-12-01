package main

import (
	"net/http"
	"time"

	"github.com/bootdotdev/learn-http-servers/internal/auth"
)

func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	type response struct {
		RefreshToken string `json:"token"`
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Error reading Header", err)
		return
	}

	rt, err := cfg.db.GetRefreshToken(r.Context(), token)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Error getting refreshToken", err)
		return
	}

	if rt.ExpiresAt.Before(time.Now()) || rt.RevokedAt.Time.Before(time.Now()) {
		respondWithError(w, http.StatusUnauthorized, "Expired or Revoked tokken", err)
		return
	}

	respondWithJSON(w, http.StatusOK, response{RefreshToken: token})

	return
}
