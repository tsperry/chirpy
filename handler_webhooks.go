package main

import (
	"encoding/json"
	"net/http"

	"github.com/bootdotdev/learn-http-servers/internal/auth"
	"github.com/google/uuid"
)

func (cfg *apiConfig) handlerPolkaWebhook(w http.ResponseWriter, r *http.Request) {

	apiKey, err := auth.GetAPIKey(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Error getting api key", err)
		return
	}

	if cfg.polkaKey != apiKey {
		respondWithError(w, http.StatusUnauthorized, "Incorrect API Key", err)
		return
	}

	type updateRequest struct {
		Event string `json:"event"`
		Data  struct {
			UserID uuid.UUID `json:"user_id"`
		} `json:"data"`
	}

	decoder := json.NewDecoder(r.Body)
	request := updateRequest{}
	err = decoder.Decode(&request)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Couldn't decode request", err)
		return
	}

	if request.Event != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	_, err = cfg.db.UpgradeUserToRed(r.Context(), request.Data.UserID)
	if err != nil {
		respondWithError(w, http.StatusNotFound, "Error with update", err)
		return
	}
	// fmt.Printf("userID: %v\n", userID)
	w.WriteHeader(http.StatusNoContent)

}
