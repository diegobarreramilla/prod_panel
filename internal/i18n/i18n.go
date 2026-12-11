// Package i18n gives the daemon the texts of ui/locales, with the same lookup
// and plural rules as ui/qml/I18n.qml, for what it shows by itself, such as
// notifications.
package i18n

import (
	"encoding/json"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/diegobarreramilla/prod_panel/ui/locales"
)

type Texts struct {
	Code   string
	texts  map[string]json.RawMessage
	plural string
	locale string
}

// Load returns the texts for a language setting: "auto" (the system's) or a
// code such as "es". It falls back to English.
func Load(setting string) *Texts {
	t := &Texts{Code: Resolve(setting)}
	b, _ := locales.Files.ReadFile(t.Code + ".json")
	json.Unmarshal(b, &t.texts)
	var meta struct{ Plural, Locale string }
	json.Unmarshal(t.texts["_meta"], &meta)
	t.plural, t.locale = meta.Plural, meta.Locale
	return t
}

// Resolve picks the language to use, like Backend::resolveLanguage.
func Resolve(setting string) string {
	wanted := []string{setting}
	if setting == "" || setting == "auto" {
		wanted = systemLanguages()
	}
	for _, w := range wanted { // "pt-BR", then "pt"
		w = strings.ReplaceAll(w, "_", "-")
		for _, c := range []string{w, strings.SplitN(w, "-", 2)[0]} {
			if c != "" && exists(c) {
				return c
			}
		}
	}
	return "en"
}

func exists(code string) bool {
	_, err := locales.Files.Open(code + ".json")
	return err == nil
}

var placeholder = regexp.MustCompile(`\{(\w+)\}`)

func fill(s string, args map[string]any) string {
	return placeholder.ReplaceAllStringFunc(s, func(m string) string {
		v, ok := args[m[1:len(m)-1]]
		if !ok {
			return ""
		}
		if n, isInt := v.(int); isInt {
			return strconv.Itoa(n)
		}
		s, _ := v.(string)
		return s
	})
}

// T is the text of key, with {placeholders} filled from args.
func (t *Texts) T(key string, args map[string]any) string {
	var s string
	if json.Unmarshal(t.texts[key], &s) != nil {
		return key
	}
	return fill(s, args)
}

// N is the plural text of key for count, which also fills {n}.
func (t *Texts) N(key string, count int, args map[string]any) string {
	var forms map[string]string
	if json.Unmarshal(t.texts[key], &forms) != nil {
		return key
	}
	form := "other"
	switch t.plural {
	case "one_other":
		if count == 1 {
			form = "one"
		}
	case "zero_one":
		if count <= 1 {
			form = "one"
		}
	case "slavic":
		d, dd := count%10, count%100
		switch {
		case d == 1 && dd != 11:
			form = "one"
		case d >= 2 && d <= 4 && (dd < 12 || dd > 14):
			form = "few"
		default:
			form = "many"
		}
	}
	all := map[string]any{"n": count}
	for k, v := range args {
		all[k] = v
	}
	return fill(forms[form], all)
}

// Clock writes a time of day the way the language does: 17:30, or 5:30 PM.
func (t *Texts) Clock(at time.Time) string {
	switch t.locale {
	case "en_US", "hi_IN", "ko_KR":
		return at.Format("3:04 PM")
	}
	return at.Format("15:04")
}
