import QtQuick
import QtQuick.Window
import ProdPanel

// A panel that rises from the bottom over a dimmed screen, above the
// keyboard. A tap outside, or Back, closes it. In landscape it keeps a
// readable width.
Item {
    id: sheet
    required property Theme theme
    property real safeBottom: 0
    property bool opened: false
    default property alias content: holder.data
    // Android gives the keyboard in physical pixels.
    readonly property real keyboard: Qt.inputMethod.visible
        ? Qt.inputMethod.keyboardRectangle.height / (Qt.platform.os === "android" ? Screen.devicePixelRatio : 1) : 0
    signal closed()

    function open() { opened = true }
    function close() {
        if (!opened) return
        opened = false
        Qt.inputMethod.hide()
        closed()
    }

    anchors.fill: parent
    visible: opened || slide.running

    Rectangle {
        anchors.fill: parent
        color: "black"
        opacity: sheet.opened ? 0.32 : 0
        Behavior on opacity { NumberAnimation { duration: 200 } }
        TapHandler { onTapped: sheet.close() }
    }

    Rectangle {
        id: body
        readonly property real room: sheet.height - sheet.keyboard - 48
        width: Math.min(sheet.width, 600)
        x: (sheet.width - width) / 2
        height: Math.min(holder.implicitHeight + 52 + (sheet.keyboard > 0 ? 0 : sheet.safeBottom), room)
        y: sheet.opened ? sheet.height - sheet.keyboard - height : sheet.height
        Behavior on y { NumberAnimation { id: slide; duration: 240; easing.type: Easing.OutCubic } }
        radius: sheet.theme.corner(22)
        antialiasing: radius > 0
        color: sheet.theme.surface

        MouseArea { anchors.fill: parent } // taps here stay here
        Rectangle { // square bottom corners
            anchors.bottom: parent.bottom
            width: parent.width; height: parent.radius
            color: parent.color
        }
        Rectangle { // the handle
            anchors.horizontalCenter: parent.horizontalCenter
            y: 10; width: 36; height: 4; radius: 2
            antialiasing: true
            color: sheet.theme.track
        }
        Flickable {
            id: scroller
            anchors { fill: parent; topMargin: 28; bottomMargin: 24 + (sheet.keyboard > 0 ? 0 : sheet.safeBottom) }
            contentHeight: holder.implicitHeight
            interactive: contentHeight > height
            boundsBehavior: Flickable.StopAtBounds
            clip: true
            Item {
                id: holder
                x: 22; width: scroller.width - 44
                implicitHeight: childrenRect.height
            }
        }
    }
}
