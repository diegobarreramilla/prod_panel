import QtQuick
import ProdPanel

// GitHub's contribution calendar, under the account it belongs to.
Item {
    id: root
    required property var ctx // the PanelView
    readonly property var tr: ctx.tr
    readonly property var gh: ctx.snap.github?.data ?? null
    readonly property int gap: 3
    readonly property int pitch: Math.floor((height - 28 + gap) / 7)
    readonly property int weeks: Math.floor((width + gap) / pitch)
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

    Avatar { id: face; ctx: root.ctx; login: root.gh?.login ?? ""; size: 18 }
    TileTitle {
        ctx: root.ctx
        anchors { left: face.right; leftMargin: 8; right: parent.right }
        text: root.gh?.login ?? ""
        url: "https://github.com/" + text
        detail: root.hovered ? root.tr.n("activity.day", root.hovered.count, { date: root.tr.locale.toString(root.tr.localDate(root.hovered.date), root.tr.t("date.day")) }) : ""
    }
    Item {
        anchors.bottom: parent.bottom
        width: parent.width; height: 7 * root.pitch - root.gap
        Repeater {
            model: root.days
            Rectangle {
                required property var modelData
                required property int index
                // Whole pixels, and both edges flush with the margins.
                x: Math.round(Math.floor(index / 7) * (root.width - width) / (root.weeks - 1))
                y: (index % 7) * root.pitch
                width: root.pitch - root.gap; height: width
                radius: 3; antialiasing: true
                readonly property int level: modelData.count === 0 ? 0 : 1 + root.cuts.filter(c => modelData.count > c).length
                color: level === 0 ? root.ctx.theme.track : root.ctx.theme.alpha(root.ctx.theme.accent, [0, 0.3, 0.52, 0.76, 1][level])
                HoverHandler { cursorShape: Qt.PointingHandCursor; onHoveredChanged: { if (hovered) root.hovered = modelData; else if (root.hovered === modelData) root.hovered = null } }
                TapHandler { onTapped: root.ctx.open(`https://github.com/${root.gh.login}?tab=overview&from=${modelData.date}&to=${modelData.date}`) }
            }
        }
    }
}
