// Package admin 提供单词模块的管理后台业务逻辑.
//
// 管理端 API 挂在 /admin/v1/ 前缀下, 需要员工权限.
// 功能: 词库 CRUD、字典查询、图片搜索、TTS 生成、LLM 辅助.
package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/canfire/goar/app/infra/dict"
	"github.com/canfire/goar/app/infra/llm"
	"github.com/canfire/goar/app/infra/pixabay"
	"github.com/canfire/goar/app/infra/storage"
	"github.com/canfire/goar/app/infra/tts"
	"github.com/canfire/goar/app/words"
	"gorm.io/gorm"
)

// Service 管理端业务逻辑.
type Service struct {
	repo    *words.Repository
	db      *gorm.DB
	dict    *dict.Client
	pixabay *pixabay.Client
	tts     *tts.Client
	llm     *llm.Client
	storage storage.Storage
}

// Config 管理端配置.
type Config struct {
	PixabayKey  string
	DeepSeekKey string
	TTSVoice    string // 默认 en-GB-SoniaNeural
	StorageDir  string // 本地存储目录
	PublicURL   string // 静态文件公开 URL 前缀
}

// NewService 构造管理端 Service.
func NewService(db *gorm.DB, cfg Config) (*Service, error) {
	if cfg.TTSVoice == "" {
		cfg.TTSVoice = tts.VoiceEnGBSonia
	}
	if cfg.StorageDir == "" {
		cfg.StorageDir = "./data/storage"
	}
	if cfg.PublicURL == "" {
		cfg.PublicURL = "http://localhost:8080/static"
	}

	st, err := storage.NewLocal(cfg.StorageDir, cfg.PublicURL)
	if err != nil {
		return nil, fmt.Errorf("init storage: %w", err)
	}

	return &Service{
		repo:    words.NewRepository(db),
		db:      db,
		dict:    dict.New(),
		pixabay: pixabay.New(cfg.PixabayKey),
		tts:     tts.New(tts.WithVoice(cfg.TTSVoice)),
		llm:     llm.New(cfg.DeepSeekKey),
		storage: st,
	}, nil
}

// ---------- 字典查询 ----------

// DictLookupResult 字典查询结果.
type DictLookupResult struct {
	Word     string         `json:"word"`
	IPA      string         `json:"ipa"`
	AudioURL string         `json:"audio_url,omitempty"`
	Meanings []dict.Meaning `json:"meanings"`
}

// DictLookup 查询单词的字典信息 (IPA、词性、定义、音频).
func (s *Service) DictLookup(ctx context.Context, word string) (*DictLookupResult, error) {
	entries, err := s.dict.Lookup(ctx, word)
	if err != nil {
		return nil, err
	}
	return &DictLookupResult{
		Word:     word,
		IPA:      dict.FirstPhonetic(entries),
		AudioURL: dict.FirstAudioURL(entries, "uk"),
		Meanings: entries[0].Meanings,
	}, nil
}

// ---------- 图片搜索 ----------

// SearchImages 搜索图片.
func (s *Service) SearchImages(ctx context.Context, query string, perPage int) (*pixabay.SearchResult, error) {
	return s.pixabay.Search(ctx, pixabay.SearchOptions{
		Query:      query,
		PerPage:    perPage,
		SafeSearch: true,
		ImageType:  "photo",
	})
}

// DownloadAndStoreImage 下载图片并存入本地存储.
//
// 返回存储后的公开 URL.
func (s *Service) DownloadAndStoreImage(ctx context.Context, wordID uint, imageURL string) (string, error) {
	resp, err := http.Get(imageURL)
	if err != nil {
		return "", fmt.Errorf("download: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download status %d", resp.StatusCode)
	}

	// 确定扩展名
	ext := ".jpg"
	ct := resp.Header.Get("Content-Type")
	if strings.Contains(ct, "png") {
		ext = ".png"
	} else if strings.Contains(ct, "webp") {
		ext = ".webp"
	}

	key := fmt.Sprintf("words/images/%d/%d%s", wordID, time.Now().UnixMilli(), ext)
	url, err := s.storage.Put(ctx, key, resp.Body, ct)
	if err != nil {
		return "", fmt.Errorf("store: %w", err)
	}
	return url, nil
}

// ---------- TTS ----------

// SynthesizeAndStore 合成语音并存入本地存储.
//
// textType: "word" 或 "sentence", 用于组织存储路径.
func (s *Service) SynthesizeAndStore(ctx context.Context, wordID uint, text, textType string) (string, error) {
	data, err := s.tts.Synthesize(ctx, text)
	if err != nil {
		return "", err
	}
	key := fmt.Sprintf("words/audio/%d/%s_%d.mp3", wordID, textType, time.Now().UnixMilli())
	url, err := s.storage.Put(ctx, key, bytes.NewReader(data), "audio/mpeg")
	if err != nil {
		return "", fmt.Errorf("store audio: %w", err)
	}
	return url, nil
}

// ---------- LLM ----------

// LLMGenerateResult LLM 生成的例句和依赖.
type LLMGenerateResult struct {
	Definition        string   `json:"definition"`
	Sentences         []string `json:"sentences"`
	PrerequisiteWords []string `json:"prerequisite_words"`
}

