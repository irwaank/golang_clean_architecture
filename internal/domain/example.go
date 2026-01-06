package domain

import (
	"context"
	"time"

	"github.com/shopspring/decimal"
)

// 1. ENTITY (Struct)
// Ini merepresentasikan satu baris data di tabel 'examples'.
type Example struct {
	ID            int64           // Internal Key (Auto Increment)
	UUID          string          // Public Key (Random UUID)
	Name          string          
	BirthDate     time.Time       
	Salary        decimal.Decimal // High precision money
	NumberOfChild int             
	CreatedAt     time.Time       
	UpdatedAt     time.Time       
}

// 2. REPOSITORY INTERFACE (Contract)
// Ini adalah aturan main. "Siapapun yang ingin jadi Repository untuk Example,
// dia WAJIB punya method-method ini".
// 
// Note:
// Perhatikan parameter pertama selalu `ctx context.Context`.
// Ini standar wajib di Go untuk menghandle timeout/cancellation database.
type ExampleRepository interface {
	// Fetch mengambil banyak data (bisa ditambah parameter pagination nanti)
	Fetch(ctx context.Context) ([]Example, error)
	
	// GetByUUID mengambil satu data berdasarkan Public ID
	GetByUUID(ctx context.Context, uuid string) (Example, error)
	
	// Store menyimpan data baru
	Store(ctx context.Context, e *Example) error
	
	// Update mengubah data yang sudah ada
	Update(ctx context.Context, e *Example) error
	
	// Delete menghapus data
	Delete(ctx context.Context, uuid string) error
}