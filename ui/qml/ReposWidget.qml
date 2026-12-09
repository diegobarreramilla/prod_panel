import QtQuick

Column {
    id: root
    required property var theme
    required property var snap
    required property date now
    readonly property var repos: snap.github?.data?.repos ?? []
    readonly property bool wanted: repos.length > 0
    spacing: 8

    Label { theme: root.theme; text: "Repositorios recientes"; secondary: true; font.pixelSize: 12 }
    Column {
        width: parent.width
        Repeater {
            model: root.repos.slice(0, 4)
            Item {
                id: row
                required property var modelData
                width: parent.width
                height: 28
                Label {
                    theme: root.theme
                    anchors { left: parent.left; right: meta.left; rightMargin: 12; verticalCenter: parent.verticalCenter }
                    text: row.modelData.name.split("/").pop()
                    tabular: false
                    font.weight: Font.Medium
                    color: hover.hovered ? root.theme.accent : root.theme.ink
                }
                Label {
                    id: meta
                    theme: root.theme; secondary: true; font.pixelSize: 12
                    anchors { right: parent.right; verticalCenter: parent.verticalCenter }
                    // GitHub groups commits by day, so hours would be false precision.
                    text: {
                        const n = row.modelData.commits
                        const then = new Date(row.modelData.last), today = new Date(root.now)
                        const d = Math.round((new Date(today).setHours(0, 0, 0, 0) - new Date(then).setHours(0, 0, 0, 0)) / 86400000)
                        const when = d <= 0 ? "hoy" : d === 1 ? "ayer" : `hace ${d} d`
                        return `${n} ${n === 1 ? "commit" : "commits"} · ${when}`
                    }
                }
                HoverHandler { id: hover; cursorShape: Qt.PointingHandCursor }
                TapHandler { onTapped: Qt.openUrlExternally(row.modelData.url) }
            }
        }
    }
}
