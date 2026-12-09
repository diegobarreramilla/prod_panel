import QtQuick
import ProdPanel

Column {
    id: root
    required property var ctx // the PanelView
    readonly property var theme: ctx.theme
    readonly property var tr: ctx.tr
    readonly property var snap: ctx.snap
    readonly property var panel: ctx.panel
    readonly property var focus_: snap.focus ?? ({ today: 0, goal: 1, project: "", week: [] })
    readonly property bool ring: (root.panel.ring ?? true) && width >= 236
    property var hovered: null
    spacing: 18

    Item {
        width: parent.width
        height: 78

        Column {
            spacing: 2
            anchors.verticalCenter: parent.verticalCenter
            PText { theme: root.theme; text: root.tr.t("focus.title"); secondary: true }
            Row {
                spacing: 3
                Repeater {
                    model: {
                        const h = Math.floor(root.focus_.today / 3600), m = Math.floor(root.focus_.today % 3600 / 60)
                        return h > 0 ? [[h, root.tr.t("unit.hour")], [m, root.tr.t("unit.minute")]] : [[m, root.tr.t("unit.minute")]]
                    }
                    Row {
                        required property var modelData
                        spacing: 3
                        PText { id: num; theme: root.theme; text: modelData[0]; font.pixelSize: 38; font.weight: Font.DemiBold; font.letterSpacing: -1 }
                        PText { theme: root.theme; text: modelData[1]; secondary: true; font.pixelSize: 16; rightPadding: 5; anchors.baseline: num.baseline }
                    }
                }
            }
            Link {
                ctx: root.ctx; secondary: true
                url: root.focus_.project ? root.focus_.url ?? "" : ""
                width: Math.min(implicitWidth, limit)
                readonly property real limit: root.width - (root.ring ? 84 : 0)
                text: root.focus_.project ? root.tr.t("focus.now", { project: root.panel.private ? root.tr.t("repos.hidden") : root.focus_.project })
                    : root.tr.t("focus.goal", { time: root.tr.duration(root.focus_.goal) })
            }
        }
        Ring {
            visible: root.ring
            width: 72; height: 72
            anchors { right: parent.right; verticalCenter: parent.verticalCenter }
            value: root.focus_.today / root.focus_.goal
            color: root.theme.accent; track: root.theme.track
            PText {
                theme: root.theme
                anchors.centerIn: parent
                text: `${Math.round(100 * root.focus_.today / root.focus_.goal)}%`
                font.weight: Font.DemiBold; font.pixelSize: 14
            }
        }
    }

    Column {
        visible: root.panel.chart ?? true
        width: parent.width
        spacing: 10
        PText {
            theme: root.theme; secondary: true; font.pixelSize: 12
            width: parent.width
            text: {
                if (root.hovered)
                    return `${root.tr.locale.toString(root.tr.localDate(root.hovered.date), root.tr.t("date.weekday"))}: ${root.tr.duration(root.hovered.seconds)}`
                const total = root.focus_.week.reduce((a, d) => a + d.seconds, 0)
                return root.tr.t("focus.week", { time: root.tr.duration(total) })
            }
        }
        Row {
            id: bars
            width: parent.width
            readonly property real peak: Math.max(3600, ...root.focus_.week.map(d => d.seconds))
            Repeater {
                model: root.focus_.week
                Item {
                    id: day
                    required property var modelData
                    required property int index
                    readonly property bool today: index === root.focus_.week.length - 1
                    width: bars.width / 7
                    height: 72
                    Rectangle {
                        width: Math.min(22, parent.width * 0.6); radius: root.theme.corner(4); antialiasing: true
                        height: Math.max(3, 52 * day.modelData.seconds / bars.peak)
                        anchors { bottom: letter.top; bottomMargin: 5; horizontalCenter: parent.horizontalCenter }
                        color: day.modelData.seconds === 0 ? root.theme.track
                             : day.today || hover.hovered ? root.theme.accent : root.theme.alpha(root.theme.accent, 0.42)
                    }
                    PText {
                        id: letter
                        theme: root.theme; secondary: !day.today; font.pixelSize: 11
                        font.weight: day.today ? Font.DemiBold : Font.Normal
                        anchors { bottom: parent.bottom; horizontalCenter: parent.horizontalCenter }
                        text: root.tr.locale.dayName(root.tr.localDate(day.modelData.date).getDay(), Locale.NarrowFormat)
                    }
                    HoverHandler { id: hover; onHoveredChanged: root.hovered = hovered ? day.modelData : null }
                }
            }
        }
    }
}
