import QtQuick
import ProdPanel

Column {
    id: root
    required property var ctx // the PanelView
    readonly property var theme: ctx.theme
    readonly property var tr: ctx.tr
    readonly property var snap: ctx.snap
    readonly property var panel: ctx.panel
    readonly property var repos: snap.github?.data?.repos ?? []
    spacing: 8

    PText { theme: root.theme; text: root.tr.t("repos.title"); secondary: true; font.pixelSize: 12 }
    Column {
        width: parent.width
        Repeater {
            model: root.repos.slice(0, root.panel.repos_count ?? 6)
            Item {
                id: row
                required property var modelData
                width: parent.width
                height: 28
                PText {
                    theme: root.theme
                    anchors { left: parent.left; right: meta.left; rightMargin: 12; verticalCenter: parent.verticalCenter }
                    text: root.panel.private ? root.tr.t("repos.hidden") : row.modelData.name.split("/").pop()
                    tabular: false
                    font.weight: Font.Medium
                    color: hover.hovered ? root.theme.accent : root.theme.ink
                }
                PText {
                    id: meta
                    theme: root.theme; secondary: true; font.pixelSize: 12
                    anchors { right: parent.right; verticalCenter: parent.verticalCenter }
                    // GitHub groups commits by day, so hours would be false precision.
                    text: {
                        const n = row.modelData.commits
                        const then = new Date(row.modelData.last), today = new Date(root.ctx.now)
                        const d = Math.round((new Date(today).setHours(0, 0, 0, 0) - new Date(then).setHours(0, 0, 0, 0)) / 86400000)
                        const when = d <= 0 ? root.tr.t("time.today") : d === 1 ? root.tr.t("time.yesterday") : root.tr.t("time.days", { n: d })
                        return `${root.tr.n("repos.commits", n)} · ${when}`
                    }
                }
                HoverHandler { id: hover; cursorShape: Qt.PointingHandCursor }
                TapHandler { onTapped: Qt.openUrlExternally(row.modelData.url) }
            }
        }
    }
}
