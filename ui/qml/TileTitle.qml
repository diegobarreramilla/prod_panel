import QtQuick

// First line of a wide tile. The right side is empty until something is
// pointed at, and then explains it.
Item {
    id: root
    required property var ctx // the PanelView
    property string text
    property string url
    property string detail
    width: parent?.width ?? 0
    height: 18
    Link {
        id: label
        ctx: root.ctx
        anchors.verticalCenter: parent.verticalCenter
        text: root.ctx.theme.title(root.text); url: root.url
        // A long name leaves room for the detail.
        width: Math.min(implicitWidth, root.detail === "" ? root.width : root.width * 0.55)
        secondary: true
        font.pixelSize: 12; font.weight: Font.DemiBold
    }
    PText {
        theme: root.ctx.theme; secondary: true; font.pixelSize: 11
        anchors { left: label.right; leftMargin: 16; right: parent.right; verticalCenter: parent.verticalCenter }
        horizontalAlignment: Text.AlignRight
        text: root.detail
    }
}
