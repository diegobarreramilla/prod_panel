import QtQuick
import QtQuick.Controls.Basic
import ProdPanel

SRow {
    id: row
    required property string key
    Switch {
        id: sw
        Accessible.name: row.label
        checked: row.ui.get(row.key) === true
        // Keep following the configuration instead of the click.
        onToggled: { row.ui.set(row.key, checked); checked = Qt.binding(() => row.ui.get(row.key) === true) }
        implicitWidth: 40; implicitHeight: 24
        padding: 0
        contentItem: Item {}
        indicator: Rectangle {
            implicitWidth: 40; implicitHeight: 24; radius: 12
            color: sw.checked ? row.ui.theme.accent : row.ui.theme.alpha(row.ui.theme.ink, 0.2)
            border { width: sw.visualFocus ? 2 : 0; color: row.ui.theme.ink }
            Rectangle {
                x: sw.checked ? 18 : 2; y: 2; width: 20; height: 20; radius: 10
                color: "white"
            }
        }
    }
}
