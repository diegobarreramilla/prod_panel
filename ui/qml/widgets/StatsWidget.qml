import QtQuick
import ProdPanel

Grid {
    id: root
    required property var ctx // the PanelView
    readonly property var theme: ctx.theme
    readonly property var ids: (ctx.panel.stats ?? []).filter(id => ctx.registry.stats[id])
    columns: Math.max(1, Math.min(ids.length, Math.floor(width / 108)))
    rowSpacing: 16

    Repeater {
        model: root.ids
        Item {
            id: tile
            required property string modelData
            readonly property var stat: root.ctx.registry.stats[modelData]
            readonly property string url: stat.url?.(root.ctx.snap) ?? ""
            readonly property var value: stat.value(root.ctx.snap)
            width: root.width / root.columns
            height: col.height
            Column {
                id: col
                width: parent.width - 8
                spacing: 1
                PText {
                    theme: root.theme
                    text: tile.value === null || tile.value === undefined ? "–" : root.ctx.tr.number(tile.value)
                    font.pixelSize: 24; font.weight: Font.DemiBold
                    font.underline: hover.hovered && tile.url !== ""
                    color: hover.hovered && tile.url ? root.theme.accent : root.theme.ink
                }
                PText { theme: root.theme; width: parent.width; text: root.ctx.tr.t("stats." + tile.modelData); secondary: true; font.pixelSize: 11 }
            }
            HoverHandler { id: hover; cursorShape: tile.url ? Qt.PointingHandCursor : Qt.ArrowCursor }
            TapHandler { enabled: tile.url !== ""; onTapped: root.ctx.open(tile.url) }
        }
    }
}
