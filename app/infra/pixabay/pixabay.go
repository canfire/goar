// Package pixabay 封装 Pixabay 图片搜索 API.
//
// 注册免费 API key: https://pixabay.com/api/docs/
// 限流: 100 次/分钟, 5000 次/小时.
package pixabay

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const defaultBaseURL = "https://pixabay.com/api/"

// Client Pixabay API 客户端.
type Client struct {
	httpClient *http.Client
	apiKey     string
	baseURL    string
}

// Option 客户端构造选项.
type Option func(*Client)

// WithHTTPClient 替换底层 HTTP 客户端.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) { c.httpClient = hc }
}

// WithBaseURL 替换 API 基址 (单测用).
func WithBaseURL(u string) Option {
	return func(c *Client) { c.baseURL = u }
}

// New 构造客户端.
func New(apiKey string, opts ...Option) *Client {
	c := &Client{
		httpClient: &http.Client{Timeout: 15 * time.Second},
		apiKey:     apiKey,
		baseURL:    defaultBaseURL,
	}
	for _, opt := range opts {
		opt(c)
	}
	return c
}

// Image 一张图片的简化结构.
type Image struct {
	ID            int    `json:"id"`
	PageURL       string `json:"pageURL"`
	Tags          string `json:"tags"`
	PreviewURL    string `json:"previewURL"`    // 150px 缩略图
	WebformatURL  string `json:"webformatURL"`  // 640px
	LargeImageURL string `json:"largeImageURL"` // 1280px
	ImageWidth    int    `json:"imageWidth"`
	ImageHeight   int    `json:"imageHeight"`
	User          string `json:"user"`
}

// SearchResult 搜索结果.
type SearchResult struct {
	Total     int     `json:"total"`
	TotalHits int     `json:"totalHits"`
	Hits      []Image `json:"hits"`
}

// SearchOptions 搜索参数.
type SearchOptions struct {
	Query      string // 关键词
	PerPage    int    // 每页数量, 3-200, 默认 20
	SafeSearch bool   // 安全搜索
	ImageType  string // all / photo / illustration / vector, 默认 photo
}

// Search 搜索图片.
func (c *Client) Search(ctx context.Context, opts SearchOptions) (*SearchResult, error) {
	if c.apiKey == "" {
		return nil, errors.New("pixabay api key is empty")
	}
	q := strings.TrimSpace(opts.Query)
	if q == "" {
		return nil, errors.New("query is empty")
	}
	if opts.PerPage <= 0 {
		opts.PerPage = 10
	}
	if opts.PerPage < 3 {
		opts.PerPage = 3
	}
	if opts.ImageType == "" {
		opts.ImageType = "photo"
	}

	params := url.Values{}
	params.Set("key", c.apiKey)
	params.Set("q", q)
	params.Set("per_page", strconv.Itoa(opts.PerPage))
	params.Set("image_type", opts.ImageType)
	if opts.SafeSearch {
		params.Set("safesearch", "true")
	}

	reqURL := c.baseURL + "?" + params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, reqURL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("pixabay status %d: %s", resp.StatusCode, body)
	}
	var result SearchResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode: %w", err)
	}
	return &result, nil
}

// Download 下载指定 URL 的图片到 Reader.
//
// 调用方负责关闭返回的 ReadCloser, 通常配合 Storage.Put 使用.
func (c *Client) Download(ctx context.Context, imageURL string) (io.ReadCloser, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return nil, "", err
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, "", err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, "", fmt.Errorf("download status %d", resp.StatusCode)
	}
	return resp.Body, resp.Header.Get("Content-Type"), nil
}
