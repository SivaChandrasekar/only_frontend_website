package models

type Feedback struct {
	ID          int    `json:"id"`
	ClientName  string `json:"client_name"`
	Description string `json:"description"`
	Company     string `json:"company"`
}
