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
    readonly property real step: (width - (pitch - gap)) / (weeks - 1) // both edges flush with the margins
    // The day pointed at; otherwise, today.
    readonly property var pointed: grid.dayAt(hover.hovered ? hover.point.position : null)
    readonly property string today: Qt.formatDate(ctx.now, "yyyy-MM-dd")
    readonly property var day: pointed ?? days.find(d => d.date === today) ?? null

    Avatar { id: face; ctx: root.ctx; login: root.gh?.login ?? ""; size: 18 }
    TileTitle {
        ctx: root.ctx
        anchors { left: face.right; leftMargin: 8; right: parent.right }
        text: root.gh?.login ?? ""
        url: "https://github.com/" + text
        detail: {
            if (!root.day)
                return ""
            const when = root.day.date === root.today ? root.tr.t("time.today") : root.tr.locale.toString(root.tr.localDate(root.day.date), root.tr.t("date.day"))
            const text = root.tr.n("activity.day", root.day.count, { date: when })
            return text.charAt(0).toUpperCase() + text.slice(1)
        }
    }
    Item {
        id: grid
        anchors.bottom: parent.bottom
        width: parent.width; height: 7 * root.pitch - root.gap

        function dayAt(p) {
            if (!p)
                return null
            const col = Math.floor((p.x + root.gap / 2) / root.step), row = Math.floor((p.y + root.gap / 2) / root.pitch)
            return row < 0 || row > 6 ? null : root.days[col * 7 + row] ?? null
        }
        HoverHandler { id: hover; cursorShape: root.pointed ? Qt.PointingHandCursor : Qt.ArrowCursor }
        TapHandler {
            onTapped: point => {
                const d = grid.dayAt(point.position)
                if (d)
                    root.ctx.open(`https://github.com/${root.gh.login}?tab=overview&from=${d.date}&to=${d.date}`)
            }
        }
        Repeater {
            model: root.days
            Rectangle {
                required property var modelData
                required property int index
                x: Math.round(Math.floor(index / 7) * root.step)
                y: (index % 7) * root.pitch
                width: root.pitch - root.gap; height: width
                radius: root.ctx.theme.corner(3); antialiasing: true
                readonly property int level: modelData.count === 0 ? 0 : 1 + root.cuts.filter(c => modelData.count > c).length
                color: level === 0 ? root.ctx.theme.track : root.ctx.theme.alpha(root.ctx.theme.accent, [0, 0.3, 0.52, 0.76, 1][level])
            }
        }
    }
}
