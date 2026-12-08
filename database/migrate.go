package database

import (
	"context"
	"os"
	"path/filepath"
	"sort"

	"github.com/jackc/pgx/v5/pgxpool"
)
// RunMigrations menjalankan seluruh file .sql di folder dir secara berurutan
// menurut nama. Semua DDL memakai IF NOT EXISTS sehingga aman dieksekusi
// berkali-kali. Dipanggil otomatis dari main.go saat API startup, jadi
// migrasi baru dari anggota lain cukup diletakkan di folder migrations/.
func RunMigrations(ctx context.Context, pool *pgxpool.Pool, dir string) error {
	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil {
		return err
	}
	sort.Strings(files)

	for _, f := range files {
		content, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, string(content)); err != nil {
			return err
		}
	}
	return nil
}
