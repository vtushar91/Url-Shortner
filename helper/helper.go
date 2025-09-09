package helper

import (
	"database/sql"
	"math/rand"
	"net/http"
	"net/url"
	"os"
	"time"
	"url/model"

	"github.com/gin-gonic/gin"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func ShortenURL(c *gin.Context, db *sql.DB) {
	var body model.Url
	if err := c.BindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	if !IsValidURL(body.OriginalUrl) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}
	shortCode := GenerateShortCode(6)
	expiry := ExpiryTime(7)

	// kuch to ho rha h
	query := `
			INSERT INTO urls (original_url, short_code, created_at, expiry_time, clicks)
			VALUES ($1, $2, $3, $4, $5)
		`
	_, err := db.Exec(query, body.OriginalUrl, shortCode, time.Now(), expiry, 0)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "could not save URL"})
		return
	}
	baseURL := os.Getenv("BASE_URL")
	if baseURL == "" {
		baseURL = "http://localhost:8080"
	}
	c.JSON(http.StatusOK, gin.H{
		"original_url": body.OriginalUrl,
		"short_url":    baseURL + "/" + shortCode,
		"expiry_time":  expiry,
	})
}
func RedirectURL(c *gin.Context, db *sql.DB) {
	shortCode := c.Param("short_code")

	var url model.Url
	query := `SELECT id, original_url, short_code, created_at, expiry_time, clicks FROM urls WHERE short_code=$1`
	err := db.QueryRow(query, shortCode).Scan(&url.Id, &url.OriginalUrl, &url.ShortCode, &url.CreatedAt, &url.ExpiryTime, &url.Clicks)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Short URL not found"})
		return
	}

	// Check if expired
	if time.Now().After(url.ExpiryTime) {
		c.JSON(http.StatusGone, gin.H{"error": "URL expired"})
		return
	}

	// Increment clicks
	_, _ = db.Exec("UPDATE urls SET clicks = clicks + 1 WHERE short_code=$1", shortCode)

	// Redirect
	c.Redirect(http.StatusFound, url.OriginalUrl)
}

// Logics
func IsValidURL(input string) bool {
	parsed, err := url.ParseRequestURI(input)
	if err != nil {
		return false
	}
	return parsed.Scheme == "http" || parsed.Scheme == "https"
}
func GenerateShortCode(length int) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}
func ExpiryTime(days int) time.Time {
	return time.Now().Add(time.Hour * 24 * time.Duration(days))
}
