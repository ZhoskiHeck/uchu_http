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

	// СЧИТАЕМ статистику символов
	totalChars := 0
	morseChars := 0 // . и -
	spaceChars := 0 // пробелы
	otherChars := 0 // все остальное

	for _, char := range input {
		totalChars++
		switch {
		case char == '.' || char == '-':
			morseChars++
		case char == ' ' || char == '\n' || char == '\t' || char == '\r':
			spaceChars++
		case unicode.IsLetter(char) || unicode.IsDigit(char) || unicode.IsPunct(char):
			// Если есть буквы, цифры или знаки пунктуации - это точно не Морзе
			return false
		default:
			otherChars++
		}
	}

	// Если нет символов Морзе - это не Морзе
	if morseChars == 0 {
		return false
	}

	// Если слишком много "других" символов - это не Морзе
	if float64(otherChars)/float64(totalChars) > 0.1 {
		return false
	}

	// Дополнительная проверка: структура Морзе кода
	// В Морзе символы разделяются пробелами, слова - тремя пробелами
	words := strings.Split(input, "   ")
	validGroups := 0
	totalGroups := 0

	for _, word := range words {
		symbols := strings.Split(strings.TrimSpace(word), " ")
		for _, symbol := range symbols {
			symbol = strings.TrimSpace(symbol)
			if symbol == "" {
				continue
			}
			totalGroups++

			// Проверяем что символ состоит только из . и -
			valid := true
			for _, r := range symbol {
				if r != '.' && r != '-' {
					valid = false
					break
				}
			}
			if valid {
				validGroups++
			}
		}
	}

	// Для Морзе кода должно быть много валидных групп
	return totalGroups > 0 && float64(validGroups)/float64(totalGroups) >= 0.8
}
