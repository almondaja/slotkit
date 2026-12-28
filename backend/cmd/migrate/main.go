package main

// Runner migrasi SlotKit: menjalankan semua file migrations/*.sql berurutan.
// Pakai (dari folder backend):
//   DATABASE_URL=... go run ./cmd/migrate
// Folder migrasi bisa diganti lewat argumen pertama: go run ./cmd/migrate ./migrations

import (
	"context"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/jackc/pgx/v5"
)

func main() {
	url := os.Getenv("DATABASE_URL")
	if url == "" {
		log.Fatal("DATABASE_URL wajib diisi")
	}
	dir := "migrations"
	if len(os.Args) > 1 {
		dir = os.Args[1]
	}
	files, err := filepath.Glob(filepath.Join(dir, "*.sql"))
	if err != nil || len(files) == 0 {
		log.Fatalf("tidak ada file migrasi di %s", dir)
	}
	sort.Strings(files)

	ctx := context.Background()
	cfg, err := pgx.ParseConfig(url)
	if err != nil {
		log.Fatal(err)
	}
	// Simple protocol supaya satu file SQL berisi banyak statement bisa
	// dieksekusi sekaligus.
	cfg.DefaultQueryExecMode = pgx.QueryExecModeSimpleProtocol
	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close(ctx)

	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			log.Fatal(err)
		}
		if strings.TrimSpace(string(b)) == "" {
			continue
		}
		if _, err := conn.Exec(ctx, string(b)); err != nil {
			log.Fatalf("migrasi %s gagal: %v", filepath.Base(f), err)
		}
		log.Printf("migrasi OK: %s", filepath.Base(f))
	}
	log.Println("Semua migrasi selesai.")
}
