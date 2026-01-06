package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"go_pupuk/internal/domain"
	"go_pupuk/internal/dto"
	"go_pupuk/internal/service"
	"go_pupuk/pkg/helper"
	"go_pupuk/pkg/response"

	"github.com/go-playground/validator/v10"
	"github.com/shopspring/decimal"
)

// 2. Private Struct Handler
type exampleHandler struct {
	service  service.ExampleService
	validate *validator.Validate
}

// 3. Constructor
func NewExampleHandler(s service.ExampleService) *exampleHandler {
	return &exampleHandler{
		service:  s,
		validate: validator.New(), // Init validator sekali saja
	}
}

// 4. Method: Create (POST /examples)
func (h *exampleHandler) Create(w http.ResponseWriter, r *http.Request) {
	// A. DECODING JSON
	var req dto.CreateExampleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		response.Error(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	// B. VALIDATION (Library go-playground/validator)
	if err := h.validate.Struct(req); err != nil {
		// Di real world, kita perlu parser error validator agar pesan lebih cantik
		validationErrors := helper.FormatValidationError(err)
		response.ErrorWithData(w, http.StatusUnprocessableEntity, "Validation failed", validationErrors)
		return
	}

	// C. MAPPING (DTO -> Domain)
	// Kita perlu parsing manual tipe data kompleks (Decimal & Time)
	salaryDecimal, _ := decimal.NewFromString(req.Salary) // Error sudah dihandle validator "numeric"
	birthDate, _ := time.Parse("2006-01-02", req.BirthDate)

	domainEntity := &domain.Example{
		Name:          req.Name,
		BirthDate:     birthDate,
		Salary:        salaryDecimal,
		NumberOfChild: req.NumberOfChild,
	}

	// D. CALL SERVICE
	// Kita pass r.Context() agar context HTTP request diteruskan ke Service -> Repo -> DB
	if err := h.service.Create(r.Context(), domainEntity); err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	// E. (Map Domain -> DTO Response)
	// Kita kembalikan representasi yang aman (tanpa ID internal database)
	responseDTO := dto.ToExampleResponse(*domainEntity)

	response.Success(w, http.StatusCreated, "Success", responseDTO)
}

// 5. Method: Fetch (GET /examples)
func (h *exampleHandler) Fetch(w http.ResponseWriter, r *http.Request) {
	examples, err := h.service.Fetch(r.Context())
	if err != nil {
		response.Error(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Map List Domain -> List DTO
	responseDTOs := dto.ToExampleResponses(examples)

	response.Success(w, http.StatusOK, "Success", responseDTOs)
}