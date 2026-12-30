package notifications

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"
)

func TestWebhookMessageKeepsArbitraryJSONPayload(t *testing.T) {
	payload := []any{
		map[string]any{"event": "invoice.paid"},
		42,
		"production",
	}
	message := WebhookMessage{Payload: payload}

	if !reflect.DeepEqual(message.Payload, payload) {
		t.Errorf("payload = %#v, want %#v", message.Payload, payload)
	}
}

func TestWebhookSendsJSONWithCustomHeaders(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{})
	type observedRequest struct {
		method      string
		contentType string
		apiKeys     []string
		body        []byte
	}
	requests := make(chan observedRequest, 1)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		requests <- observedRequest{
			method:      r.Method,
			contentType: r.Header.Get("Content-Type"),
			apiKeys:     r.Header.Values("X-Api-Key"),
			body:        body,
		}
	}))
	defer server.Close()

	message := WebhookMessage{Payload: map[string]any{
		"event":      "invoice.paid",
		"invoice_id": 42,
	}}.
		Header("x-api-key", "old-key").
		Header("X-Api-Key", "new-key").
		Header("content-type", "text/plain")

	if err := sendWebhook(client.Context(), server.URL, message); err != nil {
		t.Fatal(err)
	}

	got := <-requests
	if got.method != http.MethodPost {
		t.Errorf("method = %q, want %q", got.method, http.MethodPost)
	}
	if got.contentType != "application/json" {
		t.Errorf("Content-Type = %q, want application/json", got.contentType)
	}
	if len(got.apiKeys) != 1 || got.apiKeys[0] != "new-key" {
		t.Errorf("X-Api-Key values = %q, want [new-key]", got.apiKeys)
	}
	var payload struct {
		Event     string `json:"event"`
		InvoiceID int    `json:"invoice_id"`
	}
	if err := json.Unmarshal(got.body, &payload); err != nil {
		t.Fatalf("decode request body: %v", err)
	}
	if payload.Event != "invoice.paid" || payload.InvoiceID != 42 {
		t.Errorf("payload = %+v, want invoice.paid with invoice_id 42", payload)
	}
}

func TestWebhookSkipsEmptyOrWhitespaceURL(t *testing.T) {
	for _, webhookURL := range []string{"", " \t\n"} {
		if err := sendWebhook(context.Background(), webhookURL, WebhookMessage{}); err != nil {
			t.Errorf("URL %q: %v", webhookURL, err)
		}
	}
}

func TestWebhookReturnsErrorForUnsuccessfulResponse(t *testing.T) {
	client := laraveltest.New(t, laravel.Options{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	defer server.Close()

	if err := sendWebhook(client.Context(), server.URL, WebhookMessage{Payload: map[string]any{}}); err == nil {
		t.Error("want an error for HTTP 502")
	}
}
