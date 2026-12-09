import QtQuick

// A line of a wide tile: icon, text and, while pointed at, optional shortcuts.
Item {
    id: row
    required property var ctx // the PanelView
    property string text
    property string url
    property alias icon: holder.data
    property var shortcuts: [] // [[text, url]]
    readonly property alias hovered: hover.hovered
    width: parent?.width ?? 0
    height: 36

    Item { id: holder; width: 20; height: 20; anchors.verticalCenter: parent.verticalCenter }
    Item { // everything between the icon and the shortcuts opens the link
        id: target
        anchors { left: holder.right; right: extra.visible ? extra.left : parent.right; rightMargin: extra.visible ? 12 : 0 }
        height: parent.height
        PText {
            theme: row.ctx.theme
            anchors { left: parent.left; leftMargin: 12; right: parent.right; verticalCenter: parent.verticalCenter }
            text: row.text
            tabular: false
            font.weight: Font.Medium
            color: row.url !== "" && over.hovered ? theme.accent : theme.ink
            Accessible.role: Accessible.Link
            Accessible.name: text
        }
        HoverHandler { id: over; cursorShape: row.url !== "" ? Qt.PointingHandCursor : Qt.ArrowCursor }
        TapHandler { enabled: row.url !== ""; onTapped: row.ctx.open(row.url) }
    }
    Row {
        id: extra
        visible: hover.hovered && row.shortcuts.length > 0
        spacing: 12
        anchors { right: parent.right; verticalCenter: parent.verticalCenter }
        Repeater {
            model: row.shortcuts
            Link {
                required property var modelData
                ctx: row.ctx; secondary: true; font.pixelSize: 12
                text: modelData[0]; url: modelData[1]
            }
        }
    }
    HoverHandler { id: hover }
}
