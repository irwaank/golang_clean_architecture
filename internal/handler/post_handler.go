package handler

import (
	"net/http"

	"go_pupuk/internal/dto"
	"go_pupuk/internal/service"
	"go_pupuk/pkg/response"
)

// Struct Private (Validation Point 1)
type postHandler struct {
	service service.PostService
}

// Factory mengembalikan pointer ke struct private
func NewPostHandler(s service.PostService) *postHandler {
	return &postHandler{service: s}
}

func (h *postHandler) Fetch(w http.ResponseWriter, r *http.Request) {
	posts, err := h.service.GetPosts(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Mapping Domain -> DTO Response
	resp := dto.ToPostResponses(posts)

	// Helper response sederhana (bisa dibuat func util terpisah)	
	response.Success(w, http.StatusOK, "Success fetch data from jsonplaceholder", resp)
}