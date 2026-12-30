package notifications

import (
	"context"
	"strings"

	"go.laravel.com/httpclient"
	"go.laravel.com/notification"
)

// WebhookNotifiable receives webhook notifications at a URL.
// Return an empty string to skip the channel.
type WebhookNotifiable interface {
	WebhookURL() string
}

// WebhookHeader is a custom HTTP header sent with a WebhookMessage.
type WebhookHeader struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

// WebhookMessage is an arbitrary JSON payload with optional HTTP headers.
type WebhookMessage struct {
	Payload any             `json:"payload"`
	Headers []WebhookHeader `json:"headers,omitempty"`
}

// Header adds a custom HTTP header to the message.
func (m WebhookMessage) Header(name, value string) WebhookMessage {
	m.Headers = append(m.Headers, WebhookHeader{Name: name, Value: value})

	return m
}

func webhookChannel() notification.Channel {
	return notification.NewChannel("webhook", WebhookNotifiable.WebhookURL,
		sendWebhook)
}

func sendWebhook(ctx context.Context, webhookURL string, message WebhookMessage) error {
	if strings.TrimSpace(webhookURL) == "" {
		return nil
	}

	client := httpclient.RedactURL()
	for _, header := range message.Headers {
		if strings.EqualFold(header.Name, "Content-Type") {
			continue
		}
		client = client.Header(header.Name, header.Value)
	}

	_, err := client.JSON(message.Payload).EnsureSuccessful().Post(ctx, webhookURL)

	return err
}
