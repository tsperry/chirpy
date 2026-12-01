package main

import (
	"net/http"

	"github.com/bootdotdev/learn-http-servers/internal/auth"
)

func (cfg *apiConfig) handlerRevoke(w http.ResponseWriter, r *http.Request) {
	type response struct {
		Message string `json:"message"`
	}

	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Error reading Header", err)
		return
	}

	err = cfg.db.RevokeToken(r.Context(), token)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Error revoking token", err)
		return
	}

	respondWithJSON(w, http.StatusNoContent, response{Message: "refresh token revoked"})

	return
}
