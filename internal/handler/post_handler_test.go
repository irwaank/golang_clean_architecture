package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go_pupuk/internal/domain"
	"go_pupuk/internal/handler"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// 1. Mock Service
type MockPostService struct {
	mock.Mock
}

func (m *MockPostService) GetPosts(ctx context.Context) ([]domain.Post, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.Post), args.Error(1)
}

// 2. Test Handler
func TestPostHandler_Fetch_Success(t *testing.T) {
	// Setup
	mockService := new(MockPostService)
	postHandler := handler.NewPostHandler(mockService) // Inject Mock

	// Request Palsu (HTTP GET /posts)
	req, _ := http.NewRequest("GET", "/posts", nil)
	// Response Recorder (Perekam output handler)
	rr := httptest.NewRecorder()

	// Data Dummy dari Service
	dummyPosts := []domain.Post{{ID: 1, Title: "Handler Test"}}
	mockService.On("GetPosts", mock.Anything).Return(dummyPosts, nil)

	// Action: Panggil Handler langsung
	http.HandlerFunc(postHandler.Fetch).ServeHTTP(rr, req)

	// Assert Status Code
	assert.Equal(t, http.StatusOK, rr.Code)

	// Assert Body JSON
	var responseBody map[string]interface{}
	json.Unmarshal(rr.Body.Bytes(), &responseBody)
	
	assert.Equal(t, true, responseBody["status"])
	assert.Equal(t, "Success fetch data from jsonplaceholder", responseBody["message"]) // Sesuaikan dengan text di handler Anda
}

func TestPostHandler_Fetch_Error(t *testing.T) {
	mockService := new(MockPostService)
	postHandler := handler.NewPostHandler(mockService)

	req, _ := http.NewRequest("GET", "/posts", nil)
	rr := httptest.NewRecorder()

	// Service error
	mockService.On("GetPosts", mock.Anything).Return([]domain.Post{}, errors.New("Service Fail"))

	// Action
	http.HandlerFunc(postHandler.Fetch).ServeHTTP(rr, req)

	// Assert
	assert.Equal(t, http.StatusInternalServerError, rr.Code)
}