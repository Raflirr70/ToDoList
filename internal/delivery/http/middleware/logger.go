package middleware

import (
	"log"
	"time"

	"github.com/gin-gonic/gin"
)

/*
FUNGSI FOLDER delivery/http/middleware/:
Folder ini berisi fungsi 'PENGHADANG / FILTER' yang dieksekusi sebelum request masuk ke Handler
atau setelah response dikirim balik ke client.

CONTOH KASUS PENGGUNAAN:
1. Autentikasi / Otorisasi: Mengecek token JWT di Header `Authorization: Bearer <token>`.
2. CORS (Cross-Origin Resource Sharing): Mengizinkan frontend (React/Vue/Flutter) mengakses API.
3. Logger: Mencatat waktu eksekusi, path endpoint, method HTTP, dan IP client.
4. Recovery: Mencegah server mati / crash jika terjadi panic runtime.
*/

// RequestLogger adalah contoh middleware untuk mencatat log setiap request yang masuk
func RequestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		// Lanjutkan ke handler berikutnya
		c.Next()

		latency := time.Since(startTime)
		statusCode := c.Writer.Status()
		method := c.Request.Method
		path := c.Request.URL.Path

		log.Printf("[API LOG] %s %s | Status: %d | Durasi: %v", method, path, statusCode, latency)
	}
}

// CORSMiddleware mengatur header CORS agar API bisa diakses dari frontend web
func CORSMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, Authorization")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	}
}
