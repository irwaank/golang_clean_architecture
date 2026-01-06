package service

import (
	"context"
	"go_pupuk/internal/domain"
)

type PostService interface {
	GetPosts(ctx context.Context) ([]domain.Post, error)
}

// Struct Private
type postService struct {
	repo domain.PostRepository
}

// Factory
func NewPostService(repo domain.PostRepository) PostService {
	return &postService{
		repo: repo,
	}
}

func (s *postService) GetPosts(ctx context.Context) ([]domain.Post, error) {
	// Di sini bisa ada logic tambahan, misal filtering title tertentu
	return s.repo.FetchAll(ctx)
}