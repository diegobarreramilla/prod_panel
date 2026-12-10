import QtQuick
import ProdPanel

// Time in the last seven days.
Item {
    id: root
    required property var ctx // the PanelView
    readonly property var week: ctx.snap.focus?.week ?? []
    readonly property real peak: Math.max(3600, ...week.map(d => d.seconds))
    property int hoveredDay: -1
    readonly property var hovered: week[hoveredDay] ?? null
    readonly property int seconds: hovered ? hovered.seconds : week.reduce((a, d) => a + d.seconds, 0)

    PText {
        theme: root.ctx.theme
        width: parent.width
        text: root.ctx.tr.duration(root.seconds)
        font.pixelSize: 17; font.weight: Font.DemiBold
    }
    PText {
        theme: root.ctx.theme; secondary: true; font.pixelSize: 11
        y: 23; width: parent.width
        text: root.hovered ? root.ctx.tr.locale.toString(root.ctx.tr.localDate(root.hovered.date), root.ctx.tr.t("date.weekday")) : root.ctx.theme.title(root.ctx.tr.t("widget.week"))
    }
    Row {
        anchors.bottom: parent.bottom
        width: parent.width; height: 76
        Repeater {
            model: root.week
            Item {
                id: day
                required property var modelData
                required property int index
                width: parent.width / 7; height: parent.height
                Rectangle {
                    anchors { bottom: parent.bottom; horizontalCenter: parent.horizontalCenter }
                    width: 10; radius: root.ctx.theme.corner(5)
                    antialiasing: true
                    height: Math.max(10, parent.height * day.modelData.seconds / root.peak)
                    color: day.modelData.seconds === 0 ? root.ctx.theme.track
                         : day.index === 6 || hover.hovered ? root.ctx.theme.accent : root.ctx.theme.alpha(root.ctx.theme.accent, 0.4)
                }
                HoverHandler { id: hover; onHoveredChanged: { if (hovered) root.hoveredDay = day.index; else if (root.hoveredDay === day.index) root.hoveredDay = -1 } }
            }
        }
    }
}
