package models

type About struct {
	ID          int    `json:"id"`
	Image       string `json:"image"`
	Title       string `json:"title"`
	Heading     string `json:"heading"`
	Description string `json:"description"`
}
