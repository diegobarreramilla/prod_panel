import QtQuick

// Pull requests under a title. Children of each row's left end come from lead.
Column {
    id: root
    required property var ctx // the PanelView
    required property var pulls
    property int total: pulls.length
    property string title
    property string url
    property Component lead
    property var note: p => "" // text at the end of the second line
    readonly property int shown: 3
    spacing: 8

    Link {
        ctx: root.ctx; secondary: true; font.pixelSize: 12
        width: Math.min(implicitWidth, root.width)
        text: root.total > root.shown ? `${root.title} (${root.ctx.tr.number(root.total)})` : root.title
        url: root.url
    }
    Column {
        width: parent.width
        Repeater {
            model: root.pulls.slice(0, root.shown)
            Item {
                id: row
                required property var modelData
                readonly property bool hidden: root.ctx.panel.private ?? false
                width: parent.width
                height: 44

                Rectangle {
                    visible: hover.hovered
                    anchors { fill: parent; leftMargin: -8; rightMargin: -8 }
                    radius: root.ctx.theme.corner(6)
                    color: root.ctx.theme.alpha(root.ctx.theme.ink, 0.06)
                }
                Loader {
                    anchors { left: parent.left; verticalCenter: parent.verticalCenter }
                    sourceComponent: root.lead
                    readonly property var pull: row.modelData
                }
                Column {
                    anchors { left: parent.left; leftMargin: 28; right: parent.right; verticalCenter: parent.verticalCenter }
                    spacing: 1
                    Link {
                        ctx: root.ctx
                        width: Math.min(implicitWidth, parent.width)
                        text: row.hidden ? root.ctx.tr.t("repos.hidden") : row.modelData.title
                        url: row.modelData.url
                        font.weight: Font.Medium
                    }
                    Row {
                        width: parent.width
                        Link {
                            id: repo
                            ctx: root.ctx; secondary: true; font.pixelSize: 12
                            visible: !row.hidden
                            width: Math.min(implicitWidth, parent.width - 12)
                            text: `${row.modelData.repo.split("/").pop()} #${row.modelData.number}`
                            url: "https://github.com/" + row.modelData.repo
                        }
                        PText {
                            readonly property string note: root.note(row.modelData)
                            theme: root.ctx.theme; secondary: true; font.pixelSize: 12
                            width: Math.max(0, parent.width - (repo.visible ? repo.width : 0))
                            text: note && repo.visible ? " · " + note : note
                        }
                    }
                }
                HoverHandler { id: hover }
            }
        }
    }
}
