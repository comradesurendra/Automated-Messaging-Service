package data

import (
	"database/sql"
	"fmt"
	"time"

	"automated-messaging-service/models"
	"automated-messaging-service/utils"
)

type MessageRepository interface {
	GetUnsentMessages(limit int) ([]models.Message, error)
	GetSentMessages() ([]models.Message, error)
	MarkAsSent(messageID string) error
	GetByMessageID(messageID string) (*models.Message, error)
}

type messageRepository struct {
	db     *sql.DB
	logger *utils.Logger
}

func NewMessageRepository(db *sql.DB) MessageRepository {
	return &messageRepository{
		db:     db,
		logger: utils.DataLogger,
	}
}

func (r *messageRepository) GetUnsentMessages(limit int) ([]models.Message, error) {
	query := `
		SELECT message_id, target_user, msg_template, created_at, updated_at, is_sent
		FROM messages 
		WHERE is_sent = FALSE
		ORDER BY created_at ASC
		LIMIT $1`

	rows, err := r.db.Query(query, limit)
	if err != nil {
		r.logger.DatabaseError("query unsent messages", err)
		return nil, err
	}
	defer rows.Close()

	var messages []models.Message
	for rows.Next() {
		msg := models.Message{}

		err := rows.Scan(
			&msg.MessageID, &msg.TargetUser, &msg.MsgTemplate,
			&msg.CreatedAt, &msg.UpdatedAt, &msg.IsSent)

		if err != nil {
			r.logger.DatabaseError("scan message row", err)
			return nil, err
		}

		messages = append(messages, msg)
	}

	return messages, nil
}

func (r *messageRepository) GetSentMessages() ([]models.Message, error) {
	r.logger.Debug("Getting sent messages")

	query := `
		SELECT message_id, target_user, msg_template, created_at, updated_at, is_sent
		FROM messages 
		WHERE is_sent = TRUE
		ORDER BY updated_at DESC`

	rows, err := r.db.Query(query)
	if err != nil {
		r.logger.DatabaseError("query sent messages", err)
		return nil, err
	}
	defer rows.Close()

	var messages []models.Message
	for rows.Next() {
		msg := models.Message{}

		err := rows.Scan(
			&msg.MessageID, &msg.TargetUser, &msg.MsgTemplate,
			&msg.CreatedAt, &msg.UpdatedAt, &msg.IsSent)

		if err != nil {
			r.logger.DatabaseError("scan message row", err)
			return nil, err
		}

		messages = append(messages, msg)
	}

	r.logger.Debug("Found %d sent messages", len(messages))
	return messages, nil
}

func (r *messageRepository) MarkAsSent(messageID string) error {
	r.logger.Debug("Marking message as sent: %s", messageID)

	query := `
		UPDATE messages 
		SET is_sent = TRUE, updated_at = $1
		WHERE message_id = $2`

	now := time.Now()
	_, err := r.db.Exec(query, now, messageID)
	if err != nil {
		r.logger.DatabaseError("mark message as sent", err)
		return err
	}

	r.logger.Debug("Message marked as sent successfully: %s", messageID)
	return nil
}

func (r *messageRepository) GetByMessageID(messageID string) (*models.Message, error) {
	r.logger.Debug("Getting message by ID: %s", messageID)

	message := &models.Message{}
	query := `
		SELECT message_id, target_user, msg_template, created_at, updated_at, is_sent
		FROM messages 
		WHERE message_id = $1`

	err := r.db.QueryRow(query, messageID).Scan(
		&message.MessageID, &message.TargetUser, &message.MsgTemplate,
		&message.CreatedAt, &message.UpdatedAt, &message.IsSent)

	if err != nil {
		if err == sql.ErrNoRows {
			r.logger.Debug("Message not found with ID: %s", messageID)
			return nil, fmt.Errorf("message not found")
		}
		r.logger.DatabaseError("get message by ID", err)
		return nil, err
	}

	r.logger.Debug("Message found with ID: %s", message.MessageID)
	return message, nil
}
