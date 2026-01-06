package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go_pupuk/internal/domain"
)

// Struct Private (Strict Encapsulation)
type jsonPlaceholderRepository struct {
	client  *http.Client
	baseURL string
}

// Factory
func NewJsonPlaceholderRepository() domain.PostRepository {
	return &jsonPlaceholderRepository{
		// Kita setup http client dengan timeout default agar tidak hang
		client:  &http.Client{Timeout: 5 * time.Second},
		baseURL: "https://jsonplaceholder.typicode.com",
	}
}

func (r *jsonPlaceholderRepository) FetchAll(ctx context.Context) ([]domain.Post, error) {
	// 1. Prepare Request with Context
	// Penting: Context diteruskan agar jika request dibatalkan user, 
	// outgoing request ke API luar juga putus.
	url := fmt.Sprintf("%s/posts", r.baseURL)
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, err
	}

	// 2. Execute Request
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("external api error: %d", resp.StatusCode)
	}

	// 3. Decode Response
	var posts []domain.Post
	if err := json.NewDecoder(resp.Body).Decode(&posts); err != nil {
		return nil, err
	}

	return posts, nil
}