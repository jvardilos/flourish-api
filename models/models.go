package models

type HomeData struct {
	Greeting    string `json:"greeting"`
	SubGreeting string `json:"sub_greeting"`
	TodaysPause Pause  `json:"todays_pause"`
	Continue    Episode `json:"continue_listening"`
}

type Pause struct {
	Title    string `json:"title"`
	Duration string `json:"duration"`
	Type     string `json:"type"`
}

type Episode struct {
	Title           string `json:"title"`
	EpisodeNumber   int    `json:"episode_number"`
	MinutesRemaining int   `json:"minutes_remaining"`
}

type Podcast struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Episodes    int    `json:"episode_count"`
}
