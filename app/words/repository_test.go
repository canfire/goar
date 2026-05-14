package words

import (
	"testing"
	"time"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// newTestDB 创建一个内存 SQLite 数据库并完成 AutoMigrate.
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		t.Fatalf("open sqlite: %v", err)
	}
	if err := InitDB(db); err != nil {
		t.Fatalf("init db: %v", err)
	}
	return db
}

// mustCreateWord 创建一个发布状态的词条, 失败 t.Fatal.
func mustCreateWord(t *testing.T, repo *Repository, text, pos string, tier int) *Word {
	t.Helper()
	w := &Word{
		Text:   text,
		Pos:    pos,
		Tier:   tier,
		Status: StatusPublished,
	}
	if err := repo.CreateWord(w); err != nil {
		t.Fatalf("create word %s: %v", text, err)
	}
	return w
}

func TestRepository_CreateAndFindWord(t *testing.T) {
	repo := NewRepository(newTestDB(t))
	w := mustCreateWord(t, repo, "apple", PosNoun, 0)

	got, err := repo.FindWordByText("apple", PosNoun)
	if err != nil {
		t.Fatalf("find: %v", err)
	}
	if got == nil || got.ID != w.ID {
		t.Fatalf("expected to find word, got %+v", got)
	}

	// 同 text 不同 pos 应允许并被视为不同词条
	w2 := &Word{Text: "apple", Pos: PosVerb, Status: StatusPublished}
	if err := repo.CreateWord(w2); err != nil {
		t.Fatalf("create same text different pos: %v", err)
	}
	if w2.ID == w.ID {
		t.Fatalf("expected different IDs for different pos")
	}

	// 同 (text, pos) 应被唯一索引拒绝
	dup := &Word{Text: "apple", Pos: PosNoun, Status: StatusPublished}
	if err := repo.CreateWord(dup); err == nil {
		t.Fatalf("expected unique constraint error")
	}
}

func TestRepository_Prerequisites(t *testing.T) {
	repo := NewRepository(newTestDB(t))
	red := mustCreateWord(t, repo, "red", PosAdj, 0)
	deep := mustCreateWord(t, repo, "deep", PosAdj, 0)
	crimson := mustCreateWord(t, repo, "crimson", PosAdj, 1)

	if err := repo.SetPrerequisites(crimson.ID, []uint{red.ID, deep.ID}); err != nil {
		t.Fatalf("set prereqs: %v", err)
	}
	ids, err := repo.ListPrerequisites(crimson.ID)
	if err != nil {
		t.Fatalf("list prereqs: %v", err)
	}
	if len(ids) != 2 {
		t.Fatalf("expected 2 prereqs, got %d", len(ids))
	}

	// 重新设置应该覆盖, 不留残留
	if err := repo.SetPrerequisites(crimson.ID, []uint{red.ID}); err != nil {
		t.Fatalf("reset prereqs: %v", err)
	}
	ids, _ = repo.ListPrerequisites(crimson.ID)
	if len(ids) != 1 || ids[0] != red.ID {
		t.Fatalf("expected only [red], got %v", ids)
	}
}

func TestRepository_LearnableWords_NoPrereq(t *testing.T) {
	repo := NewRepository(newTestDB(t))
	mustCreateWord(t, repo, "apple", PosNoun, 0)
	mustCreateWord(t, repo, "banana", PosNoun, 0)

	// draft 状态的词不应出现
	draft := &Word{Text: "secret", Pos: PosNoun, Status: StatusDraft}
	repo.CreateWord(draft)

	ws, err := repo.LearnableWords(1, 10)
	if err != nil {
		t.Fatalf("learnable: %v", err)
	}
	if len(ws) != 2 {
		t.Fatalf("expected 2 learnable words, got %d", len(ws))
	}
	for _, w := range ws {
		if w.Status != StatusPublished {
			t.Errorf("non-published word leaked: %+v", w)
		}
	}
}

