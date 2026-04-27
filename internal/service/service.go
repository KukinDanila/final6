package service

import (
	"fmt"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func Convert(data string) (string, error) {
	data = strings.TrimSpace(data)
	if data == "" {
		return "", fmt.Errorf("данные пустые")
	}

	if isMorse(data) {
		return morse.ToText(data), nil
	}
	return morse.ToMorse(data), nil
}

func isMorse(s string) bool {
	for _, ch := range s {
		if ch != '.' && ch != '-' && ch != '/' && ch != ' ' && ch != '\n' && ch != '\r' {
			return false
		}
	}
	return true
}
