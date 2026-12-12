package notifications

import (
	"context"
	"errors"

	"go.laravel.com/httpclient"
	"go.laravel.com/notification"
)

// DiscordNotifiable receives Discord notifications at a webhook URL.
// Return an empty string to skip the channel.
type DiscordNotifiable interface {
	DiscordWebhookURL() string
}

// DiscordMessage is a Discord webhook message.
type DiscordMessage struct {
	Content string `json:"content"`
	// Username overrides the webhook's display name for this message.
	Username string `json:"username,omitempty"`
}

// Validate checks the message against Discord's limits.
func (m DiscordMessage) Validate() error {
	if len([]rune(m.Content)) > 2000 {
		return errors.New("a Discord message holds at most 2,000 characters")
	}

	return nil
}

func discordChannel() notification.Channel {
	return notification.NewChannel("discord", DiscordNotifiable.DiscordWebhookURL,
		func(ctx context.Context, webhookURL string, message DiscordMessage) error {
			_, err := httpclient.RedactURL().JSON(message).EnsureSuccessful().Post(ctx, webhookURL)

			return err
		})
}
