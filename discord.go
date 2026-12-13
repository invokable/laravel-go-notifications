package notifications

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"go.laravel.com/httpclient"
	"go.laravel.com/notification"
)

// DiscordNotifiable receives Discord notifications at a webhook URL.
// Return an empty string to skip the channel.
type DiscordNotifiable interface {
	DiscordWebhookURL() string
}

// DiscordAttachment is a file attached to a DiscordMessage.
type DiscordAttachment struct {
	Content     []byte `json:"content"`
	Filename    string `json:"filename"`
	Description string `json:"description,omitempty"`
	Filetype    string `json:"filetype,omitempty"`
}

// DiscordMessage is a Discord webhook message.
//
// Beyond Content and Username it can carry Embeds and file Attachments,
// and arbitrary webhook options through With. Components v2 needs the
// flags option (1 << 15) alongside components:
//
//	DiscordMessage{}.With(map[string]any{
//		"flags": 1 << 15,
//		"components": []any{
//			map[string]any{"type": 10, "content": "**AI Credits**: 1234"},
//		},
//	})
type DiscordMessage struct {
	Content string `json:"content,omitempty"`
	// Username overrides the webhook's display name for this message.
	Username    string              `json:"username,omitempty"`
	Embeds      []any               `json:"embeds,omitempty"`
	Attachments []DiscordAttachment `json:"attachments,omitempty"`
	// Options are arbitrary webhook options, merged over the fields
	// above. This is how flags, components, avatar_url, tts,
	// allowed_mentions, and anything else Discord accepts gets through.
	Options map[string]any `json:"options,omitempty"`
}

// Embed adds an embed to the message.
func (m DiscordMessage) Embed(embed any) DiscordMessage {
	m.Embeds = append(m.Embeds, embed)

	return m
}

// File attaches a file to the message.
func (m DiscordMessage) File(attachment DiscordAttachment) DiscordMessage {
	m.Attachments = append(m.Attachments, attachment)

	return m
}

// With merges arbitrary webhook options over the message, e.g. flags and
// components for Components v2.
func (m DiscordMessage) With(options map[string]any) DiscordMessage {
	if m.Options == nil {
		m.Options = map[string]any{}
	}
	for key, value := range options {
		m.Options[key] = value
	}

	return m
}

func (m DiscordMessage) isValid() bool {
	if m.Content != "" || len(m.Embeds) > 0 || len(m.Attachments) > 0 {
		return true
	}
	for _, key := range []string{"components", "content", "embeds"} {
		if _, ok := m.Options[key]; ok {
			return true
		}
	}

	return false
}

// payload is the JSON sent to the webhook: the typed fields with the
// arbitrary options merged over them, empty parts left out.
func (m DiscordMessage) payload() map[string]any {
	payload := map[string]any{}

	if m.Content != "" {
		payload["content"] = m.Content
	}
	if m.Username != "" {
		payload["username"] = m.Username
	}
	if len(m.Embeds) > 0 {
		payload["embeds"] = m.Embeds
	}
	if len(m.Attachments) > 0 {
		attachments := make([]any, len(m.Attachments))
		for id, attachment := range m.Attachments {
			attachments[id] = map[string]any{
				"id":          id,
				"description": attachment.Description,
				"filename":    attachment.Filename,
			}
		}
		payload["attachments"] = attachments
	}

	for key, value := range m.Options {
		payload[key] = value
	}

	return payload
}

// Validate checks the message against Discord's limits.
func (m DiscordMessage) Validate() error {
	if !m.isValid() {
		return errors.New("a Discord message needs content, embeds, components, or attachments")
	}
	// Components v2 raises the content limit from 2,000 to 4,000.
	limit := 2000
	if flags, ok := m.Options["flags"].(int); ok && flags&(1<<15) != 0 {
		limit = 4000
	}
	if len([]rune(m.Content)) > limit {
		return fmt.Errorf("a Discord message holds at most %d characters", limit)
	}

	return nil
}

func discordChannel() notification.Channel {
	return notification.NewChannel("discord", DiscordNotifiable.DiscordWebhookURL,
		func(ctx context.Context, webhookURL string, message DiscordMessage) error {
			payload := message.payload()

			// Components only render when the webhook is told to expect them.
			if _, ok := payload["components"]; ok {
				separator := "?"
				if strings.Contains(webhookURL, "?") {
					separator = "&"
				}
				webhookURL += separator + "with_components=true"
			}

			client := httpclient.RedactURL()

			if len(message.Attachments) == 0 {
				_, err := client.JSON(payload).EnsureSuccessful().Post(ctx, webhookURL)

				return err
			}

			// Files go as multipart parts next to the JSON payload.
			encoded, err := json.Marshal(payload)
			if err != nil {
				return err
			}

			client = client.Form(url.Values{"payload_json": {string(encoded)}})
			for id, attachment := range message.Attachments {
				file := httpclient.AttachData(attachment.Content, attachment.Filename)
				if attachment.Filetype != "" {
					file = file.WithMime(attachment.Filetype)
				}
				client = client.Attach(fmt.Sprintf("files[%d]", id), file)
			}

			_, err = client.EnsureSuccessful().Post(ctx, webhookURL)

			return err
		})
}
