import QtQuick

// State of a pull request's checks: a shape as well as a color.
Rectangle {
    id: icon
    required property var theme
    required property string ci // success, failure, pending or ""
    readonly property color tint: ({ success: "#2da44e", failure: "#e5484d", pending: "#d29922" })[ci] ?? theme.alpha(theme.ink, 0.35)
    readonly property bool solid: ci === "success" || ci === "failure"
    width: 20; height: 20; radius: theme.corner(10)
    antialiasing: true
    color: solid ? tint : "transparent"
    border { width: solid ? 0 : 2; color: tint }
    PText {
        theme: icon.theme
        anchors.centerIn: parent
        visible: icon.ci === "success"
        text: "✓"
        color: "white"
        font.pixelSize: 11; font.weight: Font.Bold
    }
    Repeater { // drawn: not every font has a cross (Android's have none)
        model: icon.ci === "failure" ? [45, -45] : []
        Rectangle {
            required property int modelData
            anchors.centerIn: parent
            width: 7.5; height: 1.6; radius: 0.8
            rotation: modelData
            antialiasing: true
            color: "white"
        }
    }
    Rectangle { anchors.centerIn: parent; visible: icon.ci === "pending"; width: 6; height: 6; radius: 3; antialiasing: true; color: icon.tint }
}
