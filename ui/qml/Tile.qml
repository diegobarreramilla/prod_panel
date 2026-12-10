import QtQuick

Rectangle {
    required property var ctx // the PanelView
    id: tile
    radius: ctx.radius
    antialiasing: radius > 0
    color: ctx.theme.background
    border {
        width: (ctx.panel.border ?? true) ? ctx.theme.frame : 0
        color: ctx.theme.preset.frame && hover.hovered ? ctx.theme.accent : ctx.theme.frameColor
    }
    HoverHandler { id: hover }
}
