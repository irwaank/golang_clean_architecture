package service

import (
	"context"
	"time"

	"go_pupuk/internal/domain"
)

// 1. Service Interface
// Kontrak: Apa saja yang bisa dilakukan oleh Service ini?
// Biasanya interface ini nanti dipakai oleh Handler.
type ExampleService interface {
	Create(ctx context.Context, e *domain.Example) error
	Fetch(ctx context.Context) ([]domain.Example, error)
	GetByUUID(ctx context.Context, uuid string) (domain.Example, error)
}

// 2. Struct Implementasi
type exampleService struct {
	repo           domain.ExampleRepository
	contextTimeout time.Duration // Config timeout default per method
}

// 3. Constructor
// Kita inject Repository Interface ke sini
func NewExampleService(repo domain.ExampleRepository, timeout time.Duration) ExampleService {
	return &exampleService{
		repo:           repo,
		contextTimeout: timeout,
	}
}

// 4. Implementasi Business Logic: Create
func (s *exampleService) Create(ctx context.Context, e *domain.Example) error {
	// A. Context with Timeout
	// Jika proses create memakan waktu > 3 detik (sesuai config),
	// maka "ctx" akan mengirim sinyal cancel ke Repository.
	ctx, cancel := context.WithTimeout(ctx, s.contextTimeout)
	defer cancel()

	// B. Business Logic (Contoh)
	// Misal: Kita ingin memastikan gaji tidak boleh negatif (Logic Bisnis),
	// meskipun validasi format angka sudah dilakukan di Handler.
	if e.Salary.IsNegative() {
		// Di real world, sebaiknya return custom error domain
		// return domain.ErrSalaryNegative
	}

	// C. Call Repository
	// Kita set CreatedAt/UpdatedAt manual di sini (atau bisa di DB via default value)
	e.CreatedAt = time.Now()
	e.UpdatedAt = time.Now()

	err := s.repo.Store(ctx, e)
	if err != nil {
		return err
	}

	return nil
}

// 5. Implementasi Business Logic: Fetch
func (s *exampleService) Fetch(ctx context.Context) ([]domain.Example, error) {
	ctx, cancel := context.WithTimeout(ctx, s.contextTimeout)
	defer cancel()

	examples, err := s.repo.Fetch(ctx)
	if err != nil {
		// Log error jika perlu, atau wrapping error
		return nil, err
	}

	return examples, nil
}

// 6. Implementasi Business Logic: GetByUUID
func (s *exampleService) GetByUUID(ctx context.Context, uuid string) (domain.Example, error) {
	ctx, cancel := context.WithTimeout(ctx, s.contextTimeout)
	defer cancel()

	return s.repo.GetByUUID(ctx, uuid)
}