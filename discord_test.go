package notifications

import "testing"

func TestDiscordValidateRequiresSomethingToSend(t *testing.T) {
	if err := (DiscordMessage{}).Validate(); err == nil {
		t.Error("empty: want error")
	}
	if err := (DiscordMessage{}).Embed(map[string]any{"title": "hi"}).Validate(); err != nil {
		t.Errorf("embed: %v", err)
	}
	message := DiscordMessage{}.With(map[string]any{
		"flags":      1 << 15,
		"components": []any{map[string]any{"type": 10, "content": "hi"}},
	})
	if err := message.Validate(); err != nil {
		t.Errorf("components: %v", err)
	}
}

func TestDiscordPayloadMergesOptions(t *testing.T) {
	message := DiscordMessage{Content: "hello", Username: "bot"}.
		Embed(map[string]any{"title": "hi"}).
		With(map[string]any{"flags": 1 << 15, "content": "overridden"})

	payload := message.payload()

	if payload["content"] != "overridden" {
		t.Errorf("content: %v", payload["content"])
	}
	if payload["username"] != "bot" {
		t.Errorf("username: %v", payload["username"])
	}
	if payload["flags"] != 1<<15 {
		t.Errorf("flags: %v", payload["flags"])
	}
	if _, ok := payload["attachments"]; ok {
		t.Error("attachments should be left out")
	}
}

func TestDiscordPayloadListsAttachmentMetadata(t *testing.T) {
	message := DiscordMessage{}.
		File(DiscordAttachment{Content: []byte("png"), Filename: "chart.png", Description: "a chart"}).
		File(DiscordAttachment{Content: []byte("csv"), Filename: "data.csv"})

	attachments := message.payload()["attachments"].([]any)
	first := attachments[0].(map[string]any)
	second := attachments[1].(map[string]any)

	if first["id"] != 0 || first["filename"] != "chart.png" || first["description"] != "a chart" {
		t.Errorf("first: %v", first)
	}
	if second["id"] != 1 || second["filename"] != "data.csv" {
		t.Errorf("second: %v", second)
	}
}
