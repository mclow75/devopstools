// internal/i18n/i18n.go

package i18n

import (
	"os"

	"golang.org/x/text/language"
	"golang.org/x/text/message"

	// Подключаем сгенерированный каталог переводов
	_ "github.com/mclow75/go-getsize-cli/internal/i18n/translations"
)

// Поддерживаемые языки. Первый — дефолтный (fallback).
var supportedLanguages = []language.Tag{
	language.English,
	language.Russian,
}

// P — глобальный принтер, который будет использоваться во всех командах Cobra
var P *message.Printer

func Init(userLang string) {
	if userLang == "" {
		// Автоопределение из окружения (Linux/macOS)
		userLang = os.Getenv("LANG")
		if userLang == "" {
			userLang = os.Getenv("LC_ALL")
		}
	}

	matcher := language.NewMatcher(supportedLanguages)
	tags, _, _ := language.ParseAcceptLanguage(userLang)
	matchedTag, _, _ := matcher.Match(tags...)

	// Инициализируем глобальный принтер
	P = message.NewPrinter(matchedTag)
}
