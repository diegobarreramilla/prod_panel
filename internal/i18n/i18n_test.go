package i18n

import (
	"runtime"
	"testing"
	"time"
)

func TestTexts(t *testing.T) {
	es := Load("es")
	if es.Code != "es" || es.T("widget.tasks", nil) != "Tareas" || es.T("nope", nil) != "nope" {
		t.Fatal(es.Code, es.T("widget.tasks", nil))
	}
	if got := es.N("repos.commits", 1, nil); got != "1 commit" {
		t.Fatal(got)
	}
	if got := es.N("repos.commits", 3, nil); got != "3 commits" {
		t.Fatal(got)
	}
	if got := Load("ru").N("repos.commits", 22, nil); got == "repos.commits" || got == "" {
		t.Fatal("slavic plural:", got)
	}
	at := time.Date(2026, 12, 10, 17, 5, 0, 0, time.Local)
	if es.Clock(at) != "17:05" || Load("en").Clock(at) != "5:05 PM" {
		t.Fatal(es.Clock(at), Load("en").Clock(at))
	}
}

func TestResolve(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows reads the languages from the system, not the environment")
	}
	for _, v := range []string{"LANGUAGE", "LC_ALL", "LC_MESSAGES"} {
		t.Setenv(v, "")
	}
	t.Setenv("LANG", "pt_BR.UTF-8")
	if got := Resolve("auto"); got != "pt" {
		t.Fatal(got)
	}
	if Resolve("de") != "de" || Resolve("xx") != "en" {
		t.Fatal("explicit")
	}
	t.Setenv("LANG", "C.UTF-8")
	if Resolve("") != "en" {
		t.Fatal("C is English")
	}
}
