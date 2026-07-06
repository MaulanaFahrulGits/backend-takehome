package db

import (
	"database/sql"
	"embed"
	"fmt"
	"log"
	"os"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	"github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

var DB *sql.DB

//go:embed migrations/*.sql
var migrationFS embed.FS

// InitDB initializes the database connection and runs file-based migrations
func InitDB() {
	dbUser := getEnv("DB_USER", "root")
	dbPass := getEnv("DB_PASSWORD", "abc123")
	dbHost := getEnv("DB_HOST", "db")
	dbPort := getEnv("DB_PORT", "3306")
	dbName := getEnv("DB_NAME", "appdb")

	if dbHost == "db" {
		dbHost = "127.0.0.1"
		dbPort = "3333"
	}

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true", dbUser, dbPass, dbHost, dbPort, dbName)
	log.Printf("Connecting to database DSN: %s:%s@tcp(%s:%s)/%s...", dbUser, "****", dbHost, dbPort, dbName)

	var err error
	for i := 0; i < 15; i++ {
		DB, err = sql.Open("mysql", dsn)
		if err == nil {
			err = DB.Ping()
			if err == nil {
				log.Println("Successfully connected to the database!")
				break
			}
		}
		log.Printf("Database not ready yet (attempt %d/15): %v. Retrying in 2 seconds...", i+1, err)
		time.Sleep(2 * time.Second)
	}

	if err != nil {
		log.Fatalf("Could not connect to the database after retries: %v", err)
	}

	// Set connection pool limits
	DB.SetMaxOpenConns(25)
	DB.SetMaxIdleConns(25)
	DB.SetConnMaxLifetime(5 * time.Minute)

	// Run migrations
	runMigrations()
}

func runMigrations() {
	log.Println("Running database migrations...")

	d, err := iofs.New(migrationFS, "migrations")
	if err != nil {
		log.Fatalf("Failed to create migration source driver: %v", err)
	}

	driver, err := mysql.WithInstance(DB, &mysql.Config{})
	if err != nil {
		log.Fatalf("Failed to create migration db driver: %v", err)
	}

	m, err := migrate.NewWithInstance("iofs", d, "mysql", driver)
	if err != nil {
		log.Fatalf("Failed to create migration instance: %v", err)
	}

	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		log.Fatalf("Migration failed to execute: %v", err)
	}

	log.Println("Database migrations applied successfully!")
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
