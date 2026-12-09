import QtQuick
import QtQuick.Controls.Basic
import ProdPanel

SRow {
    id: row
    required property string key
    property var options: [] // [{ value, text }]
    ComboBox {
        id: box
        Accessible.name: row.label
        width: 220; height: 32
        model: row.options
        textRole: "text"; valueRole: "value"
        // A value typed by hand may not be listed: show it as it is.
        readonly property var value: row.ui.get(row.key)
        currentIndex: row.options.findIndex(o => o.value === value)
        displayText: currentIndex >= 0 ? row.options[currentIndex].text : (value ?? "")
        onActivated: i => {
            row.ui.set(row.key, row.options[i].value)
            currentIndex = Qt.binding(() => row.options.findIndex(o => o.value === box.value))
        }
        font.family: row.ui.theme.family; font.pixelSize: 13
        background: Rectangle { radius: 6; color: row.ui.theme.track; border { width: box.visualFocus ? 2 : 0; color: row.ui.theme.accent } }
        contentItem: PText {
            theme: row.ui.theme
            leftPadding: 12; rightPadding: 24
            verticalAlignment: Text.AlignVCenter
            text: box.displayText
        }
        indicator: PText { theme: row.ui.theme; secondary: true; text: "▾"; x: box.width - 22; y: (box.height - height) / 2 }
        delegate: ItemDelegate {
            id: item
            required property var modelData
            required property int index
            width: ListView.view.width; height: 32
            highlighted: box.highlightedIndex === index
            contentItem: PText { theme: row.ui.theme; text: item.modelData.text; verticalAlignment: Text.AlignVCenter }
            background: Rectangle { radius: 4; color: item.highlighted ? row.ui.theme.alpha(row.ui.theme.accent, 0.25) : "transparent" }
        }
        popup: Popup {
            y: box.height + 4
            width: box.width
            height: Math.min(contentItem.implicitHeight + 8, 300)
            padding: 4
            contentItem: ListView {
                clip: true
                implicitHeight: contentHeight
                model: box.popup.visible ? box.delegateModel : null
                currentIndex: box.highlightedIndex
                ScrollIndicator.vertical: ScrollIndicator {}
            }
            background: Rectangle { radius: 8; color: row.ui.theme.surface; border { width: 1; color: row.ui.theme.alpha(row.ui.theme.ink, 0.2) } }
        }
    }
}
