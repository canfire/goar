package words

import (
	"time"

	"gorm.io/gorm"
)

// 用户对单词的记忆状态.
const (
	StateNew      = "new"      // 从未学过
	StateLearning = "learning" // 学习中, 短间隔反复练
	StateReview   = "review"   // 已进入间隔复习阶段
	StateMastered = "mastered" // 已稳定掌握 (interval 超过阈值)
)

// SRS 反馈等级 (SM-2).
type Rating string

const (
	RatingAgain Rating = "again" // 完全忘记 / 答错
	RatingHard  Rating = "hard"  // 答对但吃力 / 慢
	RatingGood  Rating = "good"  // 正常答对
	RatingEasy  Rating = "easy"  // 太容易
)

// IsValid 校验 Rating 是否合法.
func (r Rating) IsValid() bool {
	switch r {
	case RatingAgain, RatingHard, RatingGood, RatingEasy:
		return true
	}
	return false
}

// 题型常量.
const (
	QuestionWordToImage    = "word_to_image"    // 看词选图
	QuestionImageToWord    = "image_to_word"    // 看图选词
	QuestionSentenceToWord = "sentence_to_word" // 看句选词
	QuestionWordToSentence = "word_to_sentence" // 看词选句子定义
	QuestionAudioToWord    = "audio_to_word"    // 听音选词
)

// MasteredIntervalDays 进入 mastered 状态所需的最小复习间隔天数.
const MasteredIntervalDays = 21

// UserWordProgress 用户对每个单词的记忆状态 (SRS 核心数据).
//
// 主键: (UserID, WordID), 一个用户对一个词只有一条记录.
type UserWordProgress struct {
	UserID uint `gorm:"column:user_id;not null;primaryKey" json:"user_id"`
	WordID uint `gorm:"column:word_id;not null;primaryKey" json:"word_id"`

	State        string  `gorm:"column:state;type:varchar(16);not null;default:new;index" json:"state"`
	EaseFactor   float64 `gorm:"column:ease_factor;not null;default:2.5" json:"ease_factor"`
	IntervalDays float64 `gorm:"column:interval_days;not null;default:0" json:"interval_days"`
	Repetitions  int     `gorm:"column:repetitions;not null;default:0" json:"repetitions"`
	Lapses       int     `gorm:"column:lapses;not null;default:0" json:"lapses"`

	NextReviewAt   time.Time  `gorm:"column:next_review_at;index" json:"next_review_at"`
	LastReviewedAt *time.Time `gorm:"column:last_reviewed_at" json:"last_reviewed_at,omitempty"`

	CorrectCount int `gorm:"column:correct_count;not null;default:0" json:"correct_count"`
	WrongCount   int `gorm:"column:wrong_count;not null;default:0" json:"wrong_count"`

	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (UserWordProgress) TableName() string { return "user_word_progress" }

// ReviewLog 单次复习记录, 用于历史分析与回滚.
type ReviewLog struct {
	gorm.Model
	UserID         uint    `gorm:"column:user_id;not null;index:idx_review_user_word,priority:1" json:"user_id"`
	WordID         uint    `gorm:"column:word_id;not null;index:idx_review_user_word,priority:2" json:"word_id"`
	QuestionType   string  `gorm:"column:question_type;type:varchar(32)" json:"question_type"`
	Rating         string  `gorm:"column:rating;type:varchar(16);not null" json:"rating"`
	Correct        bool    `gorm:"column:correct;not null" json:"correct"`
	ResponseMs     int     `gorm:"column:response_ms;not null;default:0" json:"response_ms"`
	AttemptCount   int     `gorm:"column:attempt_count;not null;default:1" json:"attempt_count"`
	IntervalBefore float64 `gorm:"column:interval_before" json:"interval_before"`
	IntervalAfter  float64 `gorm:"column:interval_after" json:"interval_after"`
	EaseBefore     float64 `gorm:"column:ease_before" json:"ease_before"`
	EaseAfter      float64 `gorm:"column:ease_after" json:"ease_after"`
}

func (ReviewLog) TableName() string { return "review_logs" }
