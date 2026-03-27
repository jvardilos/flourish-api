package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"flourish-api/models"
)

func GetHome(w http.ResponseWriter, r *http.Request) {
	fmt.Println("[DB] SELECT greeting, todays_pause, continue_listening FROM home_content WHERE active = true")

	data := models.HomeData{
		Greeting:    "Good morning.",
		SubGreeting: "Take a moment to be still.",
		TodaysPause: models.Pause{
			Title:    "A Moment of Rest",
			Duration: "5 min",
			Type:     "Guided stillness",
		},
		Continue: models.Episode{
			Title:            "The Deeper Story",
			EpisodeNumber:    12,
			MinutesRemaining: 18,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}
