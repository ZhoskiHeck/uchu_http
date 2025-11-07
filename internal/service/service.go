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

	// Проверяем, содержит ли строка только допустимые символы Морзе
	for _, char := range input {
		// Допустимые символы в Морзе: точка, тире, пробел, перенос строки
		if char != '.' && char != '-' && char != ' ' &&
			char != '\n' && char != '\t' && char != '\r' {
			// Если нашли букву или цифру - это точно не Морзе
			if unicode.IsLetter(char) || unicode.IsDigit(char) {
				return false
			}
		}
	}

	// Дополнительная проверка: должны быть хотя бы некоторые точки или тире
	hasMorseChars := false
	for _, char := range input {
		if char == '.' || char == '-' {
			hasMorseChars = true
			break
		}
	}

	if !hasMorseChars {
		return false
	}

	// Проверяем структуру: разбиваем на слова и символы
	words := strings.Split(input, "   ") // Слова в Морзе разделяются тремя пробелами
	validMorseCount := 0
	totalGroups := 0

	for _, word := range words {
		chars := strings.Split(strings.TrimSpace(word), " ")
		for _, char := range chars {
			char = strings.TrimSpace(char)
			if char == "" {
				continue
			}
			totalGroups++

			// Проверяем, что группа состоит только из точек и тире
			isValid := true
			for _, r := range char {
				if r != '.' && r != '-' {
					isValid = false
					break
				}
			}
			if isValid {
				validMorseCount++
			}
		}
	}

	// Если есть группы символов и большинство из них - валидные символы Морзе
	return totalGroups > 0 && float64(validMorseCount)/float64(totalGroups) >= 0.5
}
