package main

import (
	"database/sql"
	"errors"
	"net/http"

	"github.com/SittingBox/Chirpy/internal/auth"
	"github.com/SittingBox/Chirpy/internal/database"
	"github.com/google/uuid"
)

func handlerDeleteChirp(w http.ResponseWriter, r *http.Request, cfg *apiConfig) {
	authToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized access")
		return
	}

	user, err := auth.ValidateJWT(authToken, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized access")
		return
	}

	chirpID := r.PathValue("chirpID")

	chirpUUID, err := uuid.Parse(chirpID)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Error getting ID for chirp")
		return
	}

	foundChirp, err := cfg.dbQueries.FetchSingleChirp(r.Context(), chirpUUID)
	if errors.Is(err, sql.ErrNoRows) {
		respondWithError(w, http.StatusNotFound, "Chirp not found")
		return
	} else if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error finding chirp")
		return
	}

	if foundChirp.UserID != user {
		respondWithError(w, http.StatusForbidden, "Forbidden")
		return
	}

	delChirp := database.DeleteChirpParams{
		ID:     foundChirp.ID,
		UserID: user,
	}

	err = cfg.dbQueries.DeleteChirp(r.Context(), delChirp)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error deleting chirp")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
