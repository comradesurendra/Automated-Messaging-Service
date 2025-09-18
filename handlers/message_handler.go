package handlers

import (
	"net/http"

	"automated-messaging-service/models"
	"automated-messaging-service/services"
	"automated-messaging-service/utils"

	"github.com/gin-gonic/gin"
)

// MessageHandler handles the HTTP routes
type MessageHandler struct {
	messageService services.MessageService
	logger         *utils.Logger
}

func NewMessageHandler(messageService services.MessageService) *MessageHandler {
	return &MessageHandler{
		messageService: messageService,
		logger:         utils.HandlerLogger,
	}
}

// StartAutomaticSending turns on the message processor
// StartAutomaticSending godoc
// @Summary Start automatic message sending
// @Description Start the automatic message sending process
// @Tags auto-send
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /auto-send/start [post]
func (h *MessageHandler) StartAutomaticSending(c *gin.Context) {
	err := h.messageService.StartAutomaticSending()
	if err != nil {
		h.logger.Error("Failed to start auto-send: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Automatic sending started"})
}

// StopAutomaticSending turns off the processor
// StopAutomaticSending godoc
// @Summary Stop automatic message sending
// @Description Stop the automatic message sending process
// @Tags auto-send
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} map[string]string
// @Failure 401 {object} map[string]string
// @Router /auto-send/stop [post]
func (h *MessageHandler) StopAutomaticSending(c *gin.Context) {
	err := h.messageService.StopAutomaticSending()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Automatic sending stopped"})
}

// GetSentMessages gets sent messages
// GetSentMessages godoc
// @Summary Get list of sent messages
// @Description Get all messages that have been successfully sent (cached in Redis)
// @Tags messages
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {array} models.MessageResponse
// @Failure 401 {object} map[string]string
// @Router /messages/sent [get]
func (h *MessageHandler) GetSentMessages(c *gin.Context) {
	messages, err := h.messageService.GetSentMessages()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	responses := make([]models.MessageResponse, len(messages))
	for i, message := range messages {
		responses[i] = message.ToResponse()
	}

	c.JSON(http.StatusOK, responses)
}
