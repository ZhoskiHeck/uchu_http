package service

import (
	"errors"
	"strings"
	"unicode"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// AutoConvert автоматически определяет тип ввода и конвертирует его
func AutoConvert(input string) (string, error) {
	if strings.TrimSpace(input) == "" {
		return "", errors.New("empty input string")
	}

	if isMorseCode(input) {
		// Конвертируем из Морзе в текст
		result := morse.ToText(input)
		if strings.TrimSpace(result) == "" {
			return "", errors.New("invalid morse code format")
		}
		return result, nil
	} else {
		// Конвертируем из текста в Морзе
		result := morse.ToMorse(input)
		if strings.TrimSpace(result) == "" {
			return "", errors.New("invalid text format")
		}
		return result, nil
	}
}

// isMorseCode определяет, является ли строка кодом Морзе
func isMorseCode(input string) bool {
	input = strings.TrimSpace(input)
	if input == "" {
		return false
	}

	// 1) правило: если есть ЛЮБЫЕ буквы или цифры - это ТЕКСТ
	for _, char := range input {
		if unicode.IsLetter(char) || unicode.IsDigit(char) {
			return false
		}
	}

	// 2) строка должна состоять ТОЛЬКО из допустимых символов Морзе
	for _, char := range input {
		// Разрешенные символы: точка, тире, пробел, перенос строки, табуляция, косая черта
		if char != '.' && char != '-' && char != ' ' &&
			char != '\n' && char != '\t' && char != '\r' && char != '/' {
			return false
		}
	}

	// 3) должны быть точки ИЛИ тире
	hasDots := false
	hasDashes := false
	for _, char := range input {
		if char == '.' {
			hasDots = true
		}
		if char == '-' {
			hasDashes = true
		}
		if hasDots || hasDashes {
			break
		}
	}

	if !hasDots && !hasDashes {
		return false
	}

	// 4) проверяем структуру Морзе кода
	// Разбиваем на слова (разделитель - три пробела)
	words := strings.Split(input, "   ")
	validSymbolCount := 0
	totalSymbolCount := 0

	for _, word := range words {
		// Разбиваем на символы (разделитель - один пробел)
		symbols := strings.Split(strings.TrimSpace(word), " ")
		for _, symbol := range symbols {
			symbol = strings.TrimSpace(symbol)
			if symbol == "" {
				continue
			}
			totalSymbolCount++

			// Каждый символ должен состоять ТОЛЬКО из точек и тире
			isValid := true
			for _, r := range symbol {
				if r != '.' && r != '-' {
					isValid = false
					break
				}
			}
			if isValid {
				validSymbolCount++
			}
		}
	}

	// Если нет символов или менее 90% валидны - это не Морзе
	return totalSymbolCount > 0 && float64(validSymbolCount)/float64(totalSymbolCount) >= 0.9
}
