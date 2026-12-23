# laravel-go-notifications

Additional notification channels for [Laravel for Go](https://laravel.com/go),
in one module. Laravel ships mail, SMS, and Slack; this package adds the rest.

| Channel | Route | Configuration | Limit |
| --- | --- | --- | --- |
| Discord | Webhook URL | — | 2,000 characters |
| LINE | LINE user ID (or group/room ID) | `LINE_CHANNEL_ACCESS_TOKEN` | 5,000 characters |
| Telegram | Chat ID | `TELEGRAM_BOT_TOKEN` | 4,096 characters |

## Installation

```shell
go get github.com/invokable/laravel-go-notifications
```

List the package in `bootstrap/app.go`:

```go
package bootstrap

import (
	"github.com/invokable/laravel-go-notifications"

	laravel "go.laravel.com"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{notifications.New()},

		// ...
	}
}
```

To register only some channels, turn fields off:

```go
channels := notifications.New()
channels.Telegram = false
```

## Usage

Add a channel's message to the notification's `Channels`, and implement
the channel's Notifiable interface on the notifiable:

```go
func (n InvoicePaid) Messages(ctx context.Context, user *models.User) (notification.Messages, error) {
	return notification.Messages{
		Channels: []any{
			notifications.DiscordMessage{Content: fmt.Sprintf("Invoice #%d is paid.", n.Invoice.ID)},
			notifications.LineMessage{Text: fmt.Sprintf("Invoice #%d is paid.", n.Invoice.ID)},
		},
	}, nil
}

// models/user.go
func (u User) DiscordWebhookURL() string {
	if u.DiscordWebhook == nil {
		return ""
	}

	return *u.DiscordWebhook
}

func (u User) LineUserID() string {
	if u.LineID == nil {
		return ""
	}

	return *u.LineID
}
```

A channel is included whenever its route method returns a non-empty
string, messages queue like built-in channels, and `Validate` rejects
over-limit messages where the notification is built — see the
[notifications guide](https://github.com/laravel/go-framework/blob/0.x/docs/notifications.md).

Discord messages can carry embeds and file attachments, and arbitrary
webhook options through `With` — Components v2 needs the `flags` option
(`1 << 15`) alongside `components`:

```go
notifications.DiscordMessage{}.With(map[string]any{
	"flags": 1 << 15,
	"components": []any{
		map[string]any{"type": 10, "content": "**AI Credits**: 1234"},
	},
})

notifications.DiscordMessage{Content: "see attached"}.
	Embed(map[string]any{"title": "Report"}).
	File(notifications.DiscordAttachment{Content: csvBytes, Filename: "report.csv"})
```

## License

MIT
