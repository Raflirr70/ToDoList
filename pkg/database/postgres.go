package database

import (
	"database/sql"
	"log"
	"time"

	_ "github.com/lib/pq"

	"github.com/Raflirr70/ToDoList.git/internal/config"
)

// InitPostgres membuka dan memvalidasi koneksi ke database PostgreSQL
func InitPostgres(cfg *config.Config) (*sql.DB, error) {
	dsn := cfg.GetPostgresDSN()
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}

	// Konfigurasi connection pooling
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(5 * time.Minute)

	// Uji koneksi (Ping)
	if err := db.Ping(); err != nil {
		log.Printf("⚠️  Peringatan: Gagal terhubung ke PostgreSQL: %v (Aplikasi akan berjalan dengan mode cadangan jika diperlukan)", err)
		return db, err
	}

	log.Println("✅ Berhasil terhubung ke database PostgreSQL!")
	return db, nil
}
