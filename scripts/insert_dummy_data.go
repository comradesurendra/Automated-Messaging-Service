package main

import (
	"database/sql"
	"fmt"
	"log"
	"math/rand"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
)

// Quick logger for this script
type Logger struct{}

func (l *Logger) Info(format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	fmt.Printf("[%s] [INFO] [SCRIPT] %s\n", timestamp, message)
}

func (l *Logger) Debug(format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	fmt.Printf("[%s] [DEBUG] [SCRIPT] %s\n", timestamp, message)
}

func (l *Logger) Error(format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	fmt.Printf("[%s] [ERROR] [SCRIPT] %s\n", timestamp, message)
}

func (l *Logger) Fatal(format string, args ...interface{}) {
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	message := fmt.Sprintf(format, args...)
	fmt.Printf("[%s] [FATAL] [SCRIPT] %s\n", timestamp, message)
	log.Fatal(message)
}

var logger = &Logger{}

func main() {
	logger.Info("Starting data insert script")

	// DB connection
	dsn := "host=localhost user=postgres password=postgres dbname=messaging_service port=5432 sslmode=disable"

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		logger.Fatal("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Quick ping
	err = db.Ping()
	if err != nil {
		logger.Fatal("Failed to ping database: %v", err)
	}

	logger.Info("DB connected")

	// Sample target users and message templates
	targetUsers := []string{
		"+905551111111", "+905552222222", "+905553333333", "+905554444444", "+905555555555",
		"+905556666666", "+905557777777", "+905558888888", "+905559999999", "+905550000000",
		"+1234567890", "+9876543210", "+5555555555", "+4444444444", "+3333333333",
		"user1@example.com", "user2@example.com", "user3@example.com", "user4@example.com", "user5@example.com",
	}

	msgTemplates := []string{
		"Welcome to our service! Your account has been created successfully.",
		"Your order #ORDER_ID has been confirmed and is being processed.",
		"Thank you for your purchase! Your item will be shipped soon.",
		"Reminder: Your appointment is scheduled for tomorrow at 10:00 AM.",
		"Special offer: Get 20% off on your next purchase. Use code SAVE20",
		"Your password has been successfully changed. If this wasn't you, please contact support.",
		"Welcome back! We've missed you. Check out our latest features.",
		"Your monthly statement is ready. Please review your account.",
		"Congratulations! You've earned 100 reward points.",
		"Important: Your subscription expires in 7 days. Renew now to continue.",
		"Flash sale! Limited time offer - 50% off selected items.",
		"Your verification code is: 123456. Do not share this with anyone.",
		"Thank you for rating our service. Your feedback helps us improve.",
		"New message from customer support. Please check your account.",
		"Your delivery is out for delivery. Expected arrival: 2-4 PM today.",
		"Security alert: New device login detected from Chrome browser.",
		"Your bill is due on March 15th. Amount: $99.99",
		"Maintenance scheduled for Sunday 2-4 AM. Service may be unavailable.",
		"Happy birthday! Enjoy a special gift on us - 25% off any item.",
		"Your booking #BOOKING_ID has been confirmed for March 20th.",
	}

	// Prepare insert statement
	insertStmt := `
		INSERT INTO messages (message_id, target_user, msg_template, created_at, updated_at, is_sent)
		VALUES ($1, $2, $3, $4, $5, $6)`

	logger.Info("Inserting 100 dummy records...")

	// Insert 100 dummy records
	for i := 1; i <= 100; i++ {
		// Generate unique message ID
		messageID := uuid.New().String()

		// Random target user
		targetUser := targetUsers[rand.Intn(len(targetUsers))]

		// Random message template
		msgTemplate := msgTemplates[rand.Intn(len(msgTemplates))]

		// Random created time (last 7 days)
		createdAt := time.Now().Add(-time.Duration(rand.Intn(7*24)) * time.Hour)
		updatedAt := createdAt

		// Random is_sent status (80% false, 20% true for variety)
		isSent := rand.Float32() < 0.2
		if isSent {
			// If sent, updated_at should be after created_at
			updatedAt = createdAt.Add(time.Duration(rand.Intn(60)) * time.Minute)
		}

		// Execute insert
		_, err := db.Exec(insertStmt, messageID, targetUser, msgTemplate, createdAt, updatedAt, isSent)
		if err != nil {
			logger.Error("Failed to insert record %d: %v", i, err)
			continue
		}

		if i%10 == 0 {
			logger.Debug("Inserted %d records...", i)
		}
	}

	logger.Info("Successfully inserted 100 dummy records!")

	// Show summary
	logger.Info("Generating database summary...")
	var total, sent, unsent int
	err = db.QueryRow("SELECT COUNT(*) FROM messages").Scan(&total)
	if err != nil {
		logger.Error("Failed to get total count: %v", err)
	}

	err = db.QueryRow("SELECT COUNT(*) FROM messages WHERE is_sent = true").Scan(&sent)
	if err != nil {
		logger.Error("Failed to get sent count: %v", err)
	}

	err = db.QueryRow("SELECT COUNT(*) FROM messages WHERE is_sent = false").Scan(&unsent)
	if err != nil {
		logger.Error("Failed to get unsent count: %v", err)
	}

	logger.Info("=== DATABASE SUMMARY ===")
	logger.Info("Total messages: %d", total)
	logger.Info("Sent messages: %d", sent)
	logger.Info("Unsent messages: %d", unsent)
	logger.Info("Script completed successfully!")
}
