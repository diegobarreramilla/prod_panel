import QtQuick

Rectangle {
    required property var ctx // the PanelView
    radius: ctx.radius
    antialiasing: radius > 0
    color: ctx.theme.background
    border { width: (ctx.panel.border ?? true) ? 1 : 0; color: ctx.theme.line }
}
