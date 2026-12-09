import QtQuick

// The panel itself, without a window: the desktop and the settings preview
// both show it.
Rectangle {
    id: view
    required property var snap
    required property bool connected
    property real maxWidth: 100000
    property date now: new Date()
    signal refreshRequested()
    signal settingsRequested()

    function open(url) {
        if (/^https:\/\//.test(url)) Qt.openUrlExternally(url)
    }

    readonly property var panel: snap.config?.panel ?? ({})
    readonly property var gh: snap.github ?? ({})
    readonly property bool horizontal: panel.layout !== "vertical"
    readonly property int pad: ({ compact: 16, roomy: 32 })[panel.density] ?? 24
    readonly property Theme theme: Theme { panel: view.panel }
    readonly property I18n tr: I18n { setting: view.snap.config?.general?.language ?? "auto" }
    readonly property Registry registry: Registry {}

    readonly property string problem: {
        if (!connected) return tr.t("problem.daemon", { cmd: "systemctl --user start prodpanel" })
        if (snap.config_error) return tr.t("problem.config", { detail: snap.config_error })
        if (gh.status === "disconnected") return tr.t("problem.login", { cmd: "prodpanel login" })
        if (gh.status === "error") return gh.error_code ? tr.t("error." + gh.error_code, { detail: gh.error, cmd: "prodpanel login" }) : gh.error
        return ""
    }

    // Rows of sections. As text, so that unrelated updates do not rebuild them.
    readonly property string rowsKey: {
        const ids = (panel.widgets ?? ["focus"]).filter(id => registry.widgets[id]?.ready(snap))
        const rows = []
        let open = null, weight = 0
        for (const id of ids) {
            if (!horizontal || registry.widgets[id].strip) {
                rows.push([id])
                open = null
            } else if (open && weight + registry.widgets[id].weight <= 100) {
                open.push(id)
                weight += registry.widgets[id].weight
            } else {
                rows.push(open = [id])
                weight = registry.widgets[id].weight
            }
        }
        return JSON.stringify(rows)
    }

    width: Math.round(Math.min(maxWidth, panel.width > 0 ? panel.width : horizontal ? 1040 : 380))
    height: content.height + 2 * pad
    radius: panel.radius ?? 6
    antialiasing: radius > 0
    color: theme.background
    border { width: (panel.border ?? true) ? 1 : 0; color: theme.line }

    TapHandler { acceptedButtons: Qt.RightButton; onTapped: view.settingsRequested() }

    Column {
        id: content
        x: view.pad; y: view.pad
        width: view.width - 2 * view.pad
        spacing: view.pad

        Item {
            visible: view.panel.header ?? true
            width: parent.width
            height: title.height
            PText {
                id: title
                theme: view.theme
                anchors { left: parent.left; right: sync.left; rightMargin: 12 }
                readonly property string day: view.tr.locale.toString(view.now, view.tr.t("date.header"))
                text: day.charAt(0).toUpperCase() + day.slice(1)
                font.pixelSize: 15; font.weight: Font.DemiBold
            }
            PText {
                id: sync
                theme: view.theme; secondary: true; font.pixelSize: 12
                anchors { right: profile.visible ? profile.left : gear.left; rightMargin: 16; baseline: title.baseline }
                text: hover.hovered ? view.tr.t("header.refresh") + " ↻"
                    : view.gh.data ? view.tr.ago(new Date(view.gh.data.synced_at), view.now)
                    : view.gh.status === "loading" ? view.tr.t("header.connecting") : ""
                HoverHandler { id: hover; cursorShape: Qt.PointingHandCursor }
                TapHandler { onTapped: view.refreshRequested() }
            }
            Row {
                id: profile
                visible: !!view.gh.data?.login
                spacing: 7
                anchors { right: gear.left; rightMargin: 16; verticalCenter: title.verticalCenter }
                Avatar { ctx: view; login: view.gh.data?.login ?? ""; size: 20 }
                Link {
                    ctx: view
                    visible: view.width >= 480 // the avatar is enough
                    anchors.verticalCenter: parent.verticalCenter
                    text: view.gh.data?.login ?? ""
                    url: "https://github.com/" + text
                    font.pixelSize: 12; font.weight: Font.Medium
                }
            }
            Item { // settings button: two sliders
                id: gear
                width: 16; height: 16
                anchors { right: parent.right; verticalCenter: title.verticalCenter }
                readonly property color ink: gearHover.hovered ? view.theme.accent : view.theme.ink2
                Repeater {
                    model: [{ y: 4, knob: 9 }, { y: 11, knob: 2 }]
                    Item {
                        required property var modelData
                        Rectangle { y: modelData.y; width: 16; height: 1.5; color: gear.ink }
                        Rectangle { x: modelData.knob; y: modelData.y - 2; width: 5; height: 5; radius: 2.5; antialiasing: true; color: gear.ink }
                    }
                }
                HoverHandler { id: gearHover; margin: 8; cursorShape: Qt.PointingHandCursor }
                TapHandler { margin: 8; onTapped: view.settingsRequested() }
            }
        }

        Repeater {
            model: JSON.parse(view.rowsKey)
            Column {
                id: row
                required property var modelData
                required property int index
                readonly property real total: modelData.reduce((a, id) => a + (view.registry.widgets[id].weight ?? 1), 0)
                readonly property real gutter: view.pad * 2
                width: content.width
                spacing: view.pad

                Rectangle {
                    visible: (view.panel.separators ?? true) && (row.index > 0 || (view.panel.header ?? true))
                    width: parent.width; height: 1
                    color: view.theme.line
                }
                Row {
                    id: cells
                    spacing: row.gutter
                    Repeater {
                        model: row.modelData
                        Item {
                            id: cell
                            required property string modelData
                            required property int index
                            width: Math.floor((row.width - row.gutter * (row.modelData.length - 1))
                                * (view.registry.widgets[modelData].weight ?? 1) / row.total)
                            height: loader.height
                            Rectangle {
                                visible: cell.index > 0 && (view.panel.separators ?? true)
                                x: -row.gutter / 2; width: 1; height: cells.height
                                color: view.theme.line
                            }
                            Loader {
                                id: loader
                                width: cell.width
                                Component.onCompleted: setSource(Qt.resolvedUrl(view.registry.widgets[cell.modelData].file), { ctx: view })
                            }
                        }
                    }
                }
            }
        }

        PText {
            theme: view.theme
            visible: view.problem !== ""
            width: parent.width
            text: view.problem
            secondary: true; font.pixelSize: 12
            wrapMode: Text.Wrap; elide: Text.ElideNone
        }
    }
}
