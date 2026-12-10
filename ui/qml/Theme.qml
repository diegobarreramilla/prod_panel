import QtQuick

// Design tokens. Everything visual is derived from surface, ink and accent.
// A preset may also carry a style: square corners, a monospaced font and a
// frame that lights up with the accent when pointed at (omarchy).
QtObject {
    id: theme
    property var panel: ({})

    readonly property var presets: ({
        "light":       { surface: "#f6f6f8", ink: "#1d1d1f", accent: "#0071e3" },
        "dark":        { surface: "#1c1c1e", ink: "#f5f5f7", accent: "#409cff" },
        "nord":        { surface: "#2e3440", ink: "#eceff4", accent: "#88c0d0" },
        "catppuccin":  { surface: "#1e1e2e", ink: "#cdd6f4", accent: "#cba6f7" },
        "tokyo-night": { surface: "#1a1b26", ink: "#c0caf5", accent: "#7aa2f7" },
        "gruvbox":     { surface: "#282828", ink: "#ebdbb2", accent: "#fabd2f" },
        "dracula":     { surface: "#282a36", ink: "#f8f8f2", accent: "#ff79c6" },
        "rose-pine":   { surface: "#191724", ink: "#e0def4", accent: "#ebbcba" },
        "everforest":  { surface: "#2d353b", ink: "#d3c6aa", accent: "#a7c080" },
        "solarized":   { surface: "#fdf6e3", ink: "#073642", accent: "#268bd2" },
        // Omarchy's default look: Tokyo Night on a tiling desktop.
        "omarchy":     { surface: "#1a1b26", ink: "#a9b1d6", accent: "#7aa2f7", square: true, mono: true, frame: 2 }
    })
    readonly property var preset: presets[panel.theme]
        ?? presets[Application.styleHints.colorScheme === Qt.Light ? "light" : "dark"]

    readonly property color surface: hex(panel.background, preset.surface)
    readonly property color ink: hex(panel.text, preset.ink)
    readonly property color accent: hex(panel.accent, preset.accent)
    readonly property color ink2: alpha(ink, 0.68)
    readonly property color line: alpha(ink, 0.10)
    readonly property color track: alpha(ink, 0.09)
    readonly property color background: alpha(surface, panel.opacity ?? 0.78)

    readonly property bool square: preset.square === true
    readonly property bool mono: preset.mono === true
    readonly property real radius: square ? 0 : panel.radius ?? 12
    // Border of a tile; hovered tiles of a framed theme use the accent.
    readonly property int frame: preset.frame ?? 1
    readonly property color frameColor: preset.frame ? alpha(ink, 0.22) : line
    function corner(r) { return square ? 0 : r }
    function title(s) { return mono ? s.toLowerCase() : s }

    readonly property string monoFonts: "JetBrainsMono Nerd Font, JetBrains Mono, CaskaydiaMono Nerd Font, "
        + "Cascadia Mono, Hack Nerd Font, Hack, Adwaita Mono, DejaVu Sans Mono, Consolas"
    readonly property string family: {
        const installed = Qt.fontFamilies()
        for (const f of ((mono ? monoFonts + "," : "") + (panel.font ?? "")).split(",").map(s => s.trim()))
            if (installed.includes(f))
                return f
        return mono ? "monospace" : Application.font.family
    }

    function alpha(c, a) { return Qt.rgba(c.r, c.g, c.b, a) }

    function hex(value, fallback) { return /^#[0-9a-fA-F]{6}$/.test(value ?? "") ? value : fallback }
}
