package main

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/SittingBox/Chirpy/internal/auth"
	"github.com/SittingBox/Chirpy/internal/database"
	"github.com/alexedwards/argon2id"
	"github.com/google/uuid"
)

func handlerLogin(w http.ResponseWriter, r *http.Request, cfg *apiConfig) {
	type login struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	decoder := json.NewDecoder(r.Body)
	params := login{}
	err := decoder.Decode(&params)
	if err != nil {
		respondWithError(w, http.StatusBadRequest, "Error decoding parameters")
		return
	}

	loginUser, err := cfg.dbQueries.Login(r.Context(), params.Email)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Wrong email or password")
		return
	}

	correctPass, err := argon2id.ComparePasswordAndHash(params.Password, loginUser.HashedPasswords)
	if !correctPass || err != nil {
		respondWithError(w, http.StatusUnauthorized, "Wrong email or password")
		return
	}

	token, err := auth.MakeJWT(loginUser.ID, cfg.secret, time.Hour)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error setting up token")
		return
	}

	refreshToken := auth.MakeRefreshToken()

	tokenParams := database.SaveRefreshTokenToDBParams{
		Token:     refreshToken,
		UserID:    loginUser.ID,
		ExpiresAt: time.Now().AddDate(0, 0, 60),
	}

	_, err = cfg.dbQueries.SaveRefreshTokenToDB(r.Context(), tokenParams)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	type response struct {
		ID           uuid.UUID `json:"id"`
		CreatedAt    time.Time `json:"created_at"`
		UpdatedAt    time.Time `json:"updated_at"`
		Email        string    `json:"email"`
		IsChirpyRed  bool      `json:"is_chirpy_red"`
		Token        string    `json:"token"`
		RefreshToken string    `json:"refresh_token"`
	}

	userLoggedin := response{
		ID:           loginUser.ID,
		CreatedAt:    loginUser.CreatedAt,
		UpdatedAt:    loginUser.UpdatedAt,
		Email:        loginUser.Email,
		IsChirpyRed:  loginUser.IsChirpyRed,
		Token:        token,
		RefreshToken: refreshToken,
	}

	respondWithJSON(w, http.StatusOK, userLoggedin)
}
