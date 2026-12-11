import QtQuick
import ProdPanel

// A choice among a few, sized for a finger: text, and optionally a swatch.
Rectangle {
    id: chip
    required property Theme theme
    property string text
    property bool selected: false
    property var swatch: [] // colors, drawn as overlapping dots
    property color tint: theme.ink
    signal picked()

    width: row.implicitWidth + 28; height: 36
    radius: theme.corner(18)
    antialiasing: radius > 0
    color: selected ? theme.alpha(theme.accent, 0.24) : theme.alpha(theme.ink, tap.pressed ? 0.14 : 0.07)
    Row {
        id: row
        anchors.centerIn: parent
        spacing: 8
        Row {
            visible: chip.swatch.length > 0
            anchors.verticalCenter: parent.verticalCenter
            spacing: -5
            Repeater {
                model: chip.swatch
                Rectangle {
                    required property color modelData
                    width: 14; height: 14; radius: chip.theme.square ? 2 : 7
                    antialiasing: true
                    color: modelData
                    border { width: 1; color: chip.theme.alpha(chip.theme.ink, 0.25) }
                }
            }
        }
        PText {
            theme: chip.theme; text: chip.text; tabular: false
            font.pixelSize: 14; font.weight: chip.selected ? Font.DemiBold : Font.Normal
            color: chip.tint
        }
    }
    Accessible.role: Accessible.RadioButton
    Accessible.checked: selected
    Accessible.name: text
    TapHandler { id: tap; onTapped: chip.picked() }
}
