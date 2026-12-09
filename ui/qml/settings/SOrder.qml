import QtQuick
import QtQuick.Controls.Basic
import ProdPanel

// Chooses which ids are on, and in what order.
Column {
    id: list
    required property var ui
    required property string key
    property string label
    property string prefix // of the texts
    property var all: []
    property int max: all.length // how many may be on
    readonly property var active: (ui.get(key) ?? []).filter(id => all.includes(id))
    readonly property string rows: JSON.stringify(active.concat(all.filter(id => !active.includes(id))))
    width: parent?.width ?? 0

    function move(id, by) {
        const a = active.slice(), i = a.indexOf(id)
        a.splice(i, 1)
        a.splice(i + by, 0, id)
        ui.set(key, a)
    }

    PText { theme: list.ui.theme; text: list.max < list.all.length ? `${list.label}  ${list.active.length}/${list.max}` : list.label; font.weight: Font.DemiBold; topPadding: 18; bottomPadding: 6 }
    Repeater {
        model: JSON.parse(list.rows)
        SRow {
            id: row
            required property string modelData
            readonly property int at: list.active.indexOf(modelData)
            ui: list.ui
            label: list.ui.tr.t(list.prefix + modelData)
            SButton {
                ui: list.ui; width: 32; leftPadding: 0; rightPadding: 0
                text: "↑"; Accessible.name: list.ui.tr.t("common.move_up")
                enabled: row.at > 0
                onClicked: list.move(row.modelData, -1)
            }
            SButton {
                ui: list.ui; width: 32; leftPadding: 0; rightPadding: 0
                text: "↓"; Accessible.name: list.ui.tr.t("common.move_down")
                enabled: row.at >= 0 && row.at < list.active.length - 1
                onClicked: list.move(row.modelData, 1)
            }
            SButton {
                ui: list.ui; width: 32; leftPadding: 0; rightPadding: 0
                Accessible.name: row.label
                selected: row.at >= 0
                enabled: selected || list.active.length < list.max
                text: selected ? "✓" : ""
                onClicked: list.ui.set(list.key, selected ? list.active.filter(x => x !== row.modelData) : list.active.concat(row.modelData))
            }
        }
    }
}
