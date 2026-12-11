package main

import (
	"strings"
	"unicode"
)

type Word struct {
	Word string
	Pos  int
}

// filterWords Фильтрует текст, заменяя цензурные и повторяющиеся слова
func filterWords(text string, censorMap map[string]string) string {
	// Разделение текста на предложения с помощью splitSentences
    sentences := splitSentences(text)
	// Если предложений больше одного, то обработка каждого предложения рекурсивно
    if len(sentences) > 1 {
		// Обработка каждого предложения в цикле
        for i, sentence := range sentences {
			// Рекурсивный вызов функции filterWords
            sentences[i] = filterWords(sentence, censorMap)
        }
		// Прерывание блока условия "если предложений больше одного" c помощью return strings.Join(sentences, " ")
        return strings.Join(sentences, " ")
    }
	// Разделение текста на отдельные слова с помощью strings.Fields(text)
    tokens := strings.Fields(text)
	// Создание пустой карты уникальных слов с помощью make(map[string]Word)
    uniqueWords := make(map[string]Word)
	// Обработка каждого слова в цикле
    var filteredWords []Word
    for i, token := range tokens {
		// Если слово содержится в карте цензурных слов, то
        if _, ok := censorMap[strings.ToLower(token)]; ok {
			// Замена слова на значение из карты, используя CheckUpper
            token = CheckUpper(token, censorMap[strings.ToLower(token)])
        }
		// Если слово не содержится в карте уникальных слов, то (для проверки ключа в карте уникальных слов, используйте функцию strings.ToLower)
        if _, ok := uniqueWords[strings.ToLower(token)]; !ok {
			// Добавление слова в карту уникальных слов
            uniqueWords[strings.ToLower(token)] = Word{token, i}
			// Продолжение выполнения цикла с помощью continue
            continue
		// Если слово содержится в карте уникальных слов, то нужно его очистить
        } else {
			// Добавление слова в срез filteredWords
            filteredWords = append(filteredWords, Word{token, i})
        }
    }
	// Замена в слайсе слов при помощи карты уникальных слов и их индекса
    for _, word := range filteredWords{
        tokens[word.Pos] = ""
    }
    for _, word := range uniqueWords{
        tokens[word.Pos] = word.Word
    }
	// Возвращение предложения из слайса слов, используйте функцию WordsToSentence
    return WordsToSentence(tokens)
}

// WordsToSentence Удаляет пустые слова из слайса и объединяет их в предложение, добавляя в конце восклицательный знак
func WordsToSentence(words []string) string {
	filtered := make([]string, 0, len(words))

	for _, word := range words {
		if word != "" {
			filtered = append(filtered, word)
		}
	}

	return strings.ReplaceAll(strings.Join(filtered, " ")+"!", "!!", "!")
}

// CheckUpper Проверяет, нужно ли заменять первую букву на заглавную
func CheckUpper(old, new string) string {
	if len(old) == 0 || len(new) == 0 {
		return new
	}

	chars := []rune(old)

	if unicode.IsUpper(chars[0]) {
		runes := []rune(new)
		new = string(append([]rune{unicode.ToUpper(runes[0])}, runes[1:]...))
	}

	return new
}

// splitSentences Разделяет текст на предложения
func splitSentences(message string) []string {
	// Создание регулярного выражения для поиска знаков препинания
	originSentences := strings.Split(message, "!")
	var orphan string
	var sentences []string

	for i, sentence := range originSentences {
		words := strings.Split(sentence, " ")

		if len(words) == 1 {
			if len(orphan) > 0 {
				orphan += " "
			}

			orphan += words[0] + "!"
			continue
		}

		if orphan != "" {
			originSentences[i] = strings.Join([]string{orphan, " ", sentence}, " ") + "!"
			orphan = ""
		}

		sentences = append(sentences, originSentences[i])
	}

	return sentences
}

func main() {}