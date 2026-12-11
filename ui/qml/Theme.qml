import QtQuick

// Design tokens. Everything visual is derived from surface, ink and accent,
// except the task priorities, which take three colors from each palette.
// A preset may also carry a style: square corners, a monospaced font and a
// frame that lights up with the accent when pointed at (omarchy).
QtObject {
    id: theme
    property var panel: ({})

    readonly property var presets: ({
        "light":       { surface: "#f6f6f8", ink: "#1d1d1f", accent: "#0071e3",
                         high: "#ff3b30", medium: "#ff9500", low: "#30b0c7" },
        "dark":        { surface: "#1c1c1e", ink: "#f5f5f7", accent: "#409cff",
                         high: "#ff453a", medium: "#ff9f0a", low: "#64d2ff" },
        "nord":        { surface: "#2e3440", ink: "#eceff4", accent: "#88c0d0",
                         high: "#bf616a", medium: "#ebcb8b", low: "#81a1c1" },
        "catppuccin":  { surface: "#1e1e2e", ink: "#cdd6f4", accent: "#cba6f7",
                         high: "#f38ba8", medium: "#fab387", low: "#74c7ec" },
        "tokyo-night": { surface: "#1a1b26", ink: "#c0caf5", accent: "#7aa2f7",
                         high: "#f7768e", medium: "#e0af68", low: "#7dcfff" },
        "gruvbox":     { surface: "#282828", ink: "#ebdbb2", accent: "#fabd2f",
                         high: "#fb4934", medium: "#fe8019", low: "#83a598" },
        "dracula":     { surface: "#282a36", ink: "#f8f8f2", accent: "#ff79c6",
                         high: "#ff5555", medium: "#ffb86c", low: "#8be9fd" },
        "rose-pine":   { surface: "#191724", ink: "#e0def4", accent: "#ebbcba",
                         high: "#eb6f92", medium: "#f6c177", low: "#9ccfd8" },
        "everforest":  { surface: "#2d353b", ink: "#d3c6aa", accent: "#a7c080",
                         high: "#e67e80", medium: "#dbbc7f", low: "#7fbbb3" },
        "solarized":   { surface: "#fdf6e3", ink: "#073642", accent: "#268bd2",
                         high: "#dc322f", medium: "#b58900", low: "#2aa198" },
        // Omarchy's default look: Tokyo Night on a tiling desktop.
        "omarchy":     { surface: "#1a1b26", ink: "#a9b1d6", accent: "#7aa2f7",
                         high: "#f7768e", medium: "#e0af68", low: "#7dcfff", square: true, mono: true, frame: 2 }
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

    // Task priorities 1 to 3; 0 (none) is neutral. Also overdue dates.
    readonly property color low: preset.low
    readonly property color medium: preset.medium
    readonly property color high: preset.high
    function priority(p) { return [alpha(ink, 0.38), low, medium, high][p] ?? alpha(ink, 0.38) }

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
