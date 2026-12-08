package helper

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)
// DBTX adalah abstraksi database yang dipenuhi baik oleh pgxpool.Pool maupun
// pgx.Tx. Repository menerima tipe ini sehingga query yang sama dapat berjalan
// di luar transaksi maupun di dalam transaksi melalui TxManager.WithTx.
type DBTX interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// TxManager membungkus satu transaksi PostgreSQL. Dipakai service untuk
// menggabungkan beberapa operasi repository menjadi satu unit atomik.
type TxManager struct {
	pool *pgxpool.Pool
}

func NewTxManager(pool *pgxpool.Pool) *TxManager {
	return &TxManager{pool: pool}
}

// WithTx menjalankan fn dalam satu transaksi: commit saat fn mengembalikan nil,
// rollback saat fn mengembalikan error. Pola ini dipakai pemesanan slot dan
// swap agar perubahan bookings, slots, dan outbox terjadi atomik.
func (m *TxManager) WithTx(ctx context.Context, fn func(tx DBTX) error) error {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}
