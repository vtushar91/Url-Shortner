package pg

import (
	"database/sql"
	"log"
	"math/rand"
	"os"
	"time"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
)

func init() {
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: could not load .env file:", err)
	}
	rand.Seed(time.Now().UnixNano())
}
func Pg() (*sql.DB, error) {
	// Load .env file

	connStr := os.Getenv("DB_STRING")
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		return nil, err
	}

	// Check if the connection works
	if err = db.Ping(); err != nil {
		return nil, err
	}

	return db, nil
}
