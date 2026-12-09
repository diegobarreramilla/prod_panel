import QtQuick
import ProdPanel

// Up to four figures.
Grid {
    id: root
    required property var ctx // the PanelView
    readonly property var ids: (ctx.panel.stats ?? []).filter(id => ctx.registry.stats[id]).slice(0, 4)
    columns: 2

    Repeater {
        model: root.ids
        Item {
            id: tile
            required property string modelData
            readonly property var stat: root.ctx.registry.stats[modelData]
            readonly property string url: stat.url?.(root.ctx.snap) ?? ""
            readonly property var value: stat.value(root.ctx.snap)
            width: root.width / 2; height: root.height / 2
            Column {
                anchors.verticalCenter: parent.verticalCenter
                width: parent.width - 4
                PText {
                    theme: root.ctx.theme; tabular: false
                    width: parent.width
                    fontSizeMode: Text.HorizontalFit; minimumPixelSize: 14
                    text: tile.value === null || tile.value === undefined ? "–" : root.ctx.tr.number(tile.value)
                    font.pixelSize: 26; font.weight: Font.DemiBold; font.letterSpacing: -0.5
                    color: hover.hovered && tile.url ? root.ctx.theme.accent : root.ctx.theme.ink
                }
                PText { theme: root.ctx.theme; width: parent.width; text: root.ctx.theme.title(root.ctx.tr.t("short." + tile.modelData)); secondary: true; font.pixelSize: 11 }
            }
            HoverHandler { id: hover; cursorShape: tile.url ? Qt.PointingHandCursor : Qt.ArrowCursor }
            TapHandler { enabled: tile.url !== ""; onTapped: root.ctx.open(tile.url) }
        }
    }
}
