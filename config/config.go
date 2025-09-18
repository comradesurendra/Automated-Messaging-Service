package config

import (
	"automated-messaging-service/utils"
	"database/sql"
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	_ "github.com/lib/pq"
	"github.com/redis/go-redis/v9"
)

// Config holds all application configuration settings loaded from environment variables
type Config struct {
	Port        string
	Environment string
	AuthSecret  string
	WebhookURL  string
	Database    DatabaseConfig
	Redis       RedisConfig
}

// DatabaseConfig contains PostgreSQL connection parameters
type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// RedisConfig contains Redis connection parameters for caching
type RedisConfig struct {
	Host     string
	Port     string
	Password string
	DB       int
}

// Load reads configuration from environment variables with fallback defaults and validates settings
func Load() (*Config, error) {
	// Load .env file if it exists
	godotenv.Load()

	config := &Config{
		Port:        getEnv("PORT", "8080"),
		Environment: getEnv("ENVIRONMENT", "development"),
		AuthSecret:  getEnv("AUTH_SECRET", "INS.me1x9uMcyYGlhKKQVPoc.bO3j9aZwRTOcA2Ywo"),
		WebhookURL:  getEnv("WEBHOOK_URL", "https://webhook.site/19bc4738-2a8a-4c9e-89b6-937fa17c14f5"),
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"),
			DBName:   getEnv("DB_NAME", "messaging_service"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "localhost"),
			Port:     getEnv("REDIS_PORT", "6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvAsInt("REDIS_DB", 0),
		},
	}

	return config, nil
}

func InitDB(cfg *Config) (*sql.DB, error) {
	logger := utils.ConfigLogger

	// Build connection string
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=%s",
		cfg.Database.Host,
		cfg.Database.User,
		cfg.Database.Password,
		cfg.Database.DBName,
		cfg.Database.Port,
		cfg.Database.SSLMode,
	)

	logger.Debug("Connecting to database with DSN: %s", dsn)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		logger.DatabaseError("open database connection", err)
		return nil, err
	}

	// Quick ping test
	err = db.Ping()
	if err != nil {
		logger.DatabaseError("ping database", err)
		return nil, err
	}

	logger.Info("Database connection established successfully")

	// Set up tables
	err = createTables(db)
	if err != nil {
		logger.DatabaseError("create tables", err)
		return nil, err
	}

	return db, nil
}

func createTables(db *sql.DB) error {
	logger := utils.ConfigLogger
	logger.Debug("Creating database tables...")

	// Set up the messages table + indexes
	sql := `
	CREATE TABLE IF NOT EXISTS messages (
		message_id VARCHAR(255) PRIMARY KEY,
		target_user VARCHAR(255) NOT NULL,
		msg_template TEXT NOT NULL,
		created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
		is_sent BOOLEAN DEFAULT FALSE
	);
	
	CREATE INDEX IF NOT EXISTS idx_messages_target_user ON messages(target_user);
	CREATE INDEX IF NOT EXISTS idx_messages_is_sent ON messages(is_sent);
	CREATE INDEX IF NOT EXISTS idx_messages_created_at ON messages(created_at);
	`

	_, err := db.Exec(sql)
	if err != nil {
		logger.DatabaseError("create messages table", err)
		return fmt.Errorf("failed to create messages table: %v", err)
	}

	logger.Info("Database tables created successfully")
	return nil
}

// InitRedis creates and returns a Redis client connection for caching sent messages
func InitRedis(cfg *Config) (*redis.Client, error) {
	rdb := redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", cfg.Redis.Host, cfg.Redis.Port),
		Password: cfg.Redis.Password,
		DB:       cfg.Redis.DB,
	})

	return rdb, nil
}

// getEnv retrieves environment variable value or returns default if not set
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt retrieves environment variable as integer or returns default if invalid/not set
func getEnvAsInt(key string, defaultValue int) int {
	valueStr := getEnv(key, "")
	if value, err := strconv.Atoi(valueStr); err == nil {
		return value
	}
	return defaultValue
}
