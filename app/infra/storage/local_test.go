package storage

import (
	"bytes"
	"context"
	"io"
	"path/filepath"
	"testing"
)

func TestLocal_PutGetURL(t *testing.T) {
	dir := t.TempDir()
	st, err := NewLocal(dir, "http://localhost:8080/static")
	if err != nil {
		t.Fatalf("new local: %v", err)
	}

	ctx := context.Background()
	url, err := st.Put(ctx, "words/audio/1/uk.mp3", bytes.NewReader([]byte("fake-audio")), "audio/mpeg")
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	want := "http://localhost:8080/static/words/audio/1/uk.mp3"
	if url != want {
		t.Errorf("url=%s want %s", url, want)
	}

	rc, err := st.Get(ctx, "words/audio/1/uk.mp3")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer rc.Close()
	data, _ := io.ReadAll(rc)
	if string(data) != "fake-audio" {
		t.Errorf("content mismatch: %s", data)
	}

	// 验证文件确实落到了正确位置
	expectedPath := filepath.Join(dir, "words", "audio", "1", "uk.mp3")
	if _, err := io.ReadAll(rc); err == io.EOF || err == nil {
		// just confirming file exists via path check below
	}
	if _, err := bytesFromFile(expectedPath); err != nil {
		t.Errorf("expected file at %s: %v", expectedPath, err)
	}
}

func TestLocal_Delete(t *testing.T) {
	st, _ := NewLocal(t.TempDir(), "http://localhost")
	ctx := context.Background()
	st.Put(ctx, "a/b.txt", bytes.NewReader([]byte("x")), "text/plain")

	if err := st.Delete(ctx, "a/b.txt"); err != nil {
		t.Fatalf("delete: %v", err)
	}
	// 删除已不存在的对象不报错
	if err := st.Delete(ctx, "a/b.txt"); err != nil {
		t.Errorf("delete missing should be ok, got %v", err)
	}
}

func TestLocal_RejectInvalidKey(t *testing.T) {
	st, _ := NewLocal(t.TempDir(), "http://localhost")
	ctx := context.Background()

	cases := []string{"", "/abs/path", "../escape.txt", "a/../b.txt"}
	for _, key := range cases {
		if _, err := st.Put(ctx, key, bytes.NewReader(nil), ""); err == nil {
			t.Errorf("expected error for key %q", key)
		}
	}
}

func bytesFromFile(p string) ([]byte, error) {
	rc, err := openFile(p)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(rc)
}

// openFile 单独抽出便于在不需要 os 的测试场景替换.
func openFile(p string) (io.ReadCloser, error) {
	return openFS(p)
}
