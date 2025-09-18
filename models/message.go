package models

import (
	"time"
)

type Message struct {
	MessageID   string    `json:"message_id"`
	TargetUser  string    `json:"target_user"`
	MsgTemplate string    `json:"msg_template"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	IsSent      bool      `json:"is_sent"`
}

// MessageRequest for creating messages (not used much)
type MessageRequest struct {
	TargetUser  string `json:"target_user" binding:"required"`
	MsgTemplate string `json:"msg_template" binding:"required"`
}

// MessageResponse for API responses
type MessageResponse struct {
	MessageID   string    `json:"message_id"`
	TargetUser  string    `json:"target_user"`
	MsgTemplate string    `json:"msg_template"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	IsSent      bool      `json:"is_sent"`
}

// WebhookResponse from external service
type WebhookResponse struct {
	Message   string `json:"message"`
	MessageID string `json:"messageId"`
}

// AutoSendStatusResponse represents the status response for automatic sending control endpoints
type AutoSendStatusResponse struct {
	Status string `json:"status"`
}

// ToResponse converts Message entity to MessageResponse format for API output
func (m *Message) ToResponse() MessageResponse {
	return MessageResponse{
		MessageID:   m.MessageID,
		TargetUser:  m.TargetUser,
		MsgTemplate: m.MsgTemplate,
		CreatedAt:   m.CreatedAt,
		UpdatedAt:   m.UpdatedAt,
		IsSent:      m.IsSent,
	}
}
