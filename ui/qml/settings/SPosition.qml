import QtQuick
import ProdPanel

SRow {
    id: row
    Grid {
        columns: 3
        spacing: 4
        Repeater {
            model: ["top-left", "top", "top-right", "left", "center", "right", "bottom-left", "bottom", "bottom-right"]
            SButton {
                required property string modelData
                ui: row.ui
                width: 44; height: 26
                text: ""
                Accessible.name: modelData
                selected: row.ui.get("panel.position") === modelData
                onClicked: row.ui.set("panel.position", modelData)
                Rectangle {
                    anchors.centerIn: parent
                    width: 14; height: 6; radius: 1
                    color: parent.selected ? row.ui.theme.accent : row.ui.theme.alpha(row.ui.theme.ink, 0.3)
                }
            }
        }
    }
}
