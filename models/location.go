package models

type Location struct {
	ID          int     `json:"id"`
	Name        string  `json:"name"`
	Address     string  `json:"address"`
	City        string  `json:"city"`
	PostalCode  string  `json:"postal_code"`
	Country     string  `json:"country"`
	Lat         float64 `json:"lat"`
	Lng         float64 `json:"lng"`
	Zoom        int     `json:"zoom"`
	MarkerTitle string  `json:"marker_title"`
	MarkerColor string  `json:"marker_color"`
	Phone       string  `json:"phone"`
	Email       string  `json:"email"`
}
