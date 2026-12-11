import QtQuick

// Temporary screen for the phase 3 prototype: checks that the Go core loads
// inside the Qt app and syncs. MobileMain.qml replaces it.
Window {
    id: root
    visible: true
    color: "#1e1e2e"
    readonly property var snap: backend.snapshot
    readonly property int dp: Math.max(1, Screen.pixelDensity * 25.4 / 160)

    Column {
        anchors.fill: parent
        anchors.margins: 16 * root.dp
        anchors.topMargin: 48 * root.dp
        spacing: 12 * root.dp

        Text {
            color: "#cdd6f4"; font.pixelSize: 22 * root.dp; font.bold: true
            text: backend.startError ? "Error: " + backend.startError
                : root.snap.protocol ? "Núcleo Go cargado · protocolo " + root.snap.protocol : "Cargando…"
        }
        Text {
            objectName: "pcStatus"
            color: "#a6adc8"; font.pixelSize: 15 * root.dp; width: parent.width; wrapMode: Text.Wrap
            text: !root.snap.pc ? "Sin PC vinculado"
                : "PC: " + root.snap.pc.name + (root.snap.pc.syncing ? " · sincronizando" : "")
                  + (root.snap.pc.error_code ? " · " + root.snap.pc.error_code : "")
                  + (root.snap.pc.last_sync ? " · " + new Date(root.snap.pc.last_sync * 1000).toLocaleTimeString() : "")
        }
        Text {
            color: "#f38ba8"; font.pixelSize: 14 * root.dp; width: parent.width; wrapMode: Text.Wrap
            visible: !!root.snap.error; text: root.snap.error || ""
        }
        Rectangle {
            width: parent.width; height: 44 * root.dp; radius: 8 * root.dp; color: "#313244"; antialiasing: true
            TextInput {
                id: input
                anchors.fill: parent; anchors.margins: 10 * root.dp
                color: "#cdd6f4"; font.pixelSize: 16 * root.dp; clip: true
                verticalAlignment: TextInput.AlignVCenter
                onAccepted: {
                    if (text.startsWith("prodpanel://")) backend.pair(text)
                    else if (text.length) backend.task("add", { text: text, priority: 0, due: "" })
                    text = ""
                }
            }
            Text {
                anchors.fill: input; verticalAlignment: Text.AlignVCenter; visible: !input.text
                color: "#6c7086"; font.pixelSize: 16 * root.dp; text: "Nueva tarea o URI del QR"
            }
        }
        Repeater {
            model: root.snap.tasks || []
            delegate: Text {
                required property var modelData
                width: parent.width; elide: Text.ElideRight
                color: modelData.done ? "#6c7086" : "#cdd6f4"; font.pixelSize: 17 * root.dp
                font.strikeout: modelData.done > 0
                text: (modelData.done ? "● " : "○ ") + modelData.text
                MouseArea {
                    anchors.fill: parent
                    onClicked: backend.task(parent.modelData.done ? "undo" : "done", parent.modelData.id)
                }
            }
        }
    }
}
