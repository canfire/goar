package words

import (
	"time"

	"gorm.io/gorm"
)

// Service 单词模块的业务逻辑层.
//
// 协调 Repository 和 SRS 算法, 对外提供完整的业务操作.
type Service struct {
	repo *Repository
}

// NewService 构造 Service.
func NewService(db *gorm.DB) *Service {
	return &Service{repo: NewRepository(db)}
}

// ---------- 学习推荐 ----------

// LearnableBatchReq 获取可学新词请求.
type LearnableBatchReq struct {
	Limit int `json:"limit"`
}

// LearnableBatchResp 可学新词响应.
type LearnableBatchResp struct {
	Words []*WordWithMaterial `json:"words"`
}

// WordWithMaterial 单词 + 学习素材.
type WordWithMaterial struct {
	Word      *Word           `json:"word"`
	Images    []*WordImage    `json:"images,omitempty"`
	Sentences []*WordSentence `json:"sentences,omitempty"`
}

// LearnableBatch 获取用户可学的下一批新词, 附带素材.
func (s *Service) LearnableBatch(userID uint, limit int) (*LearnableBatchResp, error) {
	if limit <= 0 {
		limit = 10
	}
	ws, err := s.repo.LearnableWords(userID, limit)
	if err != nil {
		return nil, err
	}
	resp := &LearnableBatchResp{Words: make([]*WordWithMaterial, 0, len(ws))}
	for _, w := range ws {
		wm, err := s.loadMaterial(w)
		if err != nil {
			return nil, err
		}
		resp.Words = append(resp.Words, wm)
	}
	return resp, nil
}

// ---------- 单词详情 ----------

// WordDetail 获取单词详情 + 素材.
func (s *Service) WordDetail(wordID uint) (*WordWithMaterial, error) {
	w, err := s.repo.GetWord(wordID)
	if err != nil {
		return nil, err
	}
	return s.loadMaterial(w)
}

// ---------- 出题 ----------

// QuestionResp 一道选择题.
type QuestionResp struct {
	Target       *WordWithMaterial   `json:"target"`
	Distractors  []*WordWithMaterial `json:"distractors"`
	QuestionType string              `json:"question_type"`
}

// GenerateQuestion 为指定单词生成一道 4 选 1 选择题.
//
// Tier 0: word_to_image (看词选图)
// Tier >= 1: sentence_to_word (看句选词)
func (s *Service) GenerateQuestion(wordID uint) (*QuestionResp, error) {
	w, err := s.repo.GetWord(wordID)
	if err != nil {
		return nil, err
	}
	target, err := s.loadMaterial(w)
	if err != nil {
		return nil, err
	}

	// 确定题型
	qt := QuestionWordToImage
	if w.Tier >= 1 {
		qt = QuestionSentenceToWord
	}

	// 获取干扰项
	dws, err := s.repo.DistractorWords(w, 3)
	if err != nil {
		return nil, err
	}
	distractors := make([]*WordWithMaterial, 0, len(dws))
	for _, dw := range dws {
		dm, err := s.loadMaterial(dw)
		if err != nil {
			return nil, err
		}
		distractors = append(distractors, dm)
	}

	return &QuestionResp{
		Target:       target,
		Distractors:  distractors,
		QuestionType: qt,
	}, nil
}

// ---------- 提交复习 ----------

// SubmitReviewReq 提交复习结果请求.
type SubmitReviewReq struct {
	WordID       uint   `json:"word_id"`
	Correct      bool   `json:"correct"`
	ResponseMs   int    `json:"response_ms"`
	AttemptCount int    `json:"attempt_count"`
	QuestionType string `json:"question_type"`
}

// SubmitReviewResp 提交复习结果响应.
type SubmitReviewResp struct {
	Rating       Rating    `json:"rating"`
	State        string    `json:"state"`
	IntervalDays float64   `json:"interval_days"`
	NextReviewAt time.Time `json:"next_review_at"`
}

