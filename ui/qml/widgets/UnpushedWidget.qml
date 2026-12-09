import QtQuick
import ProdPanel

Column {
    id: root
    required property var ctx // the PanelView
    readonly property var repos: ctx.snap.unpushed ?? []
    readonly property int shown: 4
    spacing: 8

    PText {
        theme: root.ctx.theme; secondary: true; font.pixelSize: 12
        width: parent.width
        text: root.ctx.tr.t("widget.unpushed") + (root.repos.length > root.shown ? ` (${root.repos.length})` : "")
    }
    Column {
        width: parent.width
        Repeater {
            model: root.repos.slice(0, root.shown)
            Item {
                id: row
                required property var modelData
                width: parent.width
                height: 28
                Rectangle {
                    visible: hover.hovered
                    anchors { fill: parent; leftMargin: -8; rightMargin: -8 }
                    radius: root.ctx.theme.corner(6)
                    color: root.ctx.theme.alpha(root.ctx.theme.ink, 0.06)
                }
                Link {
                    ctx: root.ctx
                    anchors.verticalCenter: parent.verticalCenter
                    width: Math.min(implicitWidth, row.width - meta.width - 12)
                    text: root.ctx.panel.private ? root.ctx.tr.t("repos.hidden") : row.modelData.name
                    url: row.modelData.url
                    font.weight: Font.Medium
                }
                PText {
                    id: meta
                    theme: root.ctx.theme; secondary: true; font.pixelSize: 12
                    anchors { right: parent.right; verticalCenter: parent.verticalCenter }
                    text: [row.modelData.commits ? root.ctx.tr.n("repos.commits", row.modelData.commits) : "",
                           row.modelData.changes ? root.ctx.tr.n("unpushed.changes", row.modelData.changes) : ""].filter(s => s).join(" · ")
                }
                HoverHandler { id: hover }
            }
        }
    }
}
