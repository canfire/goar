package words

import (
	"time"
)

// SRS (Spaced Repetition System) 实现, 基于 SM-2 算法.
//
// 算法核心:
//   - 每个词维护 ease_factor (难度因子, 默认 2.5)、interval (间隔天数)、
//     repetitions (连续答对次数).
//   - 每次复习后根据 Rating 调整这三个值, 计算下次复习时间.
//   - Again 会重置 repetitions 和 interval, 进入 learning 状态.
//   - 连续答对越多, interval 增长越快, 直到稳定掌握.

const (
	// minEaseFactor 难度因子下限, 防止过低导致无意义短间隔.
	minEaseFactor = 1.3
	// initialEaseFactor 新词的初始难度因子.
	initialEaseFactor = 2.5
	// learningStepMinutes 学习阶段的短间隔(分钟), Again 后短时间内重练.
	learningStepMinutes = 10
	// hardIntervalMultiplier Hard 评级的间隔系数.
	hardIntervalMultiplier = 1.2
	// easyBonusMultiplier Easy 评级的额外间隔加成.
	easyBonusMultiplier = 1.3
)

// SRSState SRS 算法的输入与输出状态.
//
// 通过纯函数方式更新, 便于单元测试和回放.
type SRSState struct {
	EaseFactor   float64
	IntervalDays float64
	Repetitions  int
	Lapses       int
	State        string
	NextReviewAt time.Time
}

// NewSRSState 返回新词的初始状态.
func NewSRSState(now time.Time) SRSState {
	return SRSState{
		EaseFactor:   initialEaseFactor,
		IntervalDays: 0,
		Repetitions:  0,
		Lapses:       0,
		State:        StateNew,
		NextReviewAt: now,
	}
}

// Apply 根据本次复习的 Rating 更新 SRS 状态, 返回新状态.
//
// 不修改入参, 返回值为更新后的快照. now 为当前时间, 决定 NextReviewAt 基准.
func (s SRSState) Apply(rating Rating, now time.Time) SRSState {
	next := s
	if next.EaseFactor < minEaseFactor {
		next.EaseFactor = initialEaseFactor
	}

	switch rating {
	case RatingAgain:
		next.Repetitions = 0
		next.Lapses++
		next.EaseFactor = clampEase(s.EaseFactor - 0.20)
		next.IntervalDays = 0
		next.State = StateLearning
		next.NextReviewAt = now.Add(learningStepMinutes * time.Minute)

	case RatingHard:
		next.Repetitions = s.Repetitions + 1
		next.EaseFactor = clampEase(s.EaseFactor - 0.15)
		next.IntervalDays = nextInterval(s, rating)
		next.State = stateForInterval(next.IntervalDays)
		next.NextReviewAt = now.Add(daysToDuration(next.IntervalDays))

	case RatingGood:
		next.Repetitions = s.Repetitions + 1
		// ease 不变
		next.IntervalDays = nextInterval(s, rating)
		next.State = stateForInterval(next.IntervalDays)
		next.NextReviewAt = now.Add(daysToDuration(next.IntervalDays))

	case RatingEasy:
		next.Repetitions = s.Repetitions + 1
		next.EaseFactor = clampEase(s.EaseFactor + 0.15)
		next.IntervalDays = nextInterval(s, rating)
		next.State = stateForInterval(next.IntervalDays)
		next.NextReviewAt = now.Add(daysToDuration(next.IntervalDays))
	}

	return next
}

// nextInterval 计算下次复习的间隔天数.
//
// 规则 (参考 Anki SM-2 实现):
//   - 第 1 次答对 (repetitions 0->1): 1 天
//   - 第 2 次答对 (repetitions 1->2): 6 天
//   - 第 3 次及以后: prevInterval * easeFactor (Hard 用 1.2 系数, Easy 额外 *1.3)
func nextInterval(s SRSState, rating Rating) float64 {
	switch s.Repetitions {
	case 0:
		// 首次答对
		switch rating {
		case RatingHard:
			return 1
		case RatingEasy:
			return 4
		default:
			return 1
		}
	case 1:
		// 第二次答对
		switch rating {
		case RatingHard:
			return 3
		case RatingEasy:
			return 7
		default:
			return 6
		}
	default:
		// 第三次起按 ease 增长
		base := s.IntervalDays
		if base < 1 {
			base = 1
		}
		switch rating {
		case RatingHard:
			return base * hardIntervalMultiplier
		case RatingEasy:
			return base * s.EaseFactor * easyBonusMultiplier
		default:
			return base * s.EaseFactor
		}
	}
}

func stateForInterval(intervalDays float64) string {
	if intervalDays >= MasteredIntervalDays {
		return StateMastered
	}
	if intervalDays >= 1 {
		return StateReview
	}
	return StateLearning
}

func clampEase(v float64) float64 {
	if v < minEaseFactor {
		return minEaseFactor
	}
	return v
}

func daysToDuration(days float64) time.Duration {
	return time.Duration(days * 24 * float64(time.Hour))
}
