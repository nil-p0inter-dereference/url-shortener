package entity

type History struct {
	ShortURL    ID     `json:"short_url"`
	OriginalURL string `json:"original_url"`
}
