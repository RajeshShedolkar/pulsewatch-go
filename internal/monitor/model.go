package monitor

import "time"

type Monitor struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	URL       string    `json:"url"`
	Interval  int       `json:"interval_seconds"`
	Enabled   bool      `json:"enabled"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

type CreateInput struct {
	Name     string `json:"name"`
	URL      string `json:"url"`
	Interval int    `json:"interval_seconds"`
}
