package notifications

import (
	"strings"
	"testing"
)

func TestValidateLimits(t *testing.T) {
	if err := (DiscordMessage{Content: strings.Repeat("a", 2000)}).Validate(); err != nil {
		t.Errorf("Discord 2000: %v", err)
	}
	if err := (DiscordMessage{Content: strings.Repeat("a", 2001)}).Validate(); err == nil {
		t.Error("Discord 2001: want error")
	}
	if err := (LineMessage{Text: strings.Repeat("a", 5000)}).Validate(); err != nil {
		t.Errorf("LINE 5000: %v", err)
	}
	if err := (LineMessage{Text: strings.Repeat("a", 5001)}).Validate(); err == nil {
		t.Error("LINE 5001: want error")
	}
	if err := (TelegramMessage{Text: strings.Repeat("a", 4096)}).Validate(); err != nil {
		t.Errorf("Telegram 4096: %v", err)
	}
	if err := (TelegramMessage{Text: strings.Repeat("a", 4097)}).Validate(); err == nil {
		t.Error("Telegram 4097: want error")
	}
}
