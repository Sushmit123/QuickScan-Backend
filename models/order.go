package models

type Order struct {
	ID     string  `json:"id"`
	Total  float64 `json:"total"`
	Mobile string  `json:"mobile"`
}
