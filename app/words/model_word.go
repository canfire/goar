package words

import (
	"gorm.io/gorm"
)

// 词性枚举. 同一文本不同词性视为不同词条.
const (
	PosNoun  = "noun"
	PosVerb  = "verb"
	PosAdj   = "adj"
	PosAdv   = "adv"
	PosPrep  = "prep"
	PosConj  = "conj"
	PosPron  = "pron"
	PosDet   = "det"
	PosIntj  = "intj"
	PosOther = "other"
)

// 审核状态.
const (
	StatusDraft     = "draft"     // LLM 生成或导入, 未审核
	StatusReviewed  = "reviewed"  // 已审核, 但未发布
	StatusPublished = "published" // 已发布, 用户可学习
)

// Word 单词主表.
//
// 同一文本不同词性视为不同词条, 通过 (text, pos) 联合唯一索引保证.
// Tier 由依赖关系自动计算: 无前置依赖 = 0, 否则 = max(prereq.tier) + 1.
type Word struct {
	gorm.Model
	Text          string `gorm:"column:text;type:varchar(64);not null;uniqueIndex:idx_word_text_pos,priority:1" json:"text"`
	Pos           string `gorm:"column:pos;type:varchar(16);not null;uniqueIndex:idx_word_text_pos,priority:2" json:"pos"`
	IPA           string `gorm:"column:ipa;type:varchar(64)" json:"ipa"`
	AudioURL      string `gorm:"column:audio_url;type:varchar(512)" json:"audio_url"`
	Tier          int    `gorm:"column:tier;not null;default:0;index" json:"tier"`
	FrequencyRank int    `gorm:"column:frequency_rank;default:0;index" json:"frequency_rank"`
	Category      string `gorm:"column:category;type:varchar(32);index" json:"category"`
	Status        string `gorm:"column:status;type:varchar(16);not null;default:draft;index" json:"status"`
}

func (Word) TableName() string { return "words" }

// WordImage 图片素材, 主要用于 Tier 0 单词.
type WordImage struct {
	gorm.Model
	WordID    uint   `gorm:"column:word_id;not null;index" json:"word_id"`
	ImageURL  string `gorm:"column:image_url;type:varchar(512);not null" json:"image_url"`
	Caption   string `gorm:"column:caption;type:varchar(255)" json:"caption"`
	Source    string `gorm:"column:source;type:varchar(32)" json:"source"` // pixabay / unsplash / manual
	SortOrder int    `gorm:"column:sort_order;default:0" json:"sort_order"`
}

func (WordImage) TableName() string { return "word_images" }

// WordSentence 例句素材, 主要用于 Tier >= 1 单词.
//
// 约束: sentence 中只能使用 tier 严格小于本词 tier 的词.
// 此约束由业务层在录入/审核时校验.
type WordSentence struct {
	gorm.Model
	WordID       uint   `gorm:"column:word_id;not null;index" json:"word_id"`
	Sentence     string `gorm:"column:sentence;type:varchar(512);not null" json:"sentence"`
	AudioURL     string `gorm:"column:audio_url;type:varchar(512)" json:"audio_url"`
	IsDefinition bool   `gorm:"column:is_definition;not null;default:false" json:"is_definition"`
	SortOrder    int    `gorm:"column:sort_order;default:0" json:"sort_order"`
}

func (WordSentence) TableName() string { return "word_sentences" }

// WordPrerequisite 单词前置依赖图边.
//
// 表示 word_id 这个词的学习依赖 prereq_word_id.
// 只有当 prereq_word_id 已被用户掌握, word_id 才能被推送学习.
type WordPrerequisite struct {
	WordID       uint `gorm:"column:word_id;not null;primaryKey" json:"word_id"`
	PrereqWordID uint `gorm:"column:prereq_word_id;not null;primaryKey;index" json:"prereq_word_id"`
}

func (WordPrerequisite) TableName() string { return "word_prerequisites" }
