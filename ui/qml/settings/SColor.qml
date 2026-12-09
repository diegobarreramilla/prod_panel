import QtQuick
import ProdPanel

// A theme color: swatches, or any #rrggbb. Empty means the theme's own.
SRow {
    id: row
    required property string key
    property var swatches: []
    readonly property string value: row.ui.get(key) ?? ""

    Repeater {
        model: row.swatches
        Rectangle {
            required property string modelData
            width: 22; height: 22; radius: 11
            y: 5
            antialiasing: true
            color: modelData
            border { width: row.value.toLowerCase() === modelData ? 3 : 1; color: row.value.toLowerCase() === modelData ? row.ui.theme.ink : "#40808080" }
            HoverHandler { cursorShape: Qt.PointingHandCursor }
            TapHandler { onTapped: row.ui.set(row.key, modelData) }
        }
    }
    SField {
        ui: row.ui
        width: 110
        Accessible.name: row.label
        text: row.value
        placeholderText: row.ui.tr.t("common.theme_color")
        validator: RegularExpressionValidator { regularExpression: /^(#[0-9a-fA-F]{6})?$/ }
        onEditingFinished: if (text !== row.value) row.ui.set(row.key, text)
    }
    SButton {
        ui: row.ui
        width: 32; leftPadding: 0; rightPadding: 0
        text: "×"
        Accessible.name: row.ui.tr.t("common.theme_color")
        enabled: row.value !== ""
        onClicked: row.ui.set(row.key, "")
    }
}
