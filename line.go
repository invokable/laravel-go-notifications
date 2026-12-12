package notifications

import (
	"context"
	"errors"

	"go.laravel.com/httpclient"
	"go.laravel.com/notification"
)

// LineNotifiable receives LINE notifications at a LINE user ID (or a
// group or room ID the channel has joined). Return an empty string to
// skip the channel.
type LineNotifiable interface {
	LineUserID() string
}

// LineMessage is a LINE text message, sent through the Messaging API
// push endpoint with the LINE_CHANNEL_ACCESS_TOKEN channel access token.
type LineMessage struct {
	Text string `json:"text"`
}

// Validate checks the message against LINE's limits.
func (m LineMessage) Validate() error {
	if len([]rune(m.Text)) > 5000 {
		return errors.New("a LINE text message holds at most 5,000 characters")
	}

	return nil
}

func lineChannel(token string) notification.Channel {
	return notification.NewChannel("line", LineNotifiable.LineUserID,
		func(ctx context.Context, userID string, message LineMessage) error {
			if token == "" {
				return errors.New("LINE_CHANNEL_ACCESS_TOKEN is not set")
			}

			_, err := httpclient.Token(token).JSON(map[string]any{
				"to":       userID,
				"messages": []map[string]string{{"type": "text", "text": message.Text}},
			}).EnsureSuccessful().Post(ctx, "https://api.line.me/v2/bot/message/push")

			return err
		})
}
