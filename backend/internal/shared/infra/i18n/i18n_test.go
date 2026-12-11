package i18n

import "testing"

func TestCatalogsHoldTheSameKeys(t *testing.T) {
	for _, locale := range Locales {
		for key := range catalogs[Default] {
			if _, ok := catalogs[locale][key]; !ok {
				t.Errorf("%s catalog misses key %q", locale, key)
			}
		}
		for key := range catalogs[locale] {
			if _, ok := catalogs[Default][key]; !ok {
				t.Errorf("%s catalog has key %q missing from %s", locale, key, Default)
			}
		}
	}
}

func TestNegotiate(t *testing.T) {
	cases := map[string]Locale{
		"":                         English,
		"pt-BR":                    Portuguese,
		"pt":                       Portuguese,
		"PT-pt":                    Portuguese,
		"en-US,en;q=0.9":           English,
		"de":                       English,
		"fr;q=0.9, pt-BR;q=0.8":    Portuguese,
		"en;q=0.5, pt;q=0.8":       Portuguese,
		"pt;q=0, en;q=0.1":         English,
		"*":                        English,
		";;;garbage,,q=":           English,
		"pt-BR;q=abc, de;q=0.5":    English,
		"es-ES,pt-BR;q=0.9,en;q=1": English,
	}
	for header, want := range cases {
		if got := Negotiate(header); got != want {
			t.Errorf("Negotiate(%q) = %s, want %s", header, got, want)
		}
	}
}

func TestTranslate(t *testing.T) {
	if got := Translate(Portuguese, "auth.invalid_credentials"); got != catalogs[Portuguese]["auth.invalid_credentials"] || got == Translate(English, "auth.invalid_credentials") {
		t.Errorf("pt-BR: got %q", got)
	}
	if got := Translate(English, "auth.invalid_credentials"); got != "Invalid email or password." {
		t.Errorf("en: got %q", got)
	}
	if got := Translate(Portuguese, "missing.key"); got != "missing.key" {
		t.Errorf("unknown key must fall back to itself, got %q", got)
	}
}
