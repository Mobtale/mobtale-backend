package handlers

import "github.com/Mobtale/mobtale-backend/internal/support/models"

type conversationResponse struct {
	ticketResponse
	Messages []messageResponse `json:"messages"`
}

func newConversationResponse(c models.Conversation) conversationResponse {
	messages := make([]messageResponse, 0, len(c.Messages))
	for _, m := range c.Messages {
		messages = append(messages, newMessageResponse(m))
	}
	return conversationResponse{ticketResponse: newTicketResponse(c.Ticket), Messages: messages}
}
