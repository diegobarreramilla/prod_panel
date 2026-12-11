import QtQuick

// Everything that can be shown. To add a tile: write widgets/<Name>.qml, add a
// line here and a "widget.<id>" text to each locale. The settings pick it up.
QtObject {
    readonly property var widgets: ({
        // span:  columns it takes, 1 (square) or 2
        // rows:  rows it takes, 1 unless said
        // ready: whether there is something to show. A phone has time and
        // figures only from a paired PC.
        focus:    { file: "widgets/FocusWidget.qml",    span: 1, ready: s => !!s.focus },
        stats:    { file: "widgets/StatsWidget.qml",    span: 1, ready: s => !!s.focus || !!s.github?.data },
        activity: { file: "widgets/ActivityWidget.qml", span: 2, ready: s => !!s.github?.data },
        inbox:    { file: "widgets/InboxWidget.qml",    span: 2, ready: s => !!s.github?.data || (s.unpushed ?? []).length > 0 },
        repos:    { file: "widgets/ReposWidget.qml",    span: 2, ready: s => (s.github?.data?.repos ?? []).length > 0 },
        tasks:    { file: "widgets/TasksWidget.qml",    span: 2, rows: 2, ready: s => true },
        week:     { file: "widgets/WeekWidget.qml",     span: 1, ready: s => !!s.focus }
    })

    function profile(s) { return s.github?.data ? "https://github.com/" + s.github.data.login : "" }

    // Figures; the texts of each are "stats.<id>" and
    // "short.<id>". A missing value is shown as a
    // dash. url, optional, is where a click leads.
    readonly property var stats: ({
        commits_today: { value: s => s.commits_today ?? 0 },
        commits_30d:   { value: s => s.github?.data?.commits, url: profile },
        merged:        { value: s => s.github?.data?.merged, url: s => "https://github.com/pulls?q=is%3Apr+is%3Amerged+author%3A%40me" },
        open:          { value: s => s.github?.data?.open, url: s => "https://github.com/pulls" },
        review:        { value: s => s.github?.data?.review, url: s => "https://github.com/pulls/review-requested" },
        streak:        { value: s => s.github?.data ? s.github.streak : null, url: profile },
        year_total:    { value: s => s.github?.data?.year_total, url: profile }
    })

    readonly property var themes: ["auto", "light", "dark", "nord", "catppuccin", "tokyo-night",
        "gruvbox", "dracula", "rose-pine", "everforest", "solarized", "omarchy"]
}
