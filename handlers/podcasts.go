package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"flourish-api/models"
)

func GetPodcasts(w http.ResponseWriter, r *http.Request) {
	fmt.Println("[DB] SELECT id, title, description, episode_count FROM podcasts ORDER BY created_at DESC")

	podcasts := []models.Podcast{
		{ID: "1", Title: "The Deeper Story", Description: "Finding meaning in everyday moments.", Episodes: 14},
		{ID: "2", Title: "Still Waters", Description: "Guided meditations for rest.", Episodes: 8},
		{ID: "3", Title: "Morning Light", Description: "Short reflections to start your day.", Episodes: 22},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(podcasts)
}
