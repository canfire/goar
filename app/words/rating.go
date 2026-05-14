package words

// 难度推断: 把客观题的"对错 + 用时 + 尝试次数"映射为 SRS Rating.
//
// 设计思路:
//   - 答错或多次尝试: Again / Hard
//   - 一次答对: 根据用时分档 Easy / Good / Hard
//   - 不同题型阈值不同 (看图 vs 读句子, 反应时间差异大)
//
// 后续可基于用户历史响应时间做个性化阈值.

// ResponseSignal 一次客观题作答收集到的信号.
type ResponseSignal struct {
	Correct      bool
	ResponseMs   int
	AttemptCount int    // 1 = 一次答对, >1 = 错过几次后才对
	QuestionType string // 见 QuestionXxx 常量
}

// thresholds 返回指定题型的 (fast, slow) 用时阈值, 单位毫秒.
//
//   - 用时 < fast: Easy
//   - 用时 > slow: Hard
//   - 介于两者之间: Good
func thresholds(qt string) (fast, slow int) {
	switch qt {
	case QuestionImageToWord, QuestionWordToImage:
		return 2000, 7000
	case QuestionAudioToWord:
		return 2500, 8000
	case QuestionSentenceToWord, QuestionWordToSentence:
		return 5000, 15000
	default:
		return 3000, 10000
	}
}

// InferRating 根据客观题作答信号推断 SRS Rating.
func InferRating(sig ResponseSignal) Rating {
	if !sig.Correct {
		return RatingAgain
	}
	if sig.AttemptCount > 1 {
		// 多次尝试才答对, 视为吃力
		return RatingHard
	}
	fast, slow := thresholds(sig.QuestionType)
	switch {
	case sig.ResponseMs > 0 && sig.ResponseMs < fast:
		return RatingEasy
	case sig.ResponseMs > slow:
		return RatingHard
	default:
		return RatingGood
	}
}
