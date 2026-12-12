package config

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"

	"github.com/BurntSushi/toml"
)

// ErrType means the value does not fit the option.
var ErrType = errors.New("wrong type of value")

var (
	sectionRE = regexp.MustCompile(`^\s*\[\s*([\w-]+)\s*\]`)
	keyRE     = regexp.MustCompile(`^\s*([\w-]+)\s*=`)
)

// Set changes one option ("panel.theme") in the file at path, leaving every
// other line as the user wrote it. value is JSON.
func Set(path, key string, value []byte) error {
	section, name, _ := strings.Cut(key, ".")
	def, ok := tables(defaultTOML)[section][name]
	if !ok {
		return fmt.Errorf("config: unknown option %q", key)
	}
	v := reflect.New(reflect.TypeOf(def))
	if _, isList := def.([]any); isList {
		v = reflect.New(reflect.TypeOf([]string{}))
	}
	if string(value) == "null" || json.Unmarshal(value, v.Interface()) != nil {
		return fmt.Errorf("config: %s: %w", key, ErrType)
	}
	return edit(path, map[string]any{name: v.Elem().Interface()}, section)
}

// Reset restores the default of each key ("panel.theme").
func Reset(path string, keys ...string) error {
	def := tables(defaultTOML)
	bySection := map[string]map[string]any{}
	for _, key := range keys {
		section, name, _ := strings.Cut(key, ".")
		v, ok := def[section][name]
		if !ok {
			return fmt.Errorf("config: unknown option %q", key)
		}
		if bySection[section] == nil {
			bySection[section] = map[string]any{}
		}
		bySection[section][name] = v
	}
	for section, values := range bySection {
		if err := edit(path, values, section); err != nil {
			return err
		}
	}
	return nil
}

func tables(doc string) map[string]map[string]any {
	var t map[string]map[string]any
	toml.Decode(doc, &t)
	return t
}

func edit(path string, values map[string]any, section string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var before Config
	if _, err := toml.Decode(string(data), &before); err != nil {
		return fmt.Errorf("config: the file has an error, fix it first: %w", err)
	}
	doc := string(data)
	for name, v := range values {
		line, err := toml.Marshal(map[string]any{name: v})
		if err != nil {
			return err
		}
		doc = replaceLine(doc, section, name, strings.TrimSpace(string(line)))
	}
	// Line editing cannot follow every TOML construct (multi-line arrays, dotted
	// keys), so refuse to save anything that does not read back as intended.
	got := tables(doc)[section]
	for name, v := range values {
		a, _ := json.Marshal(v)
		b, _ := json.Marshal(got[name])
		if string(a) != string(b) {
			return fmt.Errorf("config: cannot edit %s.%s automatically, change it by hand", section, name)
		}
	}
	return write(path, []byte(doc))
}

func replaceLine(doc, section, name, line string) string {
	lines := strings.Split(strings.TrimRight(doc, "\n"), "\n")
	current, end := "", -1
	for i, l := range lines {
		if m := sectionRE.FindStringSubmatch(l); m != nil {
			current = m[1]
		}
		if current != section {
			continue
		}
		if m := keyRE.FindStringSubmatch(l); m != nil && m[1] == name {
			lines[i] = line
			return strings.Join(lines, "\n") + "\n"
		}
		if strings.TrimSpace(l) != "" {
			end = i
		}
	}
	if end < 0 {
		lines = append(lines, "", "["+section+"]", line)
	} else {
		lines = append(lines[:end+1], append([]string{line}, lines[end+1:]...)...)
	}
	return strings.Join(lines, "\n") + "\n"
}

// write replaces the file atomically, following symlinks so that dotfile
// managers keep working.
func write(path string, data []byte) error {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		path = real
	}
	mode := os.FileMode(0o644)
	if st, err := os.Stat(path); err == nil {
		mode = st.Mode().Perm()
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".prodpanel-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if e := f.Chmod(mode); err == nil {
		err = e
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// defaults01 is the SHA-256 of the file that version 0.1 generated.
const defaults01 = "7dad0a311b0b18ba15737a040c0e0e3a60284b2c533858ba66e2c86c7d29f61f"

// migrate upgrades an untouched 0.1 file to the current defaults. That version
// only spoke Spanish, so the language is kept.
func migrate(data []byte) ([]byte, bool) {
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != defaults01 {
		return nil, false
	}
	return []byte(strings.Replace(defaultTOML, `language = "auto"`, `language = "es"`, 1)), true
}

// oldDefaults lists the default sections and figures of file versions 1 to 4.
var oldDefaults = struct{ widgets, stats [][]string }{
	widgets: [][]string{
		{"focus", "activity", "repos", "stats"},
		{"focus", "activity", "repos", "reviews", "pulls", "stats"},
		{"focus", "activity", "repos", "reviews", "pulls", "unpushed", "stats"},
		{"focus", "stats", "activity", "inbox", "repos"},
	},
	stats: [][]string{{"commits_today", "commits_30d", "merged", "open", "review", "streak"}},
}

// upgrade adapts, once, a file written for an earlier version. Whoever never
// changed a list gets the new one; likewise the corner radius. In customized lists, "inbox" takes the place of the
// sections it merged.
func upgrade(path, doc string) (bool, error) {
	t := tables(doc)
	if t["panel"] == nil {
		return false, nil // nothing to adapt: the defaults apply
	}
	latest := Default()
	if v, ok := t["general"]["version"].(int64); ok && int(v) >= latest.General.Version {
		return false, nil
	}
	values := map[string]any{}
	if l, ok := list(t["panel"]["widgets"]); ok {
		if isAny(l, oldDefaults.widgets) {
			l = latest.Panel.Widgets
		}
		out := []string{}
		for _, id := range l {
			if id == "reviews" || id == "pulls" || id == "unpushed" {
				id = "inbox"
			}
			if !slices.Contains(out, id) {
				out = append(out, id)
			}
		}
		values["widgets"] = out
	}
	if l, ok := list(t["panel"]["stats"]); ok && isAny(l, oldDefaults.stats) {
		values["stats"] = latest.Panel.Stats
	}
	if r, ok := t["panel"]["radius"].(int64); ok && r == 6 {
		values["radius"] = latest.Panel.Radius
	}
	if err := edit(path, values, "panel"); err != nil {
		return false, err
	}
	general := map[string]any{"version": latest.General.Version}
	if v, _ := t["general"]["version"].(int64); v < 6 {
		general["welcomed"] = true // the welcome came with version 6: they are past it
	}
	return true, edit(path, general, "general")
}

func list(v any) ([]string, bool) {
	raw, ok := v.([]any)
	out := []string{}
	for _, x := range raw {
		s, _ := x.(string)
		out = append(out, s)
	}
	return out, ok
}

func isAny(l []string, options [][]string) bool {
	return slices.ContainsFunc(options, func(o []string) bool { return slices.Equal(l, o) })
}
