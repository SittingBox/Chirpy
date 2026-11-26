package main

import (
	"net/http"
	"time"

	"github.com/SittingBox/Chirpy/internal/auth"
)

func handlerRefresh(w http.ResponseWriter, r *http.Request, cfg *apiConfig) {
	token, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Error verifying token")
		return
	}
	user, err := cfg.dbQueries.GetUserFromRefreshToken(r.Context(), token)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unautherized access")
		return
	}

	newToken, err := auth.MakeJWT(user.ID, cfg.secret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Internal server Error")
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
