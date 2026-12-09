import QtQuick

// The panel itself, without a window: the desktop and the settings preview
// both show it. A grid of equal tiles, each with one idea.
Item {
    id: view
    required property var snap
    required property bool connected
    property real maxWidth: 100000
    property date now: new Date()
    signal settingsRequested()

    function open(url) {
        if (/^https:\/\//.test(url)) Qt.openUrlExternally(url)
    }

    readonly property var panel: snap.config?.panel ?? ({})
    readonly property var gh: snap.github ?? ({})
    readonly property Theme theme: Theme { panel: view.panel }
    readonly property I18n tr: I18n { setting: view.snap.config?.general?.language ?? "auto" }
    readonly property Registry registry: Registry {}

    readonly property int side: 168
    readonly property int gap: ({ compact: 8, roomy: 20 })[panel.density] ?? 12
    readonly property real radius: theme.radius
    readonly property int columns: {
        const wanted = panel.columns > 0 ? panel.columns : panel.layout === "vertical" ? 2 : 4
        return Math.max(2, Math.min(wanted, Math.floor((maxWidth + gap) / (side + gap))))
    }

    // Where there is no terminal at hand, the notice itself is the button.
    readonly property bool canConnect: backend.standalone === true && connected && !snap.config_error
        && (gh.status === "disconnected" || gh.error_code === "unauthorized")
    readonly property string problem: {
        if (!connected && backend.standalone) return tr.t("problem.starting")
        if (!connected) return tr.t("problem.daemon", { cmd: "systemctl --user start prodpanel" })
        if (snap.config_error) return tr.t("problem.config", { detail: snap.config_error })
        if (canConnect) return tr.t("problem.connect")
        if (gh.status === "disconnected") return tr.t("problem.login", { cmd: "prodpanel login" })
        if (gh.status === "error") return gh.error_code ? tr.t("error." + gh.error_code, { detail: gh.error, cmd: "prodpanel login" }) : gh.error
        return ""
    }

    // Each tile goes to the first gap where it fits: [{ id, col, row, span }].
    // As text, so that unrelated updates do not rebuild the tiles.
    readonly property string gridKey: {
        const ids = (panel.widgets ?? ["focus"]).filter(id => registry.widgets[id]?.ready(snap))
        const used = [], out = []
        for (const id of ids) {
            const span = registry.widgets[id].span
            for (let row = 0, placed = false; !placed; row++) {
                if (!used[row]) used[row] = Array(columns).fill(false)
                for (let col = 0; col + span <= columns && !placed; col++) {
                    if (used[row].slice(col, col + span).some(x => x))
                        continue
                    used[row].fill(true, col, col + span)
                    out.push({ id, col, row, span })
                    placed = true
                }
            }
        }
        return JSON.stringify(out)
    }
    readonly property var grid: JSON.parse(gridKey)
    readonly property real gridWidth: at(Math.max(2, ...grid.map(t => t.col + t.span))) - gap
    readonly property real gridHeight: Math.max(0, at(Math.max(0, ...grid.map(t => t.row + 1))) - gap)
    function at(n) { return n * (side + gap) }

    // For the blur: [x, y, width, height] of everything with a background.
    readonly property var tiles: grid.map(t => Qt.rect(at(t.col), at(t.row), at(t.span) - gap, side))
        .concat(notice.visible ? [Qt.rect(0, notice.y, notice.width, notice.height)] : [])

    width: gridWidth
    height: gridHeight + (notice.visible ? gap + notice.height : 0)

    TapHandler { acceptedButtons: Qt.RightButton; onTapped: view.settingsRequested() }
    HoverHandler { id: over }

    Repeater {
        model: view.grid
        Tile {
            id: tile
            required property var modelData
            ctx: view
            x: view.at(modelData.col); y: view.at(modelData.row)
            width: view.at(modelData.span) - view.gap; height: view.side
            Loader {
                anchors { fill: parent; margins: 18 }
                Component.onCompleted: setSource(Qt.resolvedUrl(view.registry.widgets[tile.modelData.id].file), { ctx: view })
            }
        }
    }

    Tile {
        id: notice
        ctx: view
        visible: view.problem !== ""
        y: view.gridHeight > 0 ? view.gridHeight + view.gap : 0
        width: view.width; height: text.height + 28
        HoverHandler { enabled: view.canConnect; cursorShape: Qt.PointingHandCursor }
        TapHandler { enabled: view.canConnect; onTapped: backend.connectGitHub() }
        PText {
            id: text
            theme: view.theme; secondary: true; font.pixelSize: 12
            x: 18; y: 14; width: parent.width - 36
            text: view.problem
            wrapMode: Text.Wrap; elide: Text.ElideNone
        }
    }

    Item { // settings, only while pointing at the panel: two sliders
        id: gear
        visible: over.hovered && view.grid.length > 0
        // In the margin of the first tile, where no tile has content.
        x: view.at(view.grid[0]?.span ?? 1) - view.gap - 18; y: 6
        width: 11; height: 11
        readonly property color ink: gearHover.hovered ? view.theme.accent : view.theme.ink2
        Repeater {
            model: [{ y: 2.5, knob: 6 }, { y: 7.5, knob: 1 }]
            Item {
                required property var modelData
                Rectangle { y: modelData.y; width: 11; height: 1; color: gear.ink }
                Rectangle { x: modelData.knob; y: modelData.y - 1.5; width: 4; height: 4; radius: 2; antialiasing: true; color: gear.ink }
            }
        }
        HoverHandler { id: gearHover; margin: 6; cursorShape: Qt.PointingHandCursor }
        TapHandler { margin: 6; onTapped: view.settingsRequested() }
    }
}
