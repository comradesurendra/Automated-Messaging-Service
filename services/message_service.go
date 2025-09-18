package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"automated-messaging-service/data"
	"automated-messaging-service/models"
	"automated-messaging-service/utils"

	"github.com/redis/go-redis/v9"
)

type MessageService interface {
	SendUnsentMessages() error
	GetSentMessages() ([]models.Message, error)
	StartAutomaticSending() error
	StopAutomaticSending() error
	GetAutomaticSendingRedisStatus() (string, error)
}

type messageService struct {
	messageRepo data.MessageRepository
	rdb         *redis.Client
	webhookURL  string
	authSecret  string
	logger      *utils.Logger
}

func NewMessageService(messageRepo data.MessageRepository, rdb *redis.Client, webhookURL string, authSecret string) MessageService {
	return &messageService{
		messageRepo: messageRepo,
		rdb:         rdb,
		webhookURL:  webhookURL,
		authSecret:  authSecret,
		logger:      utils.ServiceLogger,
	}
}

func (s *messageService) SendUnsentMessages() error {
	// Check if we should be running
	status, err := s.GetAutomaticSendingRedisStatus()
	if err != nil {
		s.logger.RedisError("get auto sending status", err)
		return err
	}

	if status != "on" {
		return nil // not running, bail out
	}

	messages, err := s.messageRepo.GetUnsentMessages(2) // grab 2 at a time
	if err != nil {
		s.logger.DatabaseError("get unsent messages", err)
		return err
	}

	if len(messages) == 0 {
		return nil // nothing to do
	}

	// Send each message
	for _, message := range messages {
		err := s.sendSingleMessage(&message)
		if err != nil {
			// TODO: maybe implement retry logic here?
			s.logger.Error("Error sending message %s: %v", message.MessageID, err)
			continue // keep going with other messages
		}
	}

	return nil
}

// sendSingleMessage does the actual webhook call
func (s *messageService) sendSingleMessage(message *models.Message) error {
	s.logger.Debug("Sending message ID %s to target: %s", message.MessageID, message.TargetUser)

	// Build payload
	payload := fmt.Sprintf(`{
		"to": "%s",
		"content": "%s"
	}`, message.TargetUser, message.MsgTemplate)

	s.logger.Debug("Payload: %s", payload)

	// Make the request
	req, err := http.NewRequest("POST", s.webhookURL, strings.NewReader(payload))
	if err != nil {
		s.logger.HTTPError("create HTTP request", err)
		return err
	}

	// Add headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-ins-auth-key", s.authSecret)

	s.logger.Debug("Sending request to: %s", s.webhookURL)

	// Fire the request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		s.logger.HTTPError("send HTTP request", err)
		return err
	}
	defer resp.Body.Close()

	s.logger.Debug("Response status code: %d", resp.StatusCode)

	// Check if it worked (200 or 202 are ok)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		s.logger.Error("Webhook returned unexpected status code: %d", resp.StatusCode)
		return fmt.Errorf("webhook returned status code %d", resp.StatusCode)
	}

	// Try to get the messageId from response
	var webhookResp models.WebhookResponse
	err = json.NewDecoder(resp.Body).Decode(&webhookResp)
	if err != nil {
		s.logger.Error("Failed to decode webhook response: %v", err)
		// Fallback to original ID if webhook doesn't give us one
		webhookResp.MessageID = message.MessageID
	}

	s.logger.Debug("Webhook response messageId: %s", webhookResp.MessageID)

	// Update database
	err = s.messageRepo.MarkAsSent(message.MessageID)
	if err != nil {
		s.logger.DatabaseError("mark message as sent", err)
		return err
	}

	// Cache it in Redis
	ctx := context.Background()
	cacheKey := fmt.Sprintf("sent_message:%s", webhookResp.MessageID)
	cacheValue := fmt.Sprintf("sent_at:%s", time.Now().Format(time.RFC3339))

	err = s.rdb.Set(ctx, cacheKey, cacheValue, 24*time.Hour).Err()
	if err != nil {
		s.logger.RedisError("cache sent message", err)
		// Oh well, at least the message got sent
	}

	s.logger.Debug("Message cached in Redis: %s", cacheKey)
	return nil
}

// GetSentMessages retrieves all successfully sent messages by checking Redis cache and fetching details from database
func (s *messageService) GetSentMessages() ([]models.Message, error) {
	s.logger.Debug("Getting sent messages from cache and database")

	// Get all sent message keys from Redis
	ctx := context.Background()
	keys, err := s.rdb.Keys(ctx, "sent_message:*").Result()
	if err != nil {
		s.logger.RedisError("get sent message keys", err)
		// Fallback to database only
		s.logger.Info("Falling back to database-only query for sent messages")
		return s.messageRepo.GetSentMessages()
	}

	if len(keys) == 0 {
		s.logger.Debug("No sent messages found in cache, checking database")
		return s.messageRepo.GetSentMessages()
	}

	// Extract message IDs from Redis keys and get full details from database
	var sentMessages []models.Message
	s.logger.Debug("Found %d cached message keys, fetching details from database", len(keys))
	for _, key := range keys {
		messageID := strings.TrimPrefix(key, "sent_message:")
		message, err := s.messageRepo.GetByMessageID(messageID)
		if err != nil {
			s.logger.Debug("Message %s found in cache but not in database, skipping", messageID)
			continue
		}
		sentMessages = append(sentMessages, *message)
	}

	s.logger.Info("Found %d sent messages", len(sentMessages))
	return sentMessages, nil
}

// StartAutomaticSending enables automatic message processing by setting Redis status flag to 'on'
func (s *messageService) StartAutomaticSending() error {
	s.logger.Debug("Starting automatic sending")

	ctx := context.Background()
	err := s.rdb.Set(ctx, "auto_sending_status", "on", 0).Err()
	if err != nil {
		s.logger.RedisError("set auto sending status to 'on'", err)
		return err
	}

	s.logger.Info("Auto sending started")
	return nil
}

// StopAutomaticSending disables automatic message processing by setting Redis status flag to 'off'
func (s *messageService) StopAutomaticSending() error {
	s.logger.Debug("Stopping automatic sending")

	ctx := context.Background()
	err := s.rdb.Set(ctx, "auto_sending_status", "off", 0).Err()
	if err != nil {
		s.logger.RedisError("set auto sending status to 'off'", err)
		return err
	}

	s.logger.Info("Auto sending stopped")
	return nil
}

// GetAutomaticSendingRedisStatus retrieves the current auto-sending status from Redis, defaulting to 'on' if not set
func (s *messageService) GetAutomaticSendingRedisStatus() (string, error) {
	ctx := context.Background()
	status, err := s.rdb.Get(ctx, "auto_sending_status").Result()
	if err != nil {
		if err == redis.Nil {
			// Default to "on" if key doesn't exist
			s.logger.Debug("Auto sending status not found, defaulting to 'on'")
			return "on", nil
		}
		s.logger.RedisError("get auto sending status", err)
		return "", err
	}

	s.logger.Debug("Auto sending status: %s", status)
	return status, nil
}
