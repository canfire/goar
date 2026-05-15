package dict

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const sampleAppleResp = `[{
  "word": "apple",
  "phonetic": "/ˈæp.əl/",
  "phonetics": [
    {"text": "/ˈæp.əl/", "audio": "https://api.dictionaryapi.dev/media/pronunciations/en/apple-uk.mp3"},
    {"text": "/ˈæp.əl/", "audio": "https://api.dictionaryapi.dev/media/pronunciations/en/apple-us.mp3"}
  ],
  "meanings": [{
    "partOfSpeech": "noun",
    "definitions": [
      {"definition": "A common, round fruit produced by the tree Malus domestica.", "example": "I ate an apple for breakfast."}
    ]
  }]
}]`

func TestClient_Lookup(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/apple" {
			t.Errorf("unexpected path %s", r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(sampleAppleResp))
	}))
	defer srv.Close()

	c := New(WithBaseURL(srv.URL))
	entries, err := c.Lookup(context.Background(), "apple")
	if err != nil {
		t.Fatalf("lookup: %v", err)
	}
	if len(entries) != 1 || entries[0].Word != "apple" {
		t.Fatalf("entries: %+v", entries)
	}
	if FirstPhonetic(entries) != "/ˈæp.əl/" {
		t.Errorf("phonetic: %s", FirstPhonetic(entries))
	}
	usAudio := FirstAudioURL(entries, "us")
	if !strings.HasSuffix(usAudio, "-us.mp3") {
		t.Errorf("us audio: %s", usAudio)
	}
	ukAudio := FirstAudioURL(entries, "uk")
	if !strings.HasSuffix(ukAudio, "-uk.mp3") {
		t.Errorf("uk audio: %s", ukAudio)
	}
}

func TestClient_NotFound(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := New(WithBaseURL(srv.URL))
	_, err := c.Lookup(context.Background(), "qwerasdfzxcv")
	if err != ErrNotFound {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
}

func TestClient_EmptyWord(t *testing.T) {
	c := New()
	_, err := c.Lookup(context.Background(), "  ")
	if err == nil {
		t.Errorf("expected error for empty word")
	}
}
