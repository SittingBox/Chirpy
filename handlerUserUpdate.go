package main

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/SittingBox/Chirpy/internal/auth"
	"github.com/SittingBox/Chirpy/internal/database"
	"github.com/google/uuid"
)

func handlerUserUpdate(w http.ResponseWriter, r *http.Request, cfg *apiConfig) {
	authToken, err := auth.GetBearerToken(r.Header)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "Unauthorized access")
		return
	}

	userID, err := auth.ValidateJWT(authToken, cfg.secret)
	if err != nil {
		respondWithError(w, http.StatusUnauthorized, "UnauthorizedAccess")
		return
	}

	type Params struct {
		Email    string `json:"email"`
		Password string `json"password"`
	}

	params := Params{}
	decoder := json.NewDecoder(r.Body)
	err = decoder.Decode(&params)
	if err != nil {
		log.Printf("Error encoding parameters: %s", err)
		return
	}

	hashedPass, err := auth.HashPassword(params.Password)

	updatedUserInfo := database.UpdateUserParams{
		HashedPasswords: hashedPass,
		Email:           params.Email,
		ID:              userID,
	}

	updatedUser, err := cfg.dbQueries.UpdateUser(r.Context(), updatedUserInfo)
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	type response struct {
		ID          uuid.UUID `json:"id"`
		CreatedAt   time.Time `json:"created_at"`
		UpdatedAt   time.Time `json:"updated_at"`
		Email       string    `json:"email"`
		IsChirpyRed bool      `json:"is_chirpy_red"`
	}

	user := response{
		ID:          updatedUser.ID,
		CreatedAt:   updatedUser.CreatedAt,
		UpdatedAt:   updatedUser.UpdatedAt,
		Email:       updatedUser.Email,
		IsChirpyRed: updatedUser.IsChirpyRed,
	}

	respondWithJSON(w, http.StatusOK, user)

}
