import QtQuick

Item {
    id: root
    readonly property var snap: backend.snapshot
    readonly property var panel: snap.panel ?? ({})
    readonly property real zoom: panel.scale ?? 1
    readonly property var gh: snap.github ?? ({})
    property date now: new Date()

    width: Math.ceil(380 * zoom)
    height: Math.ceil(body.height * zoom)

    Theme { id: theme; panel: root.panel }
    Timer { interval: 30000; running: true; repeat: true; onTriggered: root.now = new Date() }
    Connections { target: backend; function onSnapshotChanged() { root.now = new Date() } }

    readonly property string problem: {
        if (!backend.connected) return "El servicio no responde. Ejecuta: systemctl --user start prodpanel"
        if (snap.config_error) return "Error en config.toml: " + snap.config_error
        if (gh.status === "disconnected") return "Para ver tu actividad de GitHub, ejecuta en una terminal: prodpanel login"
        if (gh.status === "error") return gh.error
        return ""
    }

    Rectangle {
        id: body
        width: 380
        height: content.height + 48
        scale: root.zoom
        transformOrigin: Item.TopLeft
        antialiasing: true
        radius: root.panel.radius ?? 22
        color: theme.background
        border { width: 1; color: theme.line }

        Column {
            id: content
            x: 24; y: 24
            width: parent.width - 48
            spacing: 24

            Item {
                width: parent.width
                height: title.height
                Label {
                    id: title
                    theme: theme_
                    readonly property string day: Qt.locale("es_ES").toString(root.now, "dddd, d 'de' MMMM")
                    text: day.charAt(0).toUpperCase() + day.slice(1)
                    font.pixelSize: 15; font.weight: Font.DemiBold
                }
                Label {
                    theme: theme_; secondary: true; font.pixelSize: 12
                    anchors { right: parent.right; baseline: title.baseline }
                    text: hover.hovered ? "Actualizar ↻"
                        : root.gh.data ? theme.ago(new Date(root.gh.data.synced_at), root.now)
                        : root.gh.status === "loading" ? "Conectando…" : ""
                    HoverHandler { id: hover; cursorShape: Qt.PointingHandCursor }
                    TapHandler { onTapped: backend.refresh() }
                }
            }

            Repeater {
                model: root.panel.widgets ?? ["focus"]
                Loader {
                    required property string modelData
                    readonly property string file: ({ focus: "FocusWidget.qml", stats: "StatsWidget.qml", activity: "ActivityWidget.qml", repos: "ReposWidget.qml" })[modelData] ?? ""
                    width: content.width
                    visible: item !== null && item.wanted
                    Component.onCompleted: if (file) setSource(file, {
                        theme: theme, snap: Qt.binding(() => root.snap), now: Qt.binding(() => root.now)
                    })
                }
            }

            Label {
                theme: theme_
                visible: root.problem !== ""
                width: parent.width
                text: root.problem
                secondary: true; font.pixelSize: 12
                wrapMode: Text.Wrap; elide: Text.ElideNone
            }
        }
    }
    readonly property var theme_: theme
}
