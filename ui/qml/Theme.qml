import QtQuick

// Design tokens. Everything visual is derived from surface, ink and accent.
QtObject {
    id: theme
    property var panel: ({})

    readonly property var presets: ({
        "light":       { surface: "#f6f6f8", ink: "#1d1d1f", accent: "#0071e3" },
        "dark":        { surface: "#1c1c1e", ink: "#f5f5f7", accent: "#409cff" },
        "nord":        { surface: "#2e3440", ink: "#eceff4", accent: "#88c0d0" },
        "catppuccin":  { surface: "#1e1e2e", ink: "#cdd6f4", accent: "#cba6f7" },
        "tokyo-night": { surface: "#1a1b26", ink: "#c0caf5", accent: "#7aa2f7" },
        "gruvbox":     { surface: "#282828", ink: "#ebdbb2", accent: "#fabd2f" }
    })
    readonly property var preset: presets[panel.theme]
        ?? presets[Application.styleHints.colorScheme === Qt.Light ? "light" : "dark"]

    readonly property color surface: preset.surface
    readonly property color ink: preset.ink
    readonly property color accent: /^#[0-9a-fA-F]{6}$/.test(panel.accent ?? "") ? panel.accent : preset.accent
    readonly property color ink2: alpha(ink, 0.68)
    readonly property color line: alpha(ink, 0.10)
    readonly property color track: alpha(ink, 0.09)
    readonly property color background: alpha(surface, panel.opacity ?? 0.78)

    readonly property string family: {
        const installed = Qt.fontFamilies()
        for (const f of (panel.font ?? "").split(",").map(s => s.trim()))
            if (installed.includes(f))
                return f
        return Application.font.family
    }

    function alpha(c, a) { return Qt.rgba(c.r, c.g, c.b, a) }

    function hours(sec) {
        const h = Math.floor(sec / 3600), m = Math.floor(sec % 3600 / 60)
        return h === 0 ? `${m} min` : m === 0 ? `${h} h` : `${h} h ${m} min`
    }
    function localDate(iso) { // "2026-01-31" at local midnight, not UTC
        const p = iso.split("-").map(Number)
        return new Date(p[0], p[1] - 1, p[2])
    }
    function ago(date, now) {
        const s = Math.max(0, (now - date) / 1000)
        if (s < 60) return "ahora"
        if (s < 3600) return `hace ${Math.floor(s / 60)} min`
        if (s < 86400) return `hace ${Math.floor(s / 3600)} h`
        return `hace ${Math.floor(s / 86400)} d`
    }
}
