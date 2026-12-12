package notifications

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/httpclient"
	"go.laravel.com/notification"
)

// TelegramNotifiable receives Telegram notifications at a chat ID.
// Return an empty string to skip the channel.
type TelegramNotifiable interface {
	TelegramChatID() string
}

// TelegramMessage is a Telegram text message, sent through a bot with
// the TELEGRAM_BOT_TOKEN bot token.
type TelegramMessage struct {
	Text string `json:"text"`
	// ParseMode is "MarkdownV2" or "HTML", when the text uses that
	// formatting.
	ParseMode string `json:"parse_mode,omitempty"`
}

// Validate checks the message against Telegram's limits.
func (m TelegramMessage) Validate() error {
	if len([]rune(m.Text)) > 4096 {
		return errors.New("a Telegram message holds at most 4,096 characters")
	}

	return nil
}

func telegramChannel(token string) notification.Channel {
	return notification.NewChannel("telegram", TelegramNotifiable.TelegramChatID,
		func(ctx context.Context, chatID string, message TelegramMessage) error {
			if token == "" {
				return errors.New("TELEGRAM_BOT_TOKEN is not set")
			}

			_, err := httpclient.RedactURL().JSON(map[string]any{
				"chat_id":    chatID,
				"text":       message.Text,
				"parse_mode": message.ParseMode,
			}).EnsureSuccessful().Post(ctx, fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", token))

			return err
		})
}
