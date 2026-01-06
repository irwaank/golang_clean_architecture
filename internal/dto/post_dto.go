package dto

import "go_pupuk/internal/domain"

// Response DTO (Misal kita ingin mengubah format field ke frontend)
type PostResponse struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	// Body kita hide misal tidak perlu ditampilkan di list
}

func ToPostResponses(posts []domain.Post) []PostResponse {
	var responses []PostResponse
	for _, p := range posts {
		responses = append(responses, PostResponse{
			ID:    p.ID,
			Title: p.Title,
		})
	}
	return responses
}