func TestRepository_LearnableWords_BlockedByPrereq(t *testing.T) {
	repo := NewRepository(newTestDB(t))
	red := mustCreateWord(t, repo, "red", PosAdj, 0)
	fruit := mustCreateWord(t, repo, "fruit", PosNoun, 0)
	crimson := mustCreateWord(t, repo, "crimson", PosAdj, 1)
	apple := mustCreateWord(t, repo, "apple", PosNoun, 1)

	if err := repo.SetPrerequisites(crimson.ID, []uint{red.ID}); err != nil {
		t.Fatalf("set prereqs: %v", err)
	}
	if err := repo.SetPrerequisites(apple.ID, []uint{red.ID, fruit.ID}); err != nil {
		t.Fatalf("set prereqs: %v", err)
	}

	const userID uint = 1
	now := time.Now()

	// 初始状态: 用户什么都没学, 只能学无前置的 red 和 fruit
	ws, _ := repo.LearnableWords(userID, 10)
	if len(ws) != 2 {
		t.Fatalf("expected 2 learnable (red, fruit), got %d: %+v", len(ws), ws)
	}

	// 模拟用户掌握了 red 但没掌握 fruit
	masterFor(t, repo, userID, red.ID, now)

	// 现在 crimson 解锁 (前置 red 已 mastered), apple 仍被锁
	ws, _ = repo.LearnableWords(userID, 10)
	gotIDs := wordIDSet(ws)
	if !gotIDs[fruit.ID] {
		t.Errorf("expected fruit still learnable, got %v", gotIDs)
	}
	if !gotIDs[crimson.ID] {
		t.Errorf("expected crimson now unlocked, got %v", gotIDs)
	}
	if gotIDs[apple.ID] {
		t.Errorf("expected apple still blocked (fruit not mastered), got %v", gotIDs)
	}
	if gotIDs[red.ID] {
		t.Errorf("expected red excluded (already mastered), got %v", gotIDs)
	}

	// 用户继续掌握 fruit, apple 解锁
	masterFor(t, repo, userID, fruit.ID, now)
	ws, _ = repo.LearnableWords(userID, 10)
	gotIDs = wordIDSet(ws)
	if !gotIDs[apple.ID] {
		t.Errorf("expected apple unlocked after mastering fruit, got %v", gotIDs)
	}
}

func TestRepository_LearnableWords_OnlyMasteredUnblocks(t *testing.T) {
	repo := NewRepository(newTestDB(t))
	red := mustCreateWord(t, repo, "red", PosAdj, 0)
	crimson := mustCreateWord(t, repo, "crimson", PosAdj, 1)
	repo.SetPrerequisites(crimson.ID, []uint{red.ID})

	const userID uint = 1
	now := time.Now()

	// 用户对 red 处于 review 状态 (未 mastered), crimson 不应解锁
	repo.UpsertProgress(&UserWordProgress{
		UserID: userID, WordID: red.ID,
		State: StateReview, EaseFactor: 2.5, IntervalDays: 6, Repetitions: 2,
		NextReviewAt: now.Add(6 * 24 * time.Hour),
	})
	ws, _ := repo.LearnableWords(userID, 10)
	for _, w := range ws {
		if w.ID == crimson.ID {
			t.Fatalf("crimson should not unlock when prereq is only review state")
		}
	}
}

func TestRepository_DueReviews(t *testing.T) {
	repo := NewRepository(newTestDB(t))
	now := time.Date(2026, 5, 14, 12, 0, 0, 0, time.UTC)
	const userID uint = 1

	apple := mustCreateWord(t, repo, "apple", PosNoun, 0)
	banana := mustCreateWord(t, repo, "banana", PosNoun, 0)
	cherry := mustCreateWord(t, repo, "cherry", PosNoun, 0)

	// apple: 已到期
	repo.UpsertProgress(&UserWordProgress{
		UserID: userID, WordID: apple.ID,
		State: StateReview, IntervalDays: 1, Repetitions: 1, EaseFactor: 2.5,
		NextReviewAt: now.Add(-1 * time.Hour),
	})
	// banana: 还没到期
	repo.UpsertProgress(&UserWordProgress{
		UserID: userID, WordID: banana.ID,
		State: StateReview, IntervalDays: 6, Repetitions: 2, EaseFactor: 2.5,
		NextReviewAt: now.Add(72 * time.Hour),
	})
	// cherry: new 状态不应出现在 due review 中
	repo.UpsertProgress(&UserWordProgress{
		UserID: userID, WordID: cherry.ID,
		State: StateNew, EaseFactor: 2.5,
		NextReviewAt: now.Add(-24 * time.Hour),
	})

	due, err := repo.DueReviews(userID, now, 20)
	if err != nil {
		t.Fatalf("due: %v", err)
	}
	if len(due) != 1 || due[0].ID != apple.ID {
		t.Fatalf("expected only apple due, got %+v", due)
	}
}

func TestRepository_DistractorWords(t *testing.T) {
	repo := NewRepository(newTestDB(t))
	apple := &Word{Text: "apple", Pos: PosNoun, Category: "fruit", Status: StatusPublished}
	repo.CreateWord(apple)

	// 同类干扰候选
	for _, t2 := range []string{"banana", "cherry", "orange", "pear"} {
		repo.CreateWord(&Word{Text: t2, Pos: PosNoun, Category: "fruit", Status: StatusPublished})
	}
	// 不同类同 pos
	repo.CreateWord(&Word{Text: "dog", Pos: PosNoun, Category: "animal", Status: StatusPublished})
	// 不同 pos
	repo.CreateWord(&Word{Text: "run", Pos: PosVerb, Category: "fruit", Status: StatusPublished})
	// draft 不应被选
	repo.CreateWord(&Word{Text: "secret", Pos: PosNoun, Category: "fruit", Status: StatusDraft})

	got, err := repo.DistractorWords(apple, 3)
	if err != nil {
		t.Fatalf("distractors: %v", err)
	}
	if len(got) != 3 {
		t.Fatalf("expected 3 distractors, got %d", len(got))
	}
	for _, w := range got {
		if w.ID == apple.ID {
			t.Errorf("distractor must not be the target itself")
		}
		if w.Pos != PosNoun {
			t.Errorf("distractor pos must match target, got %s", w.Pos)
		}
		if w.Status != StatusPublished {
			t.Errorf("distractor must be published, got %s", w.Status)
		}
	}
}

func TestRepository_DistractorWords_FallbackWhenScarce(t *testing.T) {
	repo := NewRepository(newTestDB(t))
	apple := &Word{Text: "apple", Pos: PosNoun, Category: "fruit", Status: StatusPublished}
	repo.CreateWord(apple)
	// 同类只有 1 个候选, 不够 3 个
	repo.CreateWord(&Word{Text: "banana", Pos: PosNoun, Category: "fruit", Status: StatusPublished})
	// 不同类同 pos 的退化候选
	repo.CreateWord(&Word{Text: "dog", Pos: PosNoun, Category: "animal", Status: StatusPublished})
	repo.CreateWord(&Word{Text: "house", Pos: PosNoun, Category: "place", Status: StatusPublished})

	got, _ := repo.DistractorWords(apple, 3)
	if len(got) != 3 {
		t.Fatalf("expected 3 with fallback, got %d", len(got))
	}
}

func TestRepository_GetStats(t *testing.T) {
	repo := NewRepository(newTestDB(t))
	now := time.Date(2026, 5, 14, 12, 0, 0, 0, time.UTC)
	const userID uint = 1

	w1 := mustCreateWord(t, repo, "a", PosNoun, 0)
	w2 := mustCreateWord(t, repo, "b", PosNoun, 0)
	w3 := mustCreateWord(t, repo, "c", PosNoun, 0)
	w4 := mustCreateWord(t, repo, "d", PosNoun, 0)

	// w1 mastered (今天到期)
	repo.UpsertProgress(&UserWordProgress{
		UserID: userID, WordID: w1.ID, State: StateMastered, EaseFactor: 2.5,
		IntervalDays: 30, Repetitions: 5, NextReviewAt: now.Add(2 * time.Hour),
	})
	// w2 review, 今天到期
	repo.UpsertProgress(&UserWordProgress{
		UserID: userID, WordID: w2.ID, State: StateReview, EaseFactor: 2.5,
		IntervalDays: 6, Repetitions: 2, NextReviewAt: now.Add(-1 * time.Hour),
	})
	// w3 learning, 不在今天
	repo.UpsertProgress(&UserWordProgress{
		UserID: userID, WordID: w3.ID, State: StateLearning, EaseFactor: 2.5,
		IntervalDays: 0, Repetitions: 0, NextReviewAt: now.Add(48 * time.Hour),
	})
	// w4 review, 不在今天
	repo.UpsertProgress(&UserWordProgress{
		UserID: userID, WordID: w4.ID, State: StateReview, EaseFactor: 2.5,
		IntervalDays: 6, Repetitions: 2, NextReviewAt: now.Add(72 * time.Hour),
	})

	stats, err := repo.GetStats(userID, now)
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if stats.MasteredCount != 1 {
		t.Errorf("mastered=%d want 1", stats.MasteredCount)
	}
	if stats.ReviewCount != 2 {
		t.Errorf("review=%d want 2", stats.ReviewCount)
	}
	if stats.LearningCount != 1 {
		t.Errorf("learning=%d want 1", stats.LearningCount)
	}
	// 今日到期: w1, w2 各算 1
	if stats.DueTodayCount != 2 {
		t.Errorf("due today=%d want 2", stats.DueTodayCount)
	}
}

// ---------- helpers ----------

func masterFor(t *testing.T, repo *Repository, userID, wordID uint, now time.Time) {
	t.Helper()
	err := repo.UpsertProgress(&UserWordProgress{
		UserID:       userID,
		WordID:       wordID,
		State:        StateMastered,
		EaseFactor:   2.5,
		IntervalDays: 30,
		Repetitions:  5,
		NextReviewAt: now.Add(30 * 24 * time.Hour),
	})
	if err != nil {
		t.Fatalf("master for %d: %v", wordID, err)
	}
}

func wordIDSet(ws []*Word) map[uint]bool {
	m := map[uint]bool{}
	for _, w := range ws {
		m[w.ID] = true
	}
	return m
}
