import QtQuick

Column {
    id: root
    required property var theme
    required property var snap
    required property date now
    readonly property var gh: snap.github?.data ?? null
    readonly property int weeks: 22
    readonly property int cell: 12
    readonly property real gap: (width - cell * weeks) / (weeks - 1)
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
    readonly property bool wanted: gh !== null
    spacing: 8

    Label {
        theme: root.theme; secondary: true; font.pixelSize: 12
        width: parent.width
        text: root.hovered
            ? `${Qt.locale("es_ES").toString(root.theme.localDate(root.hovered.date), "d 'de' MMMM")}: ${root.hovered.count} ${root.hovered.count === 1 ? "contribución" : "contribuciones"}`
            : `${Qt.locale("es_ES").toString(root.gh?.year_total ?? 0)} contribuciones en el último año`
    }
    Item {
        width: parent.width
        height: 7 * root.cell + 6 * 3
        Repeater {
            model: root.days
            Rectangle {
                required property var modelData
                required property int index
                x: Math.round(Math.floor(index / 7) * (root.cell + root.gap))
                y: (index % 7) * (root.cell + 3)
                width: root.cell; height: root.cell; radius: 3; antialiasing: true
                readonly property int level: modelData.count === 0 ? 0 : 1 + root.cuts.filter(c => modelData.count > c).length
                color: level === 0 ? root.theme.track : root.theme.alpha(root.theme.accent, [0, 0.3, 0.52, 0.76, 1][level])
                HoverHandler { onHoveredChanged: root.hovered = hovered ? modelData : null }
            }
        }
    }
}
