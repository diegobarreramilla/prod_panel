import QtQuick

// Everything that can be shown. To add a section: write widgets/<Name>.qml, add
// a line here and a "widget.<id>" text to each locale. The settings pick it up.
QtObject {
    readonly property var widgets: ({
        // weight: share of a row in the horizontal layout
        // strip:  takes a whole row there
        // ready:  whether there is something to show
        focus:    { file: "widgets/FocusWidget.qml",    weight: 27, ready: s => true },
        activity: { file: "widgets/ActivityWidget.qml", weight: 38, ready: s => !!s.github?.data },
        repos:    { file: "widgets/ReposWidget.qml",    weight: 27, ready: s => (s.github?.data?.repos ?? []).length > 0 },
        stats:    { file: "widgets/StatsWidget.qml",    strip: true, ready: s => true }
    })

    // Figures; the text of each is "stats.<id>". Null is shown as a dash.
    readonly property var stats: ({
        commits_today: { value: s => s.commits_today ?? 0 },
        commits_30d:   { value: s => s.github?.data?.commits },
        merged:        { value: s => s.github?.data?.merged, url: "https://github.com/pulls?q=is%3Apr+is%3Amerged+author%3A%40me" },
        open:          { value: s => s.github?.data?.open, url: "https://github.com/pulls" },
        review:        { value: s => s.github?.data?.review, url: "https://github.com/pulls/review-requested" },
        streak:        { value: s => s.github?.data ? s.github.streak : null },
        year_total:    { value: s => s.github?.data?.year_total }
    })

    readonly property var themes: ["auto", "light", "dark", "nord", "catppuccin", "tokyo-night",
        "gruvbox", "dracula", "rose-pine", "everforest", "solarized"]
}
