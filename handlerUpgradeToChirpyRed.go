package main

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/google/uuid"
)

func handlerUpdateToChirpyRed(w http.ResponseWriter, r *http.Request, cfg *apiConfig) {
	type params struct {
		Event string `json:"event"`
		Data  struct {
			UserID uuid.UUID `json:"user_id"`
		} `json:"data"`
	}

	request := params{}
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(&request)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error decoding message")
		return
	}

	if request.Event != "user.upgraded" {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	err = cfg.dbQueries.UpdateToChirpyRed(r.Context(), request.Data.UserID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Could not find user")
		return
	}
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Failed to update to chipry red")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
