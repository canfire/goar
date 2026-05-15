package tts

import (
	"context"
	"testing"
)

func TestClient_Available(t *testing.T) {
	c := New()
	if !c.Available() {
		t.Skip("edge-tts not installed, skipping")
	}
}

func TestClient_Synthesize(t *testing.T) {
	c := New()
	if !c.Available() {
		t.Skip("edge-tts not installed, skipping")
	}
	data, err := c.Synthesize(context.Background(), "hello")
	if err != nil {
		t.Fatalf("synthesize: %v", err)
	}
	// MP3 文件以 ID3 tag (0x49 0x44 0x33) 或 MPEG sync word (0xFF 0xFB) 开头
	if len(data) < 100 {
		t.Fatalf("output too small: %d bytes", len(data))
	}
	t.Logf("synthesized %d bytes", len(data))
}

func TestClient_EmptyText(t *testing.T) {
	c := New()
	_, err := c.Synthesize(context.Background(), "")
	if err == nil {
		t.Errorf("expected error for empty text")
	}
}
