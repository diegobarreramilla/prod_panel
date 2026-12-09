import QtQuick
import QtQuick.Controls.Basic
import ProdPanel

SRow {
    id: row
    required property string key
    property real from: 0
    property real to: 1
    property real step: 1
    property var format: v => v
    property real current: row.ui.get(key) ?? from

    Slider {
        id: slider
        Accessible.name: row.label
        width: 200; height: 28
        from: row.from; to: row.to; stepSize: row.step; snapMode: Slider.SnapAlways
        onMoved: save.start()
        onPressedChanged: if (!pressed && save.running) { save.stop(); save.triggered() }
        Binding on value { when: !slider.pressed && !save.running; value: row.current; restoreMode: Binding.RestoreNone }
        Timer {
            id: save
            interval: 80
            // Steps such as 0.05 accumulate float noise.
            onTriggered: row.ui.set(row.key, Math.round(slider.value * 1000) / 1000)
        }
        background: Rectangle {
            y: (slider.height - height) / 2
            width: slider.width; height: 4; radius: 2
            color: row.ui.theme.alpha(row.ui.theme.ink, 0.16)
            Rectangle { width: slider.visualPosition * parent.width; height: 4; radius: 2; color: row.ui.theme.accent }
        }
        handle: Rectangle {
            x: slider.visualPosition * (slider.width - width); y: (slider.height - height) / 2
            width: 18; height: 18; radius: 9
            antialiasing: true
            color: "white"
            border { width: slider.visualFocus ? 2 : 1; color: slider.visualFocus ? row.ui.theme.accent : "#40000000" }
        }
    }
    PText {
        theme: row.ui.theme; secondary: true
        width: 72; height: 28
        horizontalAlignment: Text.AlignRight; verticalAlignment: Text.AlignVCenter
        text: row.format(slider.value)
    }
}
