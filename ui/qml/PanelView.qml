import QtQuick

// The panel itself, without a window: the desktop and the settings preview
// both show it. A grid of equal tiles, each with one idea.
Item {
    id: view
    required property var snap
    required property bool connected
    property real maxWidth: 100000
    property date now: new Date()
    // On a phone: fingers instead of a pointer, and the app chooses the columns.
    property bool touch: false
    property int wantedColumns: 0
    signal settingsRequested()
    // The task editor, for a new task (null) or to change one.
    signal taskEditRequested(var task)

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
        const wanted = wantedColumns > 0 ? wantedColumns : panel.columns > 0 ? panel.columns : panel.layout === "vertical" ? 2 : 4
        return Math.max(2, Math.min(wanted, Math.floor((maxWidth + gap) / (side + gap))))
    }

    // Connecting GitHub happens here: the notice asks for it, then shows the
    // code to type on github.com, and a click opens that page.
    readonly property var login: gh.login ?? null
    readonly property bool canConnect: connected && !snap.config_error && !login
        && (gh.status === "disconnected" || gh.error_code === "unauthorized" || /^login_/.test(gh.error_code ?? ""))
    // Texts that say "click" have a "touch." version that says "tap".
    readonly property string tap: touch ? "touch." : ""
    readonly property string problem: {
        if (!connected && backend.standalone) return tr.t("problem.starting")
        if (!connected) return tr.t("problem.daemon", { cmd: "systemctl --user start prodpanel" })
        if (snap.config_error) return tr.t("problem.config", { detail: snap.config_error })
        // The code is all GitHub sends: letters, digits and a dash.
        if (login) return tr.t(tap + "problem.login_code", { code: `<b>${login.user_code.replace(/[^\w-]/g, "")}</b>`, url: login.url.replace("https://", "") })
        if (canConnect && /^login_/.test(gh.error_code ?? "")) return tr.t(tap + "error." + gh.error_code)
        if (canConnect && gh.error_code === "unauthorized") return tr.t(tap + "problem.reconnect")
        if (canConnect) return tr.t(tap + "problem.connect")
        if (gh.status === "error") return gh.error_code ? tr.t("error." + gh.error_code, { detail: gh.error, cmd: "prodpanel login" }) : gh.error
        return ""
    }

    // Each tile goes to the first gap where it fits: [{ id, col, row, span, rows }].
    // As text, so that unrelated updates do not rebuild the tiles.
    readonly property string gridKey: {
        const ids = (panel.widgets ?? ["focus"]).filter(id => registry.widgets[id]?.ready(snap))
        const used = [], out = []
        const free = (row, col, span, rows) => {
            for (let r = row; r < row + rows; r++) {
                if (!used[r]) used[r] = Array(columns).fill(false)
                if (used[r].slice(col, col + span).some(x => x)) return false
            }
            return true
        }
        for (const id of ids) {
            const span = Math.min(registry.widgets[id].span, columns), rows = registry.widgets[id].rows ?? 1
            for (let row = 0, placed = false; !placed; row++) {
                for (let col = 0; col + span <= columns && !placed; col++) {
                    if (!free(row, col, span, rows))
                        continue
                    for (let r = row; r < row + rows; r++)
                        used[r].fill(true, col, col + span)
                    out.push({ id, col, row, span, rows })
                    placed = true
                }
            }
        }
        return JSON.stringify(out)
    }
    readonly property var grid: JSON.parse(gridKey)
    readonly property real gridWidth: at(Math.max(2, ...grid.map(t => t.col + t.span))) - gap
    readonly property real gridHeight: Math.max(0, at(Math.max(0, ...grid.map(t => t.row + t.rows))) - gap)
    function at(n) { return n * (side + gap) }

    // For the blur: [x, y, width, height] of everything with a background.
    readonly property var tiles: grid.map(t => Qt.rect(at(t.col), at(t.row), at(t.span) - gap, at(t.rows) - gap))
        .concat(notice.visible ? [Qt.rect(0, notice.y, notice.width, notice.height)] : [])

    width: gridWidth
    height: gridHeight + (notice.visible ? gap + notice.height : 0)

    TapHandler { enabled: !view.touch; acceptedButtons: Qt.RightButton; onTapped: view.settingsRequested() }
    HoverHandler { id: over }

    Repeater {
        model: view.grid
        Tile {
            id: tile
            required property var modelData
            ctx: view
            x: view.at(modelData.col); y: view.at(modelData.row)
            width: view.at(modelData.span) - view.gap; height: view.at(modelData.rows) - view.gap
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
        HoverHandler { enabled: view.canConnect || !!view.login; cursorShape: Qt.PointingHandCursor }
        TapHandler {
            enabled: view.canConnect || !!view.login
            onTapped: {
                if (view.login) {
                    clipboard.text = view.login.user_code
                    clipboard.selectAll()
                    clipboard.copy()
                    view.open(view.login.url)
                } else {
                    backend.connectGitHub()
                }
            }
        }
        PText {
            id: text
            theme: view.theme; secondary: true; font.pixelSize: 12
            x: 18; y: 14; width: parent.width - 36
            text: view.problem
            textFormat: view.login ? Text.StyledText : Text.PlainText
            wrapMode: Text.Wrap; elide: Text.ElideNone
        }
    }

    TextEdit { id: clipboard; visible: false } // Qt Quick's way to the clipboard

    Item { // settings, only while pointing at the panel: two sliders
        id: gear
        visible: over.hovered && view.grid.length > 0 && !view.touch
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
