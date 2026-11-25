package main

import (
	"net/http"
	"time"

	"github.com/SittingBox/Chirpy/internal/auth"
	"github.com/SittingBox/Chirpy/internal/database"
)

func handlerRefresh(w http.ResponseWriter, r *http.Request, cfg *apiConfig) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error verifying token")
		return
	}
	user, err := cfg.dbQueries.GetUserFromRefreshToken(r.Context(), token)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unautherized access")
		return
	}

	newToken := auth.MakeRefreshToken()

	saveToken := database.SaveRefreshTokenToDBParams{
		Token:     newToken,
		UserID:    user.ID,
		ExpiresAt: time.Now().AddDate(0, 0, 60),
	}

	_, err = cfg.dbQueries.SaveRefreshTokenToDB(r.Context(), saveToken)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Internal Error")
		return
	}

	type response struct {
		Token string `json:"token"`
	}

	resp := response{
		Token: newToken,
	}

	respondWithJSON(w, http.StatusOK, resp)
}
