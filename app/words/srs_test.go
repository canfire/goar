package words

import (
	"math"
	"testing"
	"time"
)

func approxEq(a, b, eps float64) bool { return math.Abs(a-b) < eps }

func TestNewSRSState(t *testing.T) {
	now := time.Now()
	s := NewSRSState(now)
	if s.EaseFactor != initialEaseFactor {
		t.Errorf("expected ease=%.2f, got %.2f", initialEaseFactor, s.EaseFactor)
	}
	if s.State != StateNew {
		t.Errorf("expected state=%s, got %s", StateNew, s.State)
	}
	if s.Repetitions != 0 || s.IntervalDays != 0 {
		t.Errorf("expected zero rep/interval, got %d %.2f", s.Repetitions, s.IntervalDays)
	}
}

func TestApply_FirstGood(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := NewSRSState(now).Apply(RatingGood, now)
	if s.Repetitions != 1 {
		t.Errorf("expected reps=1, got %d", s.Repetitions)
	}
	if !approxEq(s.IntervalDays, 1, 1e-9) {
		t.Errorf("expected interval=1, got %.2f", s.IntervalDays)
	}
	if s.State != StateReview {
		t.Errorf("expected state=review, got %s", s.State)
	}
	expected := now.Add(24 * time.Hour)
	if !s.NextReviewAt.Equal(expected) {
		t.Errorf("expected next=%v, got %v", expected, s.NextReviewAt)
	}
}

func TestApply_TwoGoods(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := NewSRSState(now)
	s = s.Apply(RatingGood, now)
	s = s.Apply(RatingGood, now.Add(24*time.Hour))
	if s.Repetitions != 2 {
		t.Errorf("expected reps=2, got %d", s.Repetitions)
	}
	if !approxEq(s.IntervalDays, 6, 1e-9) {
		t.Errorf("expected interval=6, got %.2f", s.IntervalDays)
	}
}

func TestApply_ThirdGoodGrowsByEase(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := NewSRSState(now)
	s = s.Apply(RatingGood, now)
	s = s.Apply(RatingGood, now)
	s = s.Apply(RatingGood, now)
	// interval = 6 * 2.5 = 15
	if !approxEq(s.IntervalDays, 15, 1e-9) {
		t.Errorf("expected interval=15, got %.2f", s.IntervalDays)
	}
	if s.State != StateReview {
		t.Errorf("expected state=review (15 < 21), got %s", s.State)
	}
}

func TestApply_FourGoodsReachMastered(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := NewSRSState(now)
	for i := 0; i < 4; i++ {
		s = s.Apply(RatingGood, now)
	}
	// 第四次: 15 * 2.5 = 37.5 >= 21
	if s.IntervalDays < MasteredIntervalDays {
		t.Errorf("expected interval >= %d, got %.2f", MasteredIntervalDays, s.IntervalDays)
	}
	if s.State != StateMastered {
		t.Errorf("expected state=mastered, got %s", s.State)
	}
}

func TestApply_AgainResetsAndPenalizesEase(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := NewSRSState(now)
	s = s.Apply(RatingGood, now)
	s = s.Apply(RatingGood, now)
	beforeEase := s.EaseFactor
	s = s.Apply(RatingAgain, now)

	if s.Repetitions != 0 {
		t.Errorf("expected reps reset to 0, got %d", s.Repetitions)
	}
	if s.IntervalDays != 0 {
		t.Errorf("expected interval reset to 0, got %.2f", s.IntervalDays)
	}
	if s.Lapses != 1 {
		t.Errorf("expected lapses=1, got %d", s.Lapses)
	}
	if s.State != StateLearning {
		t.Errorf("expected state=learning, got %s", s.State)
	}
	if s.EaseFactor >= beforeEase {
		t.Errorf("expected ease decreased from %.2f, got %.2f", beforeEase, s.EaseFactor)
	}
	expected := now.Add(learningStepMinutes * time.Minute)
	if !s.NextReviewAt.Equal(expected) {
		t.Errorf("expected next review in %d min, got %v", learningStepMinutes, s.NextReviewAt.Sub(now))
	}
}

