package main

import (
	"net/http"
	"sort"
	"time"

	"github.com/SittingBox/Chirpy/internal/database"
	"github.com/google/uuid"
)

func handlerRequestChirps(w http.ResponseWriter, r *http.Request, cfg *apiConfig) {
	authorIDQuery := r.URL.Query().Get("author_id")
	if authorIDQuery != "" {
		authorID, err := uuid.Parse(authorIDQuery)
		if err != nil {
			respondWithError(w, http.StatusBadRequest, "Error parsing author ID")
			return
		}

		chirps, err := cfg.dbQueries.RetrieveUsersChirps(r.Context(), authorID)
		if err != nil {
			respondWithError(w, http.StatusInternalServerError, "Error getting chrips")
			return
		}
		respondWithChirps(w, r, chirps)
		return
	}

	chirps, err := cfg.dbQueries.RetrieveChirps(r.Context())
	if err != nil {
		respondWithError(w, http.StatusInternalServerError, "Error getting chirps")
		return
	}

	respondWithChirps(w, r, chirps)

}

func respondWithChirps(w http.ResponseWriter, r *http.Request, chirps []database.Chirp) {
	type Chirp struct {
		ID        uuid.UUID `json:"id"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
		Body      string    `json:"body"`
		UserID    uuid.UUID `json:"user_id"`
	}

	newChirps := []Chirp{}

	for _, chirp := range chirps {
		newChirp := Chirp{
			ID:        chirp.ID,
			CreatedAt: chirp.CreatedAt,
			UpdatedAt: chirp.UpdatedAt,
			Body:      chirp.Body,
			UserID:    chirp.UserID,
		}

		newChirps = append(newChirps, newChirp)
	}

	sortDBQuery := r.URL.Query().Get("sort")
	sortDirection := "asc"
	if sortDBQuery == "desc" {
		sortDirection = "desc"
	}

	sort.Slice(newChirps, func(i, j int) bool {
		if sortDirection == "desc" {
			return newChirps[i].CreatedAt.After(newChirps[j].CreatedAt)
		}
		return newChirps[i].CreatedAt.Before(newChirps[j].CreatedAt)
	})

	respondWithJSON(w, http.StatusOK, newChirps)

}
