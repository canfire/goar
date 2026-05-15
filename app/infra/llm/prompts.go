package llm

import "fmt"

// 预定义的 Prompt 模板, 用于词库内容生成.

// PromptGenerateExamples 生成单词的英文例句和定义.
//
// 要求: 只使用比目标词更基础的词汇, 适合英语初学者.
func PromptGenerateExamples(word, pos string, knownWords []string) []Message {
	knownList := "apple, banana, cat, dog, big, small, red, blue, run, eat, sleep, walk, hand, eye, water, sun, tree"
	if len(knownWords) > 0 {
		knownList = joinWords(knownWords)
	}
	return []Message{
		{
			Role: "system",
			Content: `You are a vocabulary teaching assistant for an English learning app.
Your task is to create simple English definitions and example sentences for words.

CRITICAL RULES:
1. NEVER use any Chinese or other non-English languages.
2. Only use simple, basic words that a beginner already knows.
3. The definition should explain the word clearly using only known vocabulary.
4. Provide 2-3 short example sentences.
5. Each sentence should be under 10 words.
6. Output in JSON format.`,
		},
		{
			Role: "user",
			Content: fmt.Sprintf(`Generate a definition and example sentences for the word "%s" (part of speech: %s).

The learner already knows these words: %s

Output JSON format:
{
  "definition": "a simple English definition using only known words",
  "sentences": ["sentence 1", "sentence 2", "sentence 3"],
  "prerequisite_words": ["word1", "word2"]
}

The "prerequisite_words" field should list which known words are essential to understand this definition.`, word, pos, knownList),
		},
	}
}

// PromptSuggestCategory 建议单词的分类.
func PromptSuggestCategory(word, pos string) []Message {
	return []Message{
		{
			Role: "system",
			Content: `You categorize English words into simple topic groups.
Available categories: fruit, animal, body, color, food, nature, object, action, size, temperature, number, family, clothing, weather, place, emotion, time.
Reply with ONLY the category name, nothing else.`,
		},
		{
			Role:    "user",
			Content: fmt.Sprintf(`What category does "%s" (%s) belong to?`, word, pos),
		},
	}
}

// PromptBatchGenerate 批量生成多个单词的元数据.
func PromptBatchGenerate(words []string) []Message {
	return []Message{
		{
			Role: "system",
			Content: `You are a vocabulary data generator. For each word, provide:
- IPA phonetic transcription
- Part of speech (noun/verb/adj/adv/prep/conj/pron/det/intj)
- Category (fruit/animal/body/color/food/nature/object/action/size/temperature/number/family/clothing/weather/place/emotion/time)
- A simple English definition (max 15 words, use only basic vocabulary)

Output as a JSON array. NEVER use Chinese.`,
		},
		{
			Role: "user",
			Content: fmt.Sprintf(`Generate data for these words: %s

Output format:
[{"word":"...", "ipa":"...", "pos":"...", "category":"...", "definition":"..."}]`, joinWords(words)),
		},
	}
}

func joinWords(words []string) string {
	result := ""
	for i, w := range words {
		if i > 0 {
			result += ", "
		}
		result += w
	}
	return result
}
