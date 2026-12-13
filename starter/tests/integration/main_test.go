package integration

import (
	"cms-backend/models"
	"cms-backend/routes"
	"flag"
	"fmt"
	"log"
	"os"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var (
	testDB *gorm.DB
	router *gin.Engine
)

func TestMain(m *testing.M) {
	flag.Parse()
	if testing.Short() {
		os.Exit(m.Run())
	}

	setup()
	code := m.Run()
	cleanup()
	os.Exit(code)
}

func setup() {
	gin.SetMode(gin.TestMode)

	// Load .env.test when present; fall back to environment/defaults otherwise.
	_ = godotenv.Load("../../.env.test")

	host := getEnv("TEST_DB_HOST", "127.0.0.1")
	user := getEnv("TEST_DB_USER", "postgres")
	password := getEnv("TEST_DB_PASSWORD", "postgres")
	dbName := getEnv("TEST_DB_NAME", "cms_test")
	port := getEnv("TEST_DB_PORT", "5432")

	dsn := fmt.Sprintf(
		"host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		host, user, password, dbName, port,
	)

	var err error
	testDB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to test database: %v", err)
	}

	if err := testDB.AutoMigrate(&models.Media{}, &models.Page{}, &models.Post{}); err != nil {
		log.Fatalf("Failed to migrate test database: %v", err)
	}

	router = gin.Default()
	routes.InitializeRoutes(router, testDB)
}

func cleanup() {
	if testDB == nil {
		return
	}

	if err := testDB.Exec("DROP TABLE IF EXISTS post_media, posts, media, pages CASCADE").Error; err != nil {
		log.Printf("Failed to drop test tables: %v", err)
	}

	sqlDB, err := testDB.DB()
	if err != nil {
		log.Printf("Failed to get SQL DB handle: %v", err)
		return
	}
	if err := sqlDB.Close(); err != nil {
		log.Printf("Failed to close test database: %v", err)
	}
}

func clearTables() {
	if testDB == nil {
		return
	}

	if err := testDB.Exec("DELETE FROM post_media").Error; err != nil {
		log.Fatalf("Failed to clear post_media table: %v", err)
	}
	if err := testDB.Exec("DELETE FROM posts").Error; err != nil {
		log.Fatalf("Failed to clear posts table: %v", err)
	}
	if err := testDB.Exec("DELETE FROM media").Error; err != nil {
		log.Fatalf("Failed to clear media table: %v", err)
	}
	if err := testDB.Exec("DELETE FROM pages").Error; err != nil {
		log.Fatalf("Failed to clear pages table: %v", err)
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
