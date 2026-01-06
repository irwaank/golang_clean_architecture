package service_test

import (
	"context"
	"errors"
	"testing"

	"go_pupuk/internal/domain"
	"go_pupuk/internal/service"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// 1. Definisikan Mock Repository
// Ini pura-pura jadi PostRepository
type MockPostRepository struct {
	mock.Mock
}

func (m *MockPostRepository) FetchAll(ctx context.Context) ([]domain.Post, error) {
	args := m.Called(ctx)
	// Return args index 0 sebagai []domain.Post, index 1 sebagai error
	return args.Get(0).([]domain.Post), args.Error(1)
}

// 2. Test Function
func TestPostService_GetPosts_Success(t *testing.T) {
	// Setup
	mockRepo := new(MockPostRepository)
	postService := service.NewPostService(mockRepo) // Inject Mock

	// Data Dummy yang diharapkan dari Repo
	dummyPosts := []domain.Post{
		{ID: 1, Title: "Test 1"},
		{ID: 2, Title: "Test 2"},
	}

	// Expectation: "Saya harap FetchAll dipanggil 1x, dan saya akan return dummyPosts"
	mockRepo.On("FetchAll", mock.Anything).Return(dummyPosts, nil)

	// Action
	result, err := postService.GetPosts(context.Background())

	// Assert
	assert.NoError(t, err)           // Error harus nil
	assert.Len(t, result, 2)         // Data harus 2 buah
	assert.Equal(t, "Test 1", result[0].Title)
	
	mockRepo.AssertExpectations(t)   // Pastikan mock benar-benar dipanggil
}

func TestPostService_GetPosts_Error(t *testing.T) {
	mockRepo := new(MockPostRepository)
	postService := service.NewPostService(mockRepo)

	// Expectation: Repo return error
	mockRepo.On("FetchAll", mock.Anything).Return([]domain.Post{}, errors.New("API Down"))

	result, err := postService.GetPosts(context.Background())

	assert.Error(t, err)
	assert.Empty(t, result)
	assert.Equal(t, "API Down", err.Error())
}