import QtQuick
import QtQuick.Controls.Basic
import ProdPanel

SRow {
    id: row
    required property string key
    property bool current: ui.get(key) === true
    signal picked(bool on)
    onPicked: on => { if (key !== "") ui.set(key, on) }
    Switch {
        id: sw
        Accessible.name: row.label
        checked: row.current
        // Keep following the configuration instead of the click.
        onToggled: { row.picked(checked); checked = Qt.binding(() => row.current) }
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
