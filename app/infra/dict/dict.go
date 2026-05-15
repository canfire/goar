// Package dict 封装 Free Dictionary API (https://dictionaryapi.dev) 客户端.
//
// 用于查询单词的 IPA 音标、词性、英文定义、例句和发音音频 URL.
// 数据来源于 Wiktionary, 完全免费, 无需 API key.
package dict

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// 默认 API 基址.
const defaultBaseURL = "https://api.dictionaryapi.dev/api/v2/entries/en"

// Client Free Dictionary API 客户端.
type Client struct {
	httpClient *http.Client
	baseURL    string
}

// Option 客户端构造选项.
type Option func(*Client)

// WithHTTPClient 替换底层 HTTP 客户端 (单测时注入 mock).
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.httpClient = hc }
}

// WithBaseURL 替换 API 基址 (单测时指向本地 httptest 服务器).
func WithBaseURL(url string) Option {
	return func(c *Client) { c.baseURL = strings.TrimRight(url, "/") }
}

// New 构造客户端.
func New(opts ...Option) *Client {
	c := &Client{
		httpClient: &http.Client{Timeout: 10 * time.Second},
		baseURL:    defaultBaseURL,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Phonetic 音标条目.
type Phonetic struct {
	Text  string `json:"text"`
	Audio string `json:"audio"`
}

// Definition 定义条目.
type Definition struct {
	Definition string `json:"definition"`
	Example    string `json:"example,omitempty"`
}

// Meaning 词义条目, 按词性分组.
type Meaning struct {
	PartOfSpeech string       `json:"partOfSpeech"`
	Definitions  []Definition `json:"definitions"`
}

// Entry 一个单词的字典条目.
type Entry struct {
	Word      string     `json:"word"`
	Phonetic  string     `json:"phonetic"`  // 主音标
	Phonetics []Phonetic `json:"phonetics"` // 全部音标 (可能含多种发音)
	Meanings  []Meaning  `json:"meanings"`
}

// ErrNotFound 单词在字典中不存在.
var ErrNotFound = errors.New("word not found")

// Lookup 查询单词条目.
//
// 单词在字典中不存在时返回 ErrNotFound, 调用方可据此判断是否需要兜底.
func (c *Client) Lookup(ctx context.Context, word string) ([]Entry, error) {
	word = strings.TrimSpace(word)
	if word == "" {
		return nil, errors.New("word is empty")
	}
	url := fmt.Sprintf("%s/%s", c.baseURL, word)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, ErrNotFound
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("dict api status %d: %s", resp.StatusCode, body)
	}

	var entries []Entry
	if err := json.NewDecoder(resp.Body).Decode(&entries); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	if len(entries) == 0 {
		return nil, ErrNotFound
	}
	return entries, nil
}

// FirstAudioURL 从条目中提取首个非空音频 URL.
//
// 优先返回美式发音 (URL 中含 "us"), 次之英式 (含 "uk"), 都没有则取首个.
func FirstAudioURL(entries []Entry, prefer string) string {
	prefer = strings.ToLower(prefer)
	var fallback string
	for _, e := range entries {
		for _, p := range e.Phonetics {
			if p.Audio == "" {
				continue
			}
			lo := strings.ToLower(p.Audio)
			if strings.Contains(lo, "-"+prefer+".") {
				return p.Audio
			}
			if fallback == "" {
				fallback = p.Audio
			}
		}
	}
	return fallback
}

// FirstPhonetic 从条目中提取首个非空 IPA 音标.
func FirstPhonetic(entries []Entry) string {
	for _, e := range entries {
		if e.Phonetic != "" {
			return e.Phonetic
		}
		for _, p := range e.Phonetics {
			if p.Text != "" {
				return p.Text
			}
		}
	}
	return ""
}
