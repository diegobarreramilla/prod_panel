import QtQuick
import ProdPanel

Column {
    id: root
    required property var ctx // the PanelView
    readonly property var theme: ctx.theme
    readonly property var tr: ctx.tr
    readonly property var gh: ctx.snap.github?.data ?? null
    readonly property int weeks: ctx.panel.weeks ?? 16
    readonly property int pitch: Math.max(4, Math.floor(width / weeks))
    readonly property int gap: Math.max(1, Math.round(pitch * 0.17))
    // Whole Sunday-first weeks, as GitHub sends them; the last may be partial.
    readonly property var days: {
        const all = gh?.days ?? []
        const tail = all.length % 7 || 7
        return all.slice(Math.max(0, all.length - tail - 7 * (weeks - 1)))
    }
    // Quartiles of active days, so one huge day does not flatten the rest.
    readonly property var cuts: {
        const v = days.map(d => d.count).filter(n => n > 0).sort((a, b) => a - b)
        return [0.25, 0.5, 0.75].map(q => v[Math.floor(q * (v.length - 1))] ?? 0)
    }
    property var hovered: null
    spacing: 10

    PText {
        theme: root.theme; secondary: true; font.pixelSize: 12
        width: parent.width
        text: root.hovered
            ? root.tr.n("activity.day", root.hovered.count, { date: root.tr.locale.toString(root.tr.localDate(root.hovered.date), root.tr.t("date.day")) })
            : root.tr.n("activity.total", root.gh?.year_total ?? 0)
    }
    Item {
        width: parent.width
        height: 7 * root.pitch - root.gap
        Repeater {
            model: root.days
            Rectangle {
                required property var modelData
                required property int index
                x: Math.floor(index / 7) * root.pitch
                y: (index % 7) * root.pitch
                width: root.pitch - root.gap; height: width
                radius: root.theme.corner(3); antialiasing: radius > 0
                readonly property int level: modelData.count === 0 ? 0 : 1 + root.cuts.filter(c => modelData.count > c).length
                color: level === 0 ? root.theme.track : root.theme.alpha(root.theme.accent, [0, 0.3, 0.52, 0.76, 1][level])
                HoverHandler { cursorShape: Qt.PointingHandCursor; onHoveredChanged: root.hovered = hovered ? modelData : null }
                TapHandler { onTapped: root.ctx.open(`https://github.com/${root.gh.login}?tab=overview&from=${modelData.date}&to=${modelData.date}`) }
            }
        }
    }
}
