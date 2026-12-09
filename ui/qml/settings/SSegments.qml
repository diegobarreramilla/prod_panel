import QtQuick
import ProdPanel

SRow {
    id: row
    required property string key
    property var options: [] // [{ value, text }]
    signal picked(var value)
    Repeater {
        model: row.options
        SButton {
            required property var modelData
            ui: row.ui
            text: modelData.text
            selected: row.ui.get(row.key) === modelData.value
            onClicked: { row.ui.set(row.key, modelData.value); row.picked(modelData.value) }
        }
    }
}
