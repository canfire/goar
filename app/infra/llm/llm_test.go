package llm

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestChat(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/chat/completions" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		if r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("auth: %s", r.Header.Get("Authorization"))
		}
		resp := ChatResponse{
			ID: "test-id",
			Choices: []Choice{
				{Index: 0, Message: Message{Role: "assistant", Content: "Hello world"}},
			},
			Usage: Usage{PromptTokens: 10, CompletionTokens: 5, TotalTokens: 15},
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	}))
	defer srv.Close()

	c := New("test-key", WithBaseURL(srv.URL))
	reply, err := c.Chat(context.Background(), []Message{
		{Role: "user", Content: "hi"},
	})
	if err != nil {
		t.Fatalf("chat: %v", err)
	}
	if reply != "Hello world" {
		t.Errorf("reply=%s", reply)
	}
}

func TestChat_RequiresKey(t *testing.T) {
	c := New("")
	_, err := c.Chat(context.Background(), []Message{{Role: "user", Content: "hi"}})
	if err == nil {
		t.Errorf("expected error when key is empty")
	}
}

func TestPromptGenerateExamples(t *testing.T) {
	msgs := PromptGenerateExamples("crimson", "adj", []string{"red", "deep", "color"})
	if len(msgs) != 2 {
		t.Fatalf("expected 2 messages, got %d", len(msgs))
	}
	if msgs[0].Role != "system" || msgs[1].Role != "user" {
		t.Errorf("unexpected roles")
	}
}
