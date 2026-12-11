package locales

import (
	"encoding/json"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Plural rules implemented in ui/qml/I18n.qml, and the forms each one needs.
var forms = map[string][]string{
	"one_other": {"one", "other"},
	"zero_one":  {"one", "other"},
	"none":      {"other"},
	"slavic":    {"few", "many", "one"},
}

var placeholder = regexp.MustCompile(`\{\w+\}`)

func load(t *testing.T, path string) map[string]any {
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return m
}

func vars(v any) []string {
	if m, ok := v.(map[string]any); ok {
		for _, s := range m {
			v = s
		}
	}
	s, _ := v.(string)
	out := placeholder.FindAllString(s, -1)
	slices.Sort(out)
	return out
}

func TestLocales(t *testing.T) {
	en := load(t, "en.json")
	files, _ := filepath.Glob("*.json")
	for _, f := range files {
		m := load(t, f)
		meta, _ := m["_meta"].(map[string]any)
		rule, _ := meta["plural"].(string)
		if meta["name"] == nil || meta["locale"] == nil || forms[rule] == nil {
			t.Errorf("%s: _meta needs name, locale and a known plural rule", f)
		}
		for k := range m {
			if en[k] == nil {
				t.Errorf("%s: %q is not in en.json", f, k)
			}
		}
		for k, ref := range en {
			if k == "_meta" {
				continue
			}
			v := m[k]
			if v == nil || v == "" {
				t.Errorf("%s: %q is missing", f, k)
				continue
			}
			if !slices.Equal(vars(v), vars(ref)) {
				t.Errorf("%s: %q must use %v", f, k, vars(ref))
			}
			if _, plural := ref.(map[string]any); plural {
				var got []string
				pm, _ := v.(map[string]any)
				for form := range pm {
					got = append(got, form)
				}
				slices.Sort(got)
				if !slices.Equal(got, forms[rule]) {
					t.Errorf("%s: %q needs the plural forms %v", f, k, forms[rule])
				}
			}
		}
	}
}

// Every key the interface asks for must exist, and so must the ones the
// daemon uses (tr.T and tr.N in Go).
func TestKeysUsedByUI(t *testing.T) {
	en := load(t, "en.json")
	call := regexp.MustCompile(`\btr\.[tnTN]\("([\w.]+)"`)
	files, _ := filepath.Glob("../qml/*.qml")
	sub, _ := filepath.Glob("../qml/*/*.qml")
	daemon, _ := filepath.Glob("../../internal/*/*.go")
	for _, f := range slices.Concat(files, sub, daemon) {
		b, _ := os.ReadFile(f)
		for _, m := range call.FindAllSubmatch(b, -1) {
			key := string(m[1])
			if strings.HasSuffix(key, ".") { // "stats." + id
				if !slices.ContainsFunc(slices.Collect(maps.Keys(en)), func(k string) bool { return strings.HasPrefix(k, key) }) {
					t.Errorf("%s: no keys start with %q", f, key)
				}
				continue
			}
			if en[key] == nil {
				t.Errorf("%s: unknown key %q", f, m[1])
			}
		}
	}
}
