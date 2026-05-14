package words

import (
	"testing"
	"time"
)

func TestRunSeed(t *testing.T) {
	db := newTestDB(t)
	n, err := RunSeed(db)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	if n != 50 {
		t.Fatalf("expected 50 words seeded, got %d", n)
	}

	// 重复执行应跳过已有词条
	n2, err := RunSeed(db)
	if err != nil {
		t.Fatalf("seed again: %v", err)
	}
	if n2 != 0 {
		t.Fatalf("expected 0 new on re-seed, got %d", n2)
	}
}

func TestFullFlow_SeedToReview(t *testing.T) {
	db := newTestDB(t)
	if _, err := RunSeed(db); err != nil {
		t.Fatalf("seed: %v", err)
	}

	repo := NewRepository(db)
	const userID uint = 1
	now := time.Date(2026, 5, 14, 10, 0, 0, 0, time.UTC)

	// 1. 获取可学词 (全部 tier=0, 无前置, 应返回 10 个)
	learnable, err := repo.LearnableWords(userID, 10)
	if err != nil {
		t.Fatalf("learnable: %v", err)
	}
	if len(learnable) != 10 {
		t.Fatalf("expected 10 learnable, got %d", len(learnable))
	}

	// 2. 模拟学习第一个词: 获取素材
	target := learnable[0]
	imgs, err := repo.ListImages(target.ID)
	if err != nil {
		t.Fatalf("list images: %v", err)
	}
	if len(imgs) == 0 {
		t.Fatalf("expected at least 1 image for %s", target.Text)
	}

	// 3. 获取干扰项
	distractors, err := repo.DistractorWords(target, 3)
	if err != nil {
		t.Fatalf("distractors: %v", err)
	}
	if len(distractors) < 3 {
		t.Fatalf("expected 3 distractors, got %d", len(distractors))
	}

	// 4. 模拟用户答题: 推断 Rating
	sig := ResponseSignal{
		Correct:      true,
		ResponseMs:   3500,
		AttemptCount: 1,
		QuestionType: QuestionWordToImage,
	}
	rating := InferRating(sig)
	if rating != RatingGood {
		t.Fatalf("expected Good for 3500ms image, got %s", rating)
	}

	// 5. 应用 SRS 算法
	state := NewSRSState(now)
	state = state.Apply(rating, now)

	// 6. 写入进度
	progress := &UserWordProgress{
		UserID:       userID,
		WordID:       target.ID,
		State:        state.State,
		EaseFactor:   state.EaseFactor,
		IntervalDays: state.IntervalDays,
		Repetitions:  state.Repetitions,
		Lapses:       state.Lapses,
		NextReviewAt: state.NextReviewAt,
		CorrectCount: 1,
	}
	reviewedAt := now
	progress.LastReviewedAt = &reviewedAt
	if err := repo.UpsertProgress(progress); err != nil {
		t.Fatalf("upsert progress: %v", err)
	}

	// 7. 写入复习日志
	log := &ReviewLog{
		UserID:         userID,
		WordID:         target.ID,
		QuestionType:   QuestionWordToImage,
		Rating:         string(rating),
		Correct:        true,
		ResponseMs:     sig.ResponseMs,
		AttemptCount:   sig.AttemptCount,
		IntervalBefore: 0,
		IntervalAfter:  state.IntervalDays,
		EaseBefore:     initialEaseFactor,
		EaseAfter:      state.EaseFactor,
	}
	if err := repo.AddReviewLog(log); err != nil {
		t.Fatalf("add review log: %v", err)
	}

	// 8. 验证: 该词不再出现在可学列表中
	learnable2, _ := repo.LearnableWords(userID, 10)
	for _, w := range learnable2 {
		if w.ID == target.ID {
			t.Fatalf("word %s should not appear in learnable after progress created", target.Text)
		}
	}

	// 9. 验证: 到期后出现在 DueReviews 中
	futureTime := state.NextReviewAt.Add(1 * time.Hour)
	due, _ := repo.DueReviews(userID, futureTime, 20)
	found := false
	for _, w := range due {
		if w.ID == target.ID {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("word %s should appear in due reviews after interval passed", target.Text)
	}

	// 10. 验证统计
	stats, _ := repo.GetStats(userID, now)
	if stats.ReviewCount != 1 {
		t.Errorf("expected 1 in review, got %d", stats.ReviewCount)
	}
}
