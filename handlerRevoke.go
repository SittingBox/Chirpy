package main

import (
	"net/http"

	"github.com/SittingBox/Chirpy/internal/auth"
)

func handlerRevoke(w http.ResponseWriter, r *http.Request, cfg *apiConfig) {
	refreshToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unautherized access")
		return
	}

	err = cfg.dbQueries.RevokeToken(r.Context(), refreshToken)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Internal server Error")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
