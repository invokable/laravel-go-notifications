// Package notifications adds notification channels to a Laravel for Go
// application. Laravel ships mail, SMS, and Slack; this package adds
// Discord, LINE, Telegram, and generic webhooks in one module.
//
// Install it in bootstrap/app.go:
//
//	laravel.Options{
//		Packages: []laravel.Package{notifications.New()},
//		// ...
//	}
//
// Then add a channel's message to a notification's Channels, and
// implement the channel's Notifiable interface on the notifiable to say
// where messages go:
//
//	func (n InvoicePaid) Messages(ctx context.Context, user *models.User) (notification.Messages, error) {
//		return notification.Messages{
//			Channels: []any{
//				notifications.DiscordMessage{Content: "Invoice paid."},
//				notifications.LineMessage{Text: "Invoice paid."},
//				notifications.WebhookMessage{Payload: map[string]any{"event": "invoice.paid"}},
//			},
//		}, nil
//	}
//
// LINE reads LINE_CHANNEL_ACCESS_TOKEN and Telegram reads
// TELEGRAM_BOT_TOKEN from the environment. Webhook has no environment
// configuration. To register only some channels, set the fields of the
// value New returns.
package notifications

import (
	laravel "go.laravel.com"
	"go.laravel.com/notification"
)

// Channels registers this package's notification channels. Install it
// with laravel.Options.Packages.
type Channels struct {
	// Discord registers the discord channel.
	Discord bool
	// Line registers the line channel.
	Line bool
	// Telegram registers the telegram channel.
	Telegram bool
	// Webhook registers the webhook channel.
	Webhook bool
}

// New returns the package with every channel enabled.
func New() *Channels {
	return &Channels{Discord: true, Line: true, Telegram: true, Webhook: true}
}

// Register installs the enabled channels in an application.
func (c *Channels) Register(app *laravel.Registrar) error {
	var channels []notification.Channel

	if c.Discord {
		channels = append(channels, discordChannel())
	}
	if c.Line {
		channels = append(channels, lineChannel(app.Env().String("LINE_CHANNEL_ACCESS_TOKEN", "")))
	}
	if c.Telegram {
		channels = append(channels, telegramChannel(app.Env().String("TELEGRAM_BOT_TOKEN", "")))
	}
	if c.Webhook {
		channels = append(channels, webhookChannel())
	}

	app.NotificationChannels(channels...)

	return nil
}
