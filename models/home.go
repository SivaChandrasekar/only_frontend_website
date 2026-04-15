package models

type HomeSection struct {
	ID          int    `json:"id"`
	SectionType string `json:"section_type"`
	Title       string `json:"title"`
	Description string `json:"description"`
	ImageURL    string `json:"image_url"`
	CompanyName string `json:"company_name"`
}
