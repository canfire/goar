package pixabay

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

const sampleResp = `{
  "total": 100,
  "totalHits": 50,
  "hits": [
    {"id": 1, "pageURL": "https://p/1", "tags": "apple, fruit", "previewURL": "https://p/1_t.jpg", "webformatURL": "https://p/1_w.jpg", "largeImageURL": "https://p/1_l.jpg", "imageWidth": 1920, "imageHeight": 1080, "user": "alice"}
  ]
}`

func TestSearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("key") != "test-key" {
			t.Errorf("key=%s", q.Get("key"))
		}
		if q.Get("q") != "apple" {
			t.Errorf("q=%s", q.Get("q"))
		}
		if q.Get("per_page") != "5" {
			t.Errorf("per_page=%s", q.Get("per_page"))
		}
		if q.Get("safesearch") != "true" {
			t.Errorf("safesearch=%s", q.Get("safesearch"))
		}
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(sampleResp))
	}))
	defer srv.Close()

	c := New("test-key", WithBaseURL(srv.URL))
	result, err := c.Search(context.Background(), SearchOptions{
		Query:      "apple",
		PerPage:    5,
		SafeSearch: true,
	})
	if err != nil {
		t.Fatalf("search: %v", err)
	}
	if len(result.Hits) != 1 || result.Hits[0].ID != 1 {
		t.Fatalf("hits: %+v", result.Hits)
	}
}

func TestSearch_RequiresKey(t *testing.T) {
	c := New("")
	_, err := c.Search(context.Background(), SearchOptions{Query: "apple"})
	if err == nil {
		t.Errorf("expected error when key is empty")
	}
}

func TestSearch_RequiresQuery(t *testing.T) {
	c := New("k")
	_, err := c.Search(context.Background(), SearchOptions{Query: "  "})
	if err == nil {
		t.Errorf("expected error when query is empty")
	}
}
