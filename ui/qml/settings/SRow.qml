import QtQuick
import ProdPanel

// A labelled setting. Children go on the right.
Item {
    id: row
    required property var ui
    property string label
    default property alias control: holder.data
    width: parent?.width ?? 0
    height: Math.max(48, holder.height + 20)

    PText {
        theme: row.ui.theme
        anchors { left: parent.left; right: holder.left; rightMargin: 16; verticalCenter: parent.verticalCenter }
        text: row.label
    }
    Row {
        id: holder
        spacing: 8
        anchors { right: parent.right; verticalCenter: parent.verticalCenter }
    }
    Rectangle { anchors.bottom: parent.bottom; width: parent.width; height: 1; color: row.ui.theme.line }
}
