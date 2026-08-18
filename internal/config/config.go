package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

/*
FUNGSI FOLDER config/:
Mengelola konfigurasi aplikasi, membaca file .env, atau mengambil Environment Variables.
Semua pengaturan seperti PORT server, kredensial PostgreSQL, JWT Secret Key diletakkan di sini.

CONTOH PENGGUNAAN:
Di main.go atau runner migrasi, panggil `cfg := config.LoadConfig()` lalu gunakan `cfg.GetPostgresDSN()`.
*/

type Config struct {
	AppPort   string
	AppEnv    string
	DBHost    string
	DBPort    string
	DBUser    string
	DBPass    string
	DBName    string
	DBSSLMode string
}

// LoadConfig memuat konfigurasi dari file .env (jika ada) dan environment variables.
func LoadConfig() *Config {
	// Membaca file .env secara otomatis jika file tersebut ada
	_ = godotenv.Load()

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	appEnv := os.Getenv("APP_ENV")
	if appEnv == "" {
		appEnv = "development"
	}

	dbHost := os.Getenv("DB_HOST")
	if dbHost == "" {
		dbHost = "localhost"
	}

	dbPort := os.Getenv("DB_PORT")
	if dbPort == "" {
		dbPort = "5432"
	}

	dbUser := os.Getenv("DB_USER")
	if dbUser == "" {
		dbUser = "postgres"
	}

	dbPass := os.Getenv("DB_PASS")
	if dbPass == "" {
		dbPass = "postgres"
	}

	dbName := os.Getenv("DB_NAME")
	if dbName == "" {
		dbName = "todolist_db"
	}

	dbSSLMode := os.Getenv("DB_SSLMODE")
	if dbSSLMode == "" {
		dbSSLMode = "disable"
	}

	return &Config{
		AppPort:   port,
		AppEnv:    appEnv,
		DBHost:    dbHost,
		DBPort:    dbPort,
		DBUser:    dbUser,
		DBPass:    dbPass,
		DBName:    dbName,
		DBSSLMode: dbSSLMode,
	}
}

// GetPostgresDSN menghasilkan string koneksi PostgreSQL URL / DSN.
func (c *Config) GetPostgresDSN() string {
	return fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.DBUser, c.DBPass, c.DBHost, c.DBPort, c.DBName, c.DBSSLMode)
}
