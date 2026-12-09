import QtQuick
import ProdPanel

// Today's time against the goal.
Item {
    id: root
    required property var ctx // the PanelView
    readonly property var focus_: ctx.snap.focus ?? ({ today: 0, goal: 1, project: "" })

    Ring {
        square: root.ctx.theme.square
        anchors.centerIn: parent
        width: 124; height: 124
        thickness: 10
        value: root.focus_.today / root.focus_.goal
        color: root.ctx.theme.accent; track: root.ctx.theme.track
    }
    Column {
        anchors.centerIn: parent
        spacing: 1
        Row {
            anchors.horizontalCenter: parent.horizontalCenter
            Repeater {
                // h and m are read everywhere, and nothing longer fits.
                model: {
                    const h = Math.floor(root.focus_.today / 3600), m = Math.floor(root.focus_.today % 3600 / 60)
                    return h > 0 ? [[h, "h"], [m, "m"]] : [[m, "m"]]
                }
                Row {
                    required property var modelData
                    required property int index
                    leftPadding: index > 0 ? 4 : 0
                    PText { id: num; theme: root.ctx.theme; text: modelData[0]; tabular: false; font.pixelSize: 26; font.weight: Font.DemiBold; font.letterSpacing: -0.5 }
                    PText { theme: root.ctx.theme; secondary: true; text: modelData[1]; font.pixelSize: 13; font.weight: Font.Medium; anchors.baseline: num.baseline }
                }
            }
        }
        Link {
            ctx: root.ctx; secondary: true; font.pixelSize: 11
            visible: text !== ""
            anchors.horizontalCenter: parent.horizontalCenter
            width: Math.min(implicitWidth, 80)
            text: root.focus_.project && root.ctx.panel.private ? root.ctx.tr.t("repos.hidden") : root.focus_.project
            url: root.focus_.url ?? ""
        }
    }
}
