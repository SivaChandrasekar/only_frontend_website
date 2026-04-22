package models

type Project struct {
	ID          int      `json:"id"`
	Title       string   `json:"title"`
	Description string   `json:"description"`
	Location    string   `json:"location"`
	CoverImage  string   `json:"cover_image"`
	ProjectType string   `json:"project_type"`
	Images      []string `json:"images"` // sub images
}
