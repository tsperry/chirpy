package main

import (
	"net/http"
	"time"

	"github.com/bootdotdev/learn-http-servers/internal/auth"
	"github.com/bootdotdev/learn-http-servers/internal/database"
)

func (cfg *apiConfig) handlerRefresh(w http.ResponseWriter, r *http.Request) {
	type response struct {
		User
		Token        string `json:"token"`
		RefreshToken string `json:"refresh_token"`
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

	if rt.ExpiresAt.Before(time.Now()) || (rt.RevokedAt.Time.Before(time.Now()) && rt.RevokedAt.Valid) {
		respondWithError(w, http.StatusUnauthorized, "Expired or Revoked tokken", err)
		return
	}

	// get user details
	user, err := cfg.db.GetUserFromRefreshToken(r.Context(), token)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't find user by token", err)
		return
	}

	accessToken, err := auth.MakeJWT(
		rt.UserID,
		cfg.jwtSecret,
	)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create access JWT", err)
		return
	}

	refreshToken := auth.MakeRefreshToken()
	refreshedToken, err := cfg.db.CreateToken(r.Context(), database.CreateTokenParams{
		Token:  refreshToken,
		UserID: rt.UserID,
	})
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't create token", err)
		return
	}

	respondWithJSON(w, http.StatusOK, response{
		User: User{
			ID:        user.ID,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
		Token:        accessToken,
		RefreshToken: refreshedToken.Token,
	})
}
