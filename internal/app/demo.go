package app

import (
	"math/rand/v2"
	"time"

	"github.com/diegobarreramilla/prod_panel/internal/config"
	"github.com/diegobarreramilla/prod_panel/internal/github"
	"github.com/diegobarreramilla/prod_panel/internal/store"
	"github.com/diegobarreramilla/prod_panel/internal/tasks"
)

// Demo is invented data for screenshots and UI work.
func Demo(now time.Time) Snapshot {
	r := rand.New(rand.NewPCG(7, 7))
	today := startOfDay(now)
	var days []github.Day
	total := 0
	for i := 363 + int(today.Weekday()) - 6; i >= 0; i-- {
		n := 0
		if i < 12 || r.Float64() < 0.68 {
			n = 1 + int(r.ExpFloat64()*3.2)
		}
		total += n
		days = append(days, github.Day{Date: today.AddDate(0, 0, -i).Format(time.DateOnly), Count: n})
	}
	f := Focus{Today: 10440, Goal: 14400, Project: "prod_panel", URL: "https://github.com",
		Top: []Project{{"prod_panel", 7500}, {"api-pagos", 2940}}}
	for i, s := range []int{12600, 15900, 9300, 4200, 0, 13500, 10440} {
		f.Week = append(f.Week, DayTime{today.AddDate(0, 0, i-6).Format(time.DateOnly), s})
	}
	day := func(d int) string { return today.AddDate(0, 0, d).Format(time.DateOnly) }
	at := func(d int, hm string) string { return day(d) + "T" + hm }
	list := []store.Task{
		{ID: 1, Text: "Revisar el PR de caché de saldos", Priority: 3, Due: at(0, "17:00")},
		{ID: 2, Text: "Preparar la demo del panel", Priority: 3, Due: day(2)},
		{ID: 3, Text: "Responder a Lucía sobre la migración", Priority: 2, Due: at(-1, "12:00")},
		{ID: 4, Text: "Actualizar dependencias de api-pagos", Priority: 2, Due: day(9)},
		{ID: 5, Text: "Escribir notas de la versión", Priority: 1, Due: day(20)},
		{ID: 6, Text: "Ordenar dotfiles", Priority: 0},
		{ID: 7, Text: "Renovar el certificado de staging", Priority: 3, Done: now.Add(-25 * time.Minute).Unix()},
		{ID: 8, Text: "Planificar la semana", Priority: 1, Done: now.Add(-2 * time.Hour).Unix()},
	}
	for i := range list {
		list[i].Created = now.Add(-time.Duration(i) * time.Hour).Unix()
	}
	tasks.Sort(list)
	return Snapshot{
		Protocol: Protocol,
		Tasks:    list,
		Config:   config.Default(), UsualRoots: []string{"~/code", "~/proyectos"}, Focus: f, CommitsToday: 6, Unpushed: []Unpushed{
			{"prod_panel", "https://github.com/demo/prod_panel", 3, 2}, {"dotfiles", "https://github.com/demo/dotfiles", 0, 5}, {"notas", "", 1, 0}},
		GitHub: GitHub{Status: statusOK, Streak: github.Streak(days), Data: &github.Data{
			Login: "demo", SyncedAt: now.Add(-40 * time.Second), Merged: 14, Open: 3, Review: 2,
			Pulls: []github.Pull{
				{Title: "Panel horizontal y ventana de ajustes", URL: "https://github.com/demo/prod_panel/pull/12", Repo: "demo/prod_panel", Number: 12, Author: "demo", Created: now.Add(-5 * time.Hour), CI: "success"},
				{Title: "Reintentar cobros rechazados por el banco", URL: "https://github.com/acme/api-pagos/pull/341", Repo: "acme/api-pagos", Number: 341, Author: "demo", Created: now.Add(-30 * time.Hour), CI: "failure"},
				{Title: "Migrar tokens de color", URL: "https://github.com/acme/design-system/pull/88", Repo: "acme/design-system", Number: 88, Author: "demo", Created: now.Add(-50 * time.Hour), CI: "pending", Draft: true},
			}, Reviews: []github.Pull{
				{Title: "Añadir caché a las consultas de saldo", URL: "https://github.com/acme/api-pagos/pull/338", Repo: "acme/api-pagos", Number: 338, Author: "lucia", Created: now.Add(-74 * time.Hour), CI: "success"},
				{Title: "Actualizar Terraform", URL: "https://github.com/acme/infra/pull/57", Repo: "acme/infra", Number: 57, Author: "marc", Created: now.Add(-20 * time.Hour), CI: "success"},
			},
			Commits: 87, YearTotal: total, Days: days, Repos: []github.Repo{
				{Name: "demo/prod_panel", URL: "https://github.com", Commits: 32, Last: now.Add(-2 * time.Hour)},
				{Name: "acme/api-pagos", URL: "https://github.com", Commits: 21, Last: now.Add(-26 * time.Hour)},
				{Name: "acme/design-system", URL: "https://github.com", Commits: 9, Last: now.Add(-75 * time.Hour)},
				{Name: "demo/dotfiles", URL: "https://github.com", Commits: 4, Last: now.Add(-9 * 24 * time.Hour)},
				{Name: "acme/infra", URL: "https://github.com", Commits: 3, Last: now.Add(-12 * 24 * time.Hour)},
				{Name: "demo/notas", URL: "https://github.com", Commits: 1, Last: now.Add(-20 * 24 * time.Hour)},
			}}},
	}
}