// GenerateExamples 用 LLM 生成单词的英文定义和例句.
func (s *Service) GenerateExamples(ctx context.Context, word, pos string, knownWords []string) (*LLMGenerateResult, error) {
	msgs := llm.PromptGenerateExamples(word, pos, knownWords)
	reply, err := s.llm.Chat(ctx, msgs)
	if err != nil {
		return nil, err
	}
	// 尝试从回复中解析 JSON
	reply = extractJSON(reply)
	var result LLMGenerateResult
	if err := json.Unmarshal([]byte(reply), &result); err != nil {
		return nil, fmt.Errorf("parse llm response: %w, raw: %s", err, reply)
	}
	return &result, nil
}

// SuggestCategory 用 LLM 建议单词分类.
func (s *Service) SuggestCategory(ctx context.Context, word, pos string) (string, error) {
	msgs := llm.PromptSuggestCategory(word, pos)
	reply, err := s.llm.Chat(ctx, msgs)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(strings.ToLower(reply)), nil
}

// ---------- 词条 CRUD ----------

// CreateWordReq 创建词条请求.
type CreateWordReq struct {
	Text          string          `json:"text"`
	Pos           string          `json:"pos"`
	IPA           string          `json:"ipa"`
	Category      string          `json:"category"`
	Tier          int             `json:"tier"`
	FrequencyRank int             `json:"frequency_rank"`
	ImageURLs     []string        `json:"image_urls"`
	Sentences     []SentenceInput `json:"sentences"`
	PrereqWordIDs []uint          `json:"prereq_word_ids"`
}

// SentenceInput 例句输入.
type SentenceInput struct {
	Sentence     string `json:"sentence"`
	IsDefinition bool   `json:"is_definition"`
}

// CreateWord 创建词条 (含素材和依赖).
func (s *Service) CreateWord(ctx context.Context, req *CreateWordReq) (*words.Word, error) {
	w := &words.Word{
		Text:          req.Text,
		Pos:           req.Pos,
		IPA:           req.IPA,
		Category:      req.Category,
		Tier:          req.Tier,
		FrequencyRank: req.FrequencyRank,
		Status:        words.StatusDraft,
	}
	if err := s.repo.CreateWord(w); err != nil {
		return nil, err
	}

	// 生成单词发音
	if s.tts.Available() {
		audioURL, err := s.SynthesizeAndStore(ctx, w.ID, w.Text, "word")
		if err == nil && audioURL != "" {
			w.AudioURL = audioURL
			s.db.Model(w).Update("audio_url", audioURL)
		}
	}

	// 添加图片
	for i, imgURL := range req.ImageURLs {
		img := &words.WordImage{
			WordID:    w.ID,
			ImageURL:  imgURL,
			Source:    "manual",
			SortOrder: i,
		}
		s.repo.AddImage(img)
	}

	// 添加例句 (含 TTS)
	for i, si := range req.Sentences {
		sent := &words.WordSentence{
			WordID:       w.ID,
			Sentence:     si.Sentence,
			IsDefinition: si.IsDefinition,
			SortOrder:    i,
		}
		if s.tts.Available() {
			audioURL, err := s.SynthesizeAndStore(ctx, w.ID, si.Sentence, "sentence")
			if err == nil {
				sent.AudioURL = audioURL
			}
		}
		s.repo.AddSentence(sent)
	}

	// 设置前置依赖
	if len(req.PrereqWordIDs) > 0 {
		s.repo.SetPrerequisites(w.ID, req.PrereqWordIDs)
	}

	return w, nil
}

// PublishWord 将词条状态改为 published.
func (s *Service) PublishWord(ctx context.Context, wordID uint) error {
	return s.db.Model(&words.Word{}).Where("id = ?", wordID).Update("status", words.StatusPublished).Error
}

// ListWords 分页查询词条列表.
func (s *Service) ListWords(ctx context.Context, status string, offset, limit int) ([]*words.Word, int64, error) {
	if limit <= 0 {
		limit = 20
	}
	var total int64
	q := s.db.Model(&words.Word{})
	if status != "" {
		q = q.Where("status = ?", status)
	}
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var ws []*words.Word
	err := q.Order("tier ASC, frequency_rank ASC").Offset(offset).Limit(limit).Find(&ws).Error
	return ws, total, err
}

// ---------- helpers ----------

// extractJSON 从 LLM 回复中提取 JSON 块 (可能被 markdown 代码块包裹).
func extractJSON(s string) string {
	s = strings.TrimSpace(s)
	if idx := strings.Index(s, "```json"); idx >= 0 {
		s = s[idx+7:]
		if end := strings.Index(s, "```"); end >= 0 {
			s = s[:end]
		}
	} else if idx := strings.Index(s, "```"); idx >= 0 {
		s = s[idx+3:]
		if end := strings.Index(s, "```"); end >= 0 {
			s = s[:end]
		}
	}
	return strings.TrimSpace(s)
}

// DownloadDictAudio 下载字典 API 返回的音频并存入本地.
func (s *Service) DownloadDictAudio(ctx context.Context, wordID uint, audioURL string) (string, error) {
	if audioURL == "" {
		return "", nil
	}
	resp, err := http.Get(audioURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("download audio status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	key := fmt.Sprintf("words/audio/%d/dict_%d.mp3", wordID, time.Now().UnixMilli())
	url, err := s.storage.Put(ctx, key, bytes.NewReader(data), "audio/mpeg")
	if err != nil {
		return "", err
	}
	return url, nil
}
