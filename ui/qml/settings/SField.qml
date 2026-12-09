import QtQuick
import QtQuick.Controls.Basic
import ProdPanel

TextField {
    id: field
    required property var ui
    height: 32
    leftPadding: 10; rightPadding: 10
    verticalAlignment: Text.AlignVCenter
    color: ui.theme.ink
    placeholderTextColor: ui.theme.ink2
    selectionColor: ui.theme.accent
    font.family: ui.theme.family; font.pixelSize: 13
    background: Rectangle {
        radius: 6
        color: field.ui.theme.track
        border { width: field.activeFocus ? 2 : 0; color: field.acceptableInput ? field.ui.theme.accent : "#ff453a" }
    }
}
