package service

// TO DO:
// 1) Функция автоматического определения кода Морзе
// или обычного текста из переданной строки
// Если передан обычный текст - функция должна переконвертировать
// его в код Морзе и вернуть
// Если передан код морзе - функция должна переконвертировать
// его в текст и вернуть
// 2) Для реализации функции нужно обратиться к стандартной
// библиотеке "strings" (тут есть примеры для решения этой задачи)
// 3) Обработать ошибки и вернуть их

import (
	"errors"
	"strings"

	morse "github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func AutodetectAndConvert(input string) (string, error) {

	if input == "" {
		return "", errors.New("epty input")
	}

	// проверка на символы морза
	isMorse := true
	for _, char := range input {
		if char != '.' && char != '-' && char != ' ' && char != '\n' && char != '\r' && char != '\t' {
			isMorse = false
			break
		}
	}

	if isMorse && strings.ContainsAny(input, ".-") {
		// код морзе должен содержать хотя бы одну точку или тире
		return morse.ToText(input), nil
	}

	return morse.ToMorse(input), nil

	//	if strings.Contains(input, ".") || strings.Contains(input, "-") {
	//		// TO DO: конвертация морзе в текст
	//		// ...
	//		return morse.ToText(input), nil
	//	} else if strings.ContainsAny(input, "абвгдеёжзийклмнопрстуфхцчшщъыьэюяАБВГДЕЁЖЗИЙКЛМНОПРСТУФХЦЧШЩЪЫЬЭЮЯ1234567890.,:?\/()\"") {
	//
	//		// TO DO: конвертация текста в морзе
	//		// ...
	//		return morse.ToMorse(input), nil
	//	} else {
	//
	//		return "", errors.New("invalid input format")
	//	}
}
