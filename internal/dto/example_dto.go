package dto

import (
	"github.com/shopspring/decimal"
	"go_pupuk/internal/domain"
)

// 1. REQUEST (Create)
type CreateExampleRequest struct {
	Name          string `json:"name" validate:"required,min=3,max=100"`
	BirthDate     string `json:"birth_date" validate:"required,datetime=2006-01-02"`
	Salary        string `json:"salary" validate:"required,numeric"`
	NumberOfChild int    `json:"number_of_child" validate:"gte=0"`
}

// 2. REQUEST (Update) - Hanya field yang boleh diupdate
type UpdateExampleRequest struct {
	Name      string `json:"name" validate:"required,min=3,max=100"`
	BirthDate string `json:"birth_date" validate:"required,datetime=2006-01-02"`
}

// 3. RESPONSE (Public View) - Memisahkan internal ID dari public
type ExampleResponse struct {
	UUID          string          `json:"id"` // Kita mapping UUID ke field json "id"
	Name          string          `json:"name"`
	BirthDate     string          `json:"birth_date"`
	Salary        decimal.Decimal `json:"salary"`
	NumberOfChild int             `json:"number_of_child"`
}

// Mapper: Domain -> Response DTO
func ToExampleResponse(e domain.Example) ExampleResponse {
	return ExampleResponse{
		UUID:          e.UUID,
		Name:          e.Name,
		BirthDate:     e.BirthDate.Format("2006-01-02"),
		Salary:        e.Salary,
		NumberOfChild: e.NumberOfChild,
	}
}

// Mapper: Domain List -> Response DTO List
func ToExampleResponses(examples []domain.Example) []ExampleResponse {
	var responses []ExampleResponse
	for _, e := range examples {
		responses = append(responses, ToExampleResponse(e))
	}
	return responses
}