// SubmitReview 处理一次复习提交: 推断 Rating → 更新 SRS → 写入进度和日志.
func (s *Service) SubmitReview(userID uint, req *SubmitReviewReq, now time.Time) (*SubmitReviewResp, error) {
	// 1. 推断 Rating
	sig := ResponseSignal{
		Correct:      req.Correct,
		ResponseMs:   req.ResponseMs,
		AttemptCount: req.AttemptCount,
		QuestionType: req.QuestionType,
	}
	rating := InferRating(sig)

	// 2. 获取当前进度
	progress, err := s.repo.GetProgress(userID, req.WordID)
	if err != nil {
		return nil, err
	}

	var oldState SRSState
	if progress == nil {
		oldState = NewSRSState(now)
	} else {
		oldState = SRSState{
			EaseFactor:   progress.EaseFactor,
			IntervalDays: progress.IntervalDays,
			Repetitions:  progress.Repetitions,
			Lapses:       progress.Lapses,
			State:        progress.State,
			NextReviewAt: progress.NextReviewAt,
		}
	}

	// 3. 应用 SRS
	newState := oldState.Apply(rating, now)

	// 4. 更新进度
	correctDelta, wrongDelta := 0, 0
	if req.Correct {
		correctDelta = 1
	} else {
		wrongDelta = 1
	}

	upsert := &UserWordProgress{
		UserID:         userID,
		WordID:         req.WordID,
		State:          newState.State,
		EaseFactor:     newState.EaseFactor,
		IntervalDays:   newState.IntervalDays,
		Repetitions:    newState.Repetitions,
		Lapses:         newState.Lapses,
		NextReviewAt:   newState.NextReviewAt,
		LastReviewedAt: &now,
	}
	if progress != nil {
		upsert.CorrectCount = progress.CorrectCount + correctDelta
		upsert.WrongCount = progress.WrongCount + wrongDelta
	} else {
		upsert.CorrectCount = correctDelta
		upsert.WrongCount = wrongDelta
	}
	if err := s.repo.UpsertProgress(upsert); err != nil {
		return nil, err
	}

	// 5. 写入复习日志
	log := &ReviewLog{
		UserID:         userID,
		WordID:         req.WordID,
		QuestionType:   req.QuestionType,
		Rating:         string(rating),
		Correct:        req.Correct,
		ResponseMs:     req.ResponseMs,
		AttemptCount:   req.AttemptCount,
		IntervalBefore: oldState.IntervalDays,
		IntervalAfter:  newState.IntervalDays,
		EaseBefore:     oldState.EaseFactor,
		EaseAfter:      newState.EaseFactor,
	}
	if err := s.repo.AddReviewLog(log); err != nil {
		return nil, err
	}

	return &SubmitReviewResp{
		Rating:       rating,
		State:        newState.State,
		IntervalDays: newState.IntervalDays,
		NextReviewAt: newState.NextReviewAt,
	}, nil
}

// ---------- 待复习 ----------

// DueReviewResp 待复习词列表响应.
type DueReviewResp struct {
	Words []*WordWithMaterial `json:"words"`
	Total int                 `json:"total"`
}

// DueReviews 获取用户当前到期需要复习的词.
func (s *Service) DueReviews(userID uint, now time.Time, limit int) (*DueReviewResp, error) {
	if limit <= 0 {
		limit = 20
	}
	ws, err := s.repo.DueReviews(userID, now, limit)
	if err != nil {
		return nil, err
	}
	resp := &DueReviewResp{Words: make([]*WordWithMaterial, 0, len(ws)), Total: len(ws)}
	for _, w := range ws {
		wm, err := s.loadMaterial(w)
		if err != nil {
			return nil, err
		}
		resp.Words = append(resp.Words, wm)
	}
	return resp, nil
}

// ---------- 统计 ----------

// Stats 获取用户学习统计.
func (s *Service) Stats(userID uint, now time.Time) (*ProgressStats, error) {
	return s.repo.GetStats(userID, now)
}

// ---------- internal ----------

func (s *Service) loadMaterial(w *Word) (*WordWithMaterial, error) {
	wm := &WordWithMaterial{Word: w}
	if w.Tier == 0 {
		imgs, err := s.repo.ListImages(w.ID)
		if err != nil {
			return nil, err
		}
		wm.Images = imgs
	}
	sents, err := s.repo.ListSentences(w.ID)
	if err != nil {
		return nil, err
	}
	if len(sents) > 0 {
		wm.Sentences = sents
	}
	return wm, nil
}
