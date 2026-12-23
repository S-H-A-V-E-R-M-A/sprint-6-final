package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// функция определения и конверткции текста/кода Морзе и наоборот
func MorseConverter(s string) (string, error) {
	str := strings.TrimSpace(s) // нарезую строку на символы

	if str == "" { // если строка пустая то ошибка
		return "", errors.New("пустая строка")
	}

	isMorse := true // флаг Морзе/не Морзе
	// если нет символов азбуки морзе то флаг мнею на false
	for _, r := range str {
		if r != '.' && r != '-' && r != ' ' {
			isMorse = false
			break
		}
	}

	// если флаг true то конвертирую из Морзе в текст и отдаю результат
	if isMorse {
		result := morse.ToText(str)
		return result, nil
	} else { // иначе конвертирую текст в Морзе и отдаю результат
		result := morse.ToMorse(strings.ToUpper(str))
		return result, nil
	}
}
