// Package i18n negotiates the request locale and translates message keys from the
// embedded catalogs (locales/*.json). Supported locales: en (default) and pt-BR.
package i18n

import (
	"embed"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// Locale is a supported language tag.
type Locale string

// Supported locales.
const (
	English    Locale = "en"
	Portuguese Locale = "pt-BR"
)

// Default is used when nothing in Accept-Language is supported.
const Default = English

// Locales lists every supported locale.
var Locales = []Locale{English, Portuguese}

//go:embed locales/*.json
var files embed.FS

var catalogs = load()

func load() map[Locale]map[string]string {
	loaded := make(map[Locale]map[string]string, len(Locales))
	for _, locale := range Locales {
		raw, err := files.ReadFile(fmt.Sprintf("locales/%s.json", locale))
		if err != nil {
			panic(fmt.Sprintf("i18n: read %s catalog: %v", locale, err))
		}
		catalog := map[string]string{}
		if err := json.Unmarshal(raw, &catalog); err != nil {
			panic(fmt.Sprintf("i18n: parse %s catalog: %v", locale, err))
		}
		loaded[locale] = catalog
	}

	return loaded
}

// Translate returns the text of key in locale, falling back to the default locale and,
// as a last resort, to the key itself.
func Translate(locale Locale, key string) string {
	if text, ok := catalogs[locale][key]; ok {
		return text
	}
	if text, ok := catalogs[Default][key]; ok {
		return text
	}

	return key
}

// Negotiate picks the supported locale that best matches an Accept-Language header,
// honouring quality values. Any "pt" tag maps to pt-BR and any "en" tag to en.
func Negotiate(header string) Locale {
	best, bestQuality := Default, 0.0

	for _, part := range strings.Split(header, ",") {
		tag, params, _ := strings.Cut(strings.TrimSpace(part), ";")
		quality := 1.0
		if value, ok := strings.CutPrefix(strings.TrimSpace(params), "q="); ok {
			parsed, err := strconv.ParseFloat(value, 64)
			if err != nil {
				continue
			}
			quality = parsed
		}

		locale, ok := match(strings.ToLower(strings.TrimSpace(tag)))
		if ok && quality > bestQuality {
			best, bestQuality = locale, quality
		}
	}

	return best
}

func match(tag string) (Locale, bool) {
	language, _, _ := strings.Cut(tag, "-")
	switch language {
	case "pt":
		return Portuguese, true
	case "en":
		return English, true
	case "*":
		return Default, true
	}

	return "", false
}
