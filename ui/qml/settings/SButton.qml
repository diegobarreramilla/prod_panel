import QtQuick
import QtQuick.Controls.Basic
import ProdPanel

Button {
    id: button
    required property var ui
    property bool selected: false
    height: 32
    leftPadding: 14; rightPadding: 14
    opacity: enabled ? 1 : 0.35
    contentItem: PText {
        theme: button.ui.theme
        text: button.text
        horizontalAlignment: Text.AlignHCenter; verticalAlignment: Text.AlignVCenter
        font.weight: button.selected ? Font.DemiBold : Font.Normal
    }
    background: Rectangle {
        radius: 6
        color: button.selected ? button.ui.theme.alpha(button.ui.theme.accent, 0.28)
             : button.ui.theme.alpha(button.ui.theme.ink, button.hovered ? 0.14 : 0.09)
        border { width: button.visualFocus ? 2 : 0; color: button.ui.theme.accent }
    }
    HoverHandler { cursorShape: Qt.PointingHandCursor }
}
