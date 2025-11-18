package google

import (
	"context"
	"encoding/base64"
	"fmt"
	"strings"

	"google.golang.org/api/gmail/v1"
	"google.golang.org/api/option"
)

type GmailService struct {
	service *gmail.Service
	ctx     context.Context
}

type Message struct {
	ID      string
	Subject string
	From    string
	To      string
	Date    string
	Body    string
	Snippet string
}

func NewGmailService() (*GmailService, error) {
	ctx := context.Background()
	client, err := getClient(ctx, gmail.GmailReadonlyScope)
	if err != nil {
		return nil, fmt.Errorf("failed to get client: %w", err)
	}

	srv, err := gmail.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return nil, fmt.Errorf("failed to create gmail service: %w", err)
	}

	return &GmailService{
		service: srv,
		ctx:     ctx,
	}, nil
}

func (gs *GmailService) ListMessages(query string, maxResults int64) ([]Message, error) {
	req := gs.service.Users.Messages.List("me").MaxResults(maxResults)
	if query != "" {
		req = req.Q(query)
	}

	resp, err := req.Do()
	if err != nil {
		return nil, fmt.Errorf("failed to list messages: %w", err)
	}

	messages := make([]Message, 0, len(resp.Messages))
	for _, m := range resp.Messages {
		msg, err := gs.GetMessage(m.Id)
		if err != nil {
			continue // Skip errors for individual messages
		}
		messages = append(messages, *msg)
	}

	return messages, nil
}

func (gs *GmailService) GetMessage(messageID string) (*Message, error) {
	msg, err := gs.service.Users.Messages.Get("me", messageID).Format("full").Do()
	if err != nil {
		return nil, fmt.Errorf("failed to get message: %w", err)
	}

	message := &Message{
		ID:      msg.Id,
		Snippet: msg.Snippet,
	}

	// Extract headers
	for _, header := range msg.Payload.Headers {
		switch header.Name {
		case "Subject":
			message.Subject = header.Value
		case "From":
			message.From = header.Value
		case "To":
			message.To = header.Value
		case "Date":
			message.Date = header.Value
		}
	}

	// Extract body
	if msg.Payload.Body.Size > 0 {
		data, err := base64.URLEncoding.DecodeString(msg.Payload.Body.Data)
		if err == nil {
			message.Body = string(data)
		}
	} else if len(msg.Payload.Parts) > 0 {
		// Try to get text/plain part
		for _, part := range msg.Payload.Parts {
			if part.MimeType == "text/plain" && part.Body.Size > 0 {
				data, err := base64.URLEncoding.DecodeString(part.Body.Data)
				if err == nil {
					message.Body = string(data)
					break
				}
			}
		}
	}

	return message, nil
}

func (gs *GmailService) SearchMessages(query string, maxResults int64) ([]Message, error) {
	return gs.ListMessages(query, maxResults)
}

func (gs *GmailService) GetUnreadMessages(maxResults int64) ([]Message, error) {
	return gs.ListMessages("is:unread", maxResults)
}

func (gs *GmailService) GetMessagesFromLast24Hours(maxResults int64) ([]Message, error) {
	query := "newer_than:1d"
	return gs.ListMessages(query, maxResults)
}

func (gs *GmailService) GetMessagesByLabel(label string, maxResults int64) ([]Message, error) {
	query := fmt.Sprintf("label:%s", label)
	return gs.ListMessages(query, maxResults)
}

// SendMessage sends an email
func (gs *GmailService) SendMessage(to, subject, body string) error {
	message := createMessage(to, subject, body)

	_, err := gs.service.Users.Messages.Send("me", message).Do()
	if err != nil {
		return fmt.Errorf("failed to send message: %w", err)
	}

	return nil
}

func createMessage(to, subject, body string) *gmail.Message {
	messageStr := fmt.Sprintf("To: %s\r\nSubject: %s\r\n\r\n%s", to, subject, body)
	encodedMessage := base64.URLEncoding.EncodeToString([]byte(messageStr))

	return &gmail.Message{
		Raw: strings.ReplaceAll(encodedMessage, "+", "-"),
	}
}
