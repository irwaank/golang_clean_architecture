package repository

import (
	"context"
	"database/sql"
	"errors"
	
	"go_pupuk/internal/domain"
)

// Struct ini adalah implementasi dari domain.ExampleRepository
// Sifatnya private (huruf kecil), karena kita hanya ingin ini diakses via Factory Function
type postgresExampleRepository struct {
	db *sql.DB
}

// Factory Function (Constructor)
// Mengembalikan interface, bukan struct konkret. Ini kunci Decoupling.
func NewPostgresExampleRepository(db *sql.DB) domain.ExampleRepository {
	return &postgresExampleRepository{
		db: db,
	}
}

// 1. Implementasi Store (Create)
func (r *postgresExampleRepository) Store(ctx context.Context, e *domain.Example) error {
	// Menggunakan RETURNING untuk mendapatkan ID, UUID, dan CreatedAt yang digenerate DB
	query := `
		INSERT INTO examples (name, birth_date, salary, number_of_child)
		VALUES ($1, $2, $3, $4)
		RETURNING id, uuid, created_at, updated_at
	`

	// QueryRowContext digunakan karena kita mengharapkan return value (RETURNING clause)
	// Kita pass 'ctx' agar query ini respect timeout/cancellation
	err := r.db.QueryRowContext(ctx, query,
		e.Name,
		e.BirthDate,
		e.Salary,
		e.NumberOfChild,
	).Scan(&e.ID, &e.UUID, &e.CreatedAt, &e.UpdatedAt)

	if err != nil {
		return err
	}

	return nil
}

// 2. Implementasi Fetch (Read All)
func (r *postgresExampleRepository) Fetch(ctx context.Context) ([]domain.Example, error) {
	query := `SELECT id, uuid, name, birth_date, salary, number_of_child, created_at, updated_at FROM examples`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}
	// PENTING: Defer close rows untuk mencegah memory leak connection
	defer rows.Close()

	var examples []domain.Example

	for rows.Next() {
		var e domain.Example
		// Urutan Scan harus SAMA PERSIS dengan urutan SELECT
		err := rows.Scan(
			&e.ID, &e.UUID, &e.Name, &e.BirthDate, &e.Salary, 
			&e.NumberOfChild, &e.CreatedAt, &e.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		examples = append(examples, e)
	}

	return examples, nil
}

// 3. Implementasi GetByUUID (Read One)
func (r *postgresExampleRepository) GetByUUID(ctx context.Context, uuid string) (domain.Example, error) {
	query := `SELECT id, uuid, name, birth_date, salary, number_of_child, created_at, updated_at FROM examples WHERE uuid = $1`

	var e domain.Example
	err := r.db.QueryRowContext(ctx, query, uuid).Scan(
		&e.ID, &e.UUID, &e.Name, &e.BirthDate, &e.Salary, 
		&e.NumberOfChild, &e.CreatedAt, &e.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			// Best Practice: Return error custom atau nil tergantung kesepakatan
			// Di sini kita kembalikan error "sql.ErrNoRows" asli atau bisa dibungkus error domain
			return domain.Example{}, errors.New("data not found")
		}
		return domain.Example{}, err
	}

	return e, nil
}

// Implementasi Update dan Delete silakan dicoba sebagai latihan (pola mirip Store)
func (r *postgresExampleRepository) Update(ctx context.Context, e *domain.Example) error {
	return nil // Todo
}

func (r *postgresExampleRepository) Delete(ctx context.Context, uuid string) error {
	return nil // Todo
}