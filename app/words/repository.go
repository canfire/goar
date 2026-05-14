package words

import (
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// Repository 封装本模块所有数据库读写操作.
//
// 调用方传入 *gorm.DB, 便于:
//   - 单测中传入 sqlite 内存数据库
//   - 业务层在事务中复用同一连接
type Repository struct {
	db *gorm.DB
}

// NewRepository 构造 Repository.
func NewRepository(db *gorm.DB) *Repository { return &Repository{db: db} }

// ---------- 单词 CRUD ----------

// CreateWord 插入一个新词条.
func (r *Repository) CreateWord(w *Word) error {
	return r.db.Create(w).Error
}

// GetWord 按 ID 查询单词. 不存在返回 gorm.ErrRecordNotFound.
func (r *Repository) GetWord(id uint) (*Word, error) {
	var w Word
	if err := r.db.First(&w, id).Error; err != nil {
		return nil, err
	}
	return &w, nil
}

// FindWordByText 按 (text, pos) 查询单词. 不存在返回 nil, nil.
func (r *Repository) FindWordByText(text, pos string) (*Word, error) {
	var w Word
	err := r.db.Where("text = ? AND pos = ?", text, pos).First(&w).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &w, nil
}

// UpdateWordTier 更新单词的 tier 字段.
//
// tier 由依赖关系自动计算 (max(prereq.tier)+1), 录入后或依赖变更后调用.
func (r *Repository) UpdateWordTier(id uint, tier int) error {
	return r.db.Model(&Word{}).Where("id = ?", id).Update("tier", tier).Error
}

// ---------- 素材 ----------

// AddImage 为单词添加图片素材.
func (r *Repository) AddImage(img *WordImage) error {
	return r.db.Create(img).Error
}

// ListImages 查询单词的所有图片, 按 sort_order 升序.
func (r *Repository) ListImages(wordID uint) ([]*WordImage, error) {
	var imgs []*WordImage
	err := r.db.Where("word_id = ?", wordID).Order("sort_order ASC, id ASC").Find(&imgs).Error
	return imgs, err
}

// AddSentence 为单词添加例句素材.
func (r *Repository) AddSentence(s *WordSentence) error {
	return r.db.Create(s).Error
}

// ListSentences 查询单词的所有例句, 按 sort_order 升序.
func (r *Repository) ListSentences(wordID uint) ([]*WordSentence, error) {
	var ss []*WordSentence
	err := r.db.Where("word_id = ?", wordID).Order("sort_order ASC, id ASC").Find(&ss).Error
	return ss, err
}

// ---------- 依赖关系 ----------

// SetPrerequisites 替换某个词的前置依赖列表.
//
// 在事务中先删后插, 保证一致性.
func (r *Repository) SetPrerequisites(wordID uint, prereqIDs []uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("word_id = ?", wordID).Delete(&WordPrerequisite{}).Error; err != nil {
			return err
		}
		if len(prereqIDs) == 0 {
			return nil
		}
		rows := make([]WordPrerequisite, 0, len(prereqIDs))
		for _, pid := range prereqIDs {
			rows = append(rows, WordPrerequisite{WordID: wordID, PrereqWordID: pid})
		}
		return tx.Create(&rows).Error
	})
}

// ListPrerequisites 查询某个词的所有前置词 ID.
func (r *Repository) ListPrerequisites(wordID uint) ([]uint, error) {
	var ids []uint
	err := r.db.Model(&WordPrerequisite{}).
		Where("word_id = ?", wordID).
		Pluck("prereq_word_id", &ids).Error
	return ids, err
}

// ---------- 学习推荐 ----------

// LearnableWords 返回用户可学的下一批新词.
//
// 可学条件:
//   - 单词 status = published
//   - 用户从未学过 (无 user_word_progress 记录)
//   - 该词所有前置依赖都已被用户 mastered (无前置依赖也算满足)
//
// 排序: 优先低 tier, 同 tier 优先高频 (frequency_rank 小).
func (r *Repository) LearnableWords(userID uint, limit int) ([]*Word, error) {
	if limit <= 0 {
		limit = 10
	}
	var ws []*Word
	err := r.db.Raw(`
SELECT w.*
FROM words w
WHERE w.deleted_at IS NULL
  AND w.status = ?
  AND NOT EXISTS (
    SELECT 1 FROM user_word_progress p
    WHERE p.user_id = ? AND p.word_id = w.id AND p.deleted_at IS NULL
  )
  AND NOT EXISTS (
    SELECT 1 FROM word_prerequisites pre
    LEFT JOIN user_word_progress p
      ON p.word_id = pre.prereq_word_id AND p.user_id = ? AND p.deleted_at IS NULL
    WHERE pre.word_id = w.id
      AND (p.state IS NULL OR p.state <> ?)
  )
ORDER BY w.tier ASC, w.frequency_rank ASC, w.id ASC
LIMIT ?
`, StatusPublished, userID, userID, StateMastered, limit).Scan(&ws).Error
	return ws, err
}

// DueReviews 返回用户当前到期需要复习的词, 按到期时间升序.
func (r *Repository) DueReviews(userID uint, now time.Time, limit int) ([]*Word, error) {
	if limit <= 0 {
		limit = 20
	}
	var ws []*Word
	err := r.db.Raw(`
SELECT w.*
FROM words w
JOIN user_word_progress p ON p.word_id = w.id AND p.user_id = ? AND p.deleted_at IS NULL
WHERE w.deleted_at IS NULL
  AND p.state IN (?, ?, ?)
  AND p.next_review_at <= ?
ORDER BY p.next_review_at ASC
LIMIT ?
`, userID, StateLearning, StateReview, StateMastered, now, limit).Scan(&ws).Error
	return ws, err
}

// DistractorWords 返回用于干扰项的备选词.
//
// 选取规则: 同 category, 同 pos, 不同 ID, status = published.
// 不足时退化为同 pos, 仍不足时退化为任意 published 词.
func (r *Repository) DistractorWords(target *Word, count int) ([]*Word, error) {
	if count <= 0 {
		return nil, nil
	}
	var ws []*Word
	q := r.db.Where("status = ?", StatusPublished).
		Where("id <> ?", target.ID).
		Where("pos = ?", target.Pos)
	if target.Category != "" {
		q = q.Where("category = ?", target.Category)
	}
	if err := q.Order("RANDOM()").Limit(count).Find(&ws).Error; err != nil {
		return nil, err
	}
	if len(ws) >= count {
		return ws, nil
	}
	// 退化: 放宽 category 限制
	need := count - len(ws)
	exclude := []uint{target.ID}
	for _, w := range ws {
		exclude = append(exclude, w.ID)
	}
	var more []*Word
	err := r.db.Where("status = ?", StatusPublished).
		Where("id NOT IN ?", exclude).
		Where("pos = ?", target.Pos).
		Order("RANDOM()").Limit(need).Find(&more).Error
	if err != nil {
		return nil, err
	}
	ws = append(ws, more...)
	return ws, nil
}

// ---------- 用户进度 ----------

// GetProgress 查询用户对某个词的进度. 不存在返回 nil, nil.
func (r *Repository) GetProgress(userID, wordID uint) (*UserWordProgress, error) {
	var p UserWordProgress
	err := r.db.Where("user_id = ? AND word_id = ?", userID, wordID).First(&p).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// UpsertProgress 插入或更新用户对单词的进度记录.
func (r *Repository) UpsertProgress(p *UserWordProgress) error {
	return r.db.Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "user_id"}, {Name: "word_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"state", "ease_factor", "interval_days", "repetitions", "lapses",
			"next_review_at", "last_reviewed_at",
			"correct_count", "wrong_count", "updated_at",
		}),
	}).Create(p).Error
}

// AddReviewLog 写入一条复习记录.
func (r *Repository) AddReviewLog(log *ReviewLog) error {
	return r.db.Create(log).Error
}

// ---------- 统计 ----------

// ProgressStats 用户的整体学习统计.
type ProgressStats struct {
	NewCount      int64 `json:"new_count"`
	LearningCount int64 `json:"learning_count"`
	ReviewCount   int64 `json:"review_count"`
	MasteredCount int64 `json:"mastered_count"`
	DueTodayCount int64 `json:"due_today_count"`
}

// GetStats 汇总指定用户的学习状态分布以及今日待复习数.
func (r *Repository) GetStats(userID uint, now time.Time) (*ProgressStats, error) {
	stats := &ProgressStats{}

	type row struct {
		State string
		N     int64
	}
	var rows []row
	err := r.db.Model(&UserWordProgress{}).
		Select("state, COUNT(*) AS n").
		Where("user_id = ?", userID).
		Group("state").Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	for _, rr := range rows {
		switch rr.State {
		case StateNew:
			stats.NewCount = rr.N
		case StateLearning:
			stats.LearningCount = rr.N
		case StateReview:
			stats.ReviewCount = rr.N
		case StateMastered:
			stats.MasteredCount = rr.N
		}
	}

	// 今日到期 (含已过期)
	endOfDay := time.Date(now.Year(), now.Month(), now.Day(), 23, 59, 59, 0, now.Location())
	err = r.db.Model(&UserWordProgress{}).
		Where("user_id = ? AND state IN ? AND next_review_at <= ?",
			userID, []string{StateLearning, StateReview, StateMastered}, endOfDay).
		Count(&stats.DueTodayCount).Error
	return stats, err
}