func TestApply_HardKeepsRepsButShorterInterval(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := NewSRSState(now)
	s = s.Apply(RatingGood, now)
	s = s.Apply(RatingGood, now) // interval=6, ease=2.5
	beforeEase := s.EaseFactor
	s = s.Apply(RatingHard, now) // base=6, hard => 6 * 1.2 = 7.2
	if !approxEq(s.IntervalDays, 7.2, 1e-9) {
		t.Errorf("expected interval=7.2, got %.2f", s.IntervalDays)
	}
	if s.EaseFactor >= beforeEase {
		t.Errorf("expected ease decreased after Hard, got %.2f from %.2f", s.EaseFactor, beforeEase)
	}
	if s.Repetitions != 3 {
		t.Errorf("expected reps=3, got %d", s.Repetitions)
	}
}

func TestApply_EasyBoostsEaseAndInterval(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := NewSRSState(now)
	s = s.Apply(RatingGood, now)
	s = s.Apply(RatingGood, now)
	beforeEase := s.EaseFactor
	s = s.Apply(RatingEasy, now)
	// base=6, easy => 6 * 2.5 * 1.3 = 19.5 (用 ease 提升后的值: (2.5+0.15) * 1.3 * 6)
	if s.EaseFactor <= beforeEase {
		t.Errorf("expected ease increased after Easy, got %.2f from %.2f", s.EaseFactor, beforeEase)
	}
	// interval 应明显大于 Good 时的 6*2.5=15
	if s.IntervalDays <= 15 {
		t.Errorf("expected interval > 15 after Easy, got %.2f", s.IntervalDays)
	}
}

func TestApply_EaseHasLowerBound(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	s := NewSRSState(now)
	// 多次 Again 把 ease 打到下限
	for i := 0; i < 20; i++ {
		s = s.Apply(RatingAgain, now)
	}
	if s.EaseFactor < minEaseFactor {
		t.Errorf("expected ease >= %.2f, got %.2f", minEaseFactor, s.EaseFactor)
	}
}

func TestInferRating(t *testing.T) {
	cases := []struct {
		name string
		sig  ResponseSignal
		want Rating
	}{
		{"wrong", ResponseSignal{Correct: false, ResponseMs: 1000, AttemptCount: 1, QuestionType: QuestionWordToImage}, RatingAgain},
		{"multi attempt", ResponseSignal{Correct: true, ResponseMs: 1000, AttemptCount: 2, QuestionType: QuestionWordToImage}, RatingHard},
		{"image fast", ResponseSignal{Correct: true, ResponseMs: 1500, AttemptCount: 1, QuestionType: QuestionWordToImage}, RatingEasy},
		{"image normal", ResponseSignal{Correct: true, ResponseMs: 4000, AttemptCount: 1, QuestionType: QuestionWordToImage}, RatingGood},
		{"image slow", ResponseSignal{Correct: true, ResponseMs: 8000, AttemptCount: 1, QuestionType: QuestionWordToImage}, RatingHard},
		{"sentence fast", ResponseSignal{Correct: true, ResponseMs: 4000, AttemptCount: 1, QuestionType: QuestionSentenceToWord}, RatingEasy},
		{"sentence normal", ResponseSignal{Correct: true, ResponseMs: 10000, AttemptCount: 1, QuestionType: QuestionSentenceToWord}, RatingGood},
		{"sentence slow", ResponseSignal{Correct: true, ResponseMs: 20000, AttemptCount: 1, QuestionType: QuestionSentenceToWord}, RatingHard},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := InferRating(c.sig)
			if got != c.want {
				t.Errorf("got %s, want %s", got, c.want)
			}
		})
	}
}
