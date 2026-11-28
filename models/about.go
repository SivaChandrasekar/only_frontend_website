package models

type About struct {
	ID          int    `json:"id"`
	Image       string `json:"image"`
	Title       string `json:"title"`
	Heading     string `json:"heading"`
	Description string `json:"description"`
	// Craft Section
	CraftTitle   string `json:"craft_title"`
	CraftHeading string `json:"craft_heading"`
	CraftF1Title string `json:"craft_f1_title"`
	CraftF1Desc  string `json:"craft_f1_desc"`
	CraftF2Title string `json:"craft_f2_title"`
	CraftF2Desc  string `json:"craft_f2_desc"`
}
