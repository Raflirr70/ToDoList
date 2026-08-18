package main

import (
	"errors"
	"flag"
	"fmt"
	"log"

	"strconv"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"

	"github.com/Raflirr70/ToDoList.git/internal/config"
)

/*
================================================================================
📌 CLI MIGRATION RUNNER
================================================================================
File ini digunakan untuk menjalankan migrasi database (UP / DOWN / STEP / VERSION)
langsung melalui terminal dengan perintah:

1. Migrasi UP (Jalankan semua migrasi baru):
   go run cmd/migrate/main.go up

2. Migrasi DOWN (Rollback seluruh tabel/migrasi):
   go run cmd/migrate/main.go down

3. Migrasi STEP (Jalankan 1 langkah UP atau DOWN):
   go run cmd/migrate/main.go step 1     (UP 1 migrasi)
   go run cmd/migrate/main.go step -1    (DOWN 1 migrasi)

4. Cek Versi Migrasi Aktif:
   go run cmd/migrate/main.go version

5. Force Version (Jika terjadi status dirty/gagal migrasi):
   go run cmd/migrate/main.go force 1
================================================================================
*/

func main() {
	cfg := config.LoadConfig()
	dsn := cfg.GetPostgresDSN()

	// Path ke folder migrations
	migrationsPath := "file://migrations"

	m, err := migrate.New(migrationsPath, dsn)
	if err != nil {
		log.Fatalf("❌ Gagal menginisialisasi migrasi: %v\n(Pastikan database '%s' sudah dibuat di PostgreSQL dan kredensial di .env sudah benar)", err, cfg.DBName)
	}
	defer m.Close()

	flag.Parse()
	args := flag.Args()

	if len(args) == 0 {
		printUsage()
		return
	}

	command := args[0]

	switch command {
	case "up":
		log.Println("⏳ Menjalankan migrasi UP...")
		if err := m.Up(); err != nil {
			if errors.Is(err, migrate.ErrNoChange) {
				log.Println("✅ Tidak ada perubahan migrasi baru (database sudah up-to-date).")
				return
			}
			log.Fatalf("❌ Gagal menjalankan migrasi UP: %v", err)
		}
		log.Println("🎉 Berhasil menjalankan seluruh migrasi UP!")

	case "down":
		log.Println("⚠️  Menjalankan migrasi DOWN (Rollback)...")
		if err := m.Down(); err != nil {
			if errors.Is(err, migrate.ErrNoChange) {
				log.Println("✅ Database sudah dalam kondisi kosong/awal.")
				return
			}
			log.Fatalf("❌ Gagal menjalankan migrasi DOWN: %v", err)
		}
		log.Println("🎉 Berhasil melakukan rollback (seluruh tabel dihapus).")

	case "step":
		if len(args) < 2 {
			log.Fatalf("❌ Harap masukkan jumlah step (contoh: go run cmd/migrate/main.go step 1 atau -1)")
		}
		n, err := strconv.Atoi(args[1])
		if err != nil {
			log.Fatalf("❌ Parameter step harus berupa angka: %v", err)
		}
		log.Printf("⏳ Menjalankan migrasi step %d...\n", n)
		if err := m.Steps(n); err != nil {
			if errors.Is(err, migrate.ErrNoChange) {
				log.Println("✅ Tidak ada perubahan migrasi.")
				return
			}
			log.Fatalf("❌ Gagal menjalankan migrasi step %d: %v", n, err)
		}
		log.Printf("🎉 Berhasil menjalankan migrasi step %d!\n", n)

	case "version":
		version, dirty, err := m.Version()
		if err != nil {
			if errors.Is(err, migrate.ErrNilVersion) {
				log.Println("ℹ️  Belum ada migrasi yang dijalankan (Version: 0).")
				return
			}
			log.Fatalf("❌ Gagal mendapatkan versi migrasi: %v", err)
		}
		log.Printf("📌 Versi migrasi saat ini: %d (Dirty: %t)\n", version, dirty)

	case "force":
		if len(args) < 2 {
			log.Fatalf("❌ Harap masukkan nomor versi target force (contoh: go run cmd/migrate/main.go force 1)")
		}
		v, err := strconv.Atoi(args[1])
		if err != nil {
			log.Fatalf("❌ Nomor versi harus berupa angka: %v", err)
		}
		if err := m.Force(v); err != nil {
			log.Fatalf("❌ Gagal melakukan force version: %v", err)
		}
		log.Printf("🎉 Berhasil set force version ke: %d\n", v)

	default:
		printUsage()
	}
}

func printUsage() {
	fmt.Print(`
📌 Panduan Perintah CLI Migrasi:
  go run cmd/migrate/main.go up        -> Jalankan seluruh migrasi UP
  go run cmd/migrate/main.go down      -> Rollback seluruh migrasi DOWN
  go run cmd/migrate/main.go step 1    -> Jalankan 1 migrasi UP
  go run cmd/migrate/main.go step -1   -> Jalankan 1 migrasi DOWN
  go run cmd/migrate/main.go version   -> Lihat versi migrasi aktif saat ini
  go run cmd/migrate/main.go force <v> -> Perbaiki status database jika dirty/error
`)
}
