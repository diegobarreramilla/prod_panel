import QtQuick
import ProdPanel

Column {
    id: page
    required property var ui
    // Restored by the "Restore defaults" button.
    readonly property var keys: ["panel.layout", "panel.width", "panel.scale", "panel.density", "panel.position", "panel.margin", "panel.screen"]
    readonly property var tr: ui.tr
    readonly property bool horizontal: ui.get("panel.layout") !== "vertical"
    SSegments {
        ui: page.ui; label: page.tr.t("set.layout"); key: "panel.layout"
        options: ["horizontal", "vertical"].map(v => ({ value: v, text: page.tr.t("layout." + v) }))
        onPicked: page.ui.set("panel.width", 0) // each shape has its own natural width
    }
    SSlider {
        ui: page.ui; label: page.tr.t("set.width"); key: "panel.width"
        from: page.horizontal ? 720 : 300; to: page.horizontal ? 1900 : 700; step: 10
        current: page.ui.get("panel.width") || (page.horizontal ? 1040 : 380)
        format: v => `${v} px`
    }
    SSlider { ui: page.ui; label: page.tr.t("set.scale"); key: "panel.scale"; from: 0.6; to: 2; step: 0.05; format: v => `${Math.round(v * 100)} %` }
    SSegments {
        ui: page.ui; label: page.tr.t("set.density"); key: "panel.density"
        options: ["compact", "normal", "roomy"].map(v => ({ value: v, text: page.tr.t("density." + v) }))
    }
    SPosition { ui: page.ui; label: page.tr.t("set.position") }
    SSlider { ui: page.ui; label: page.tr.t("set.margin"); key: "panel.margin"; to: 200; step: 2; format: v => `${v} px` }
    SCombo {
        ui: page.ui; label: page.tr.t("set.screen"); key: "panel.screen"
        options: [{ value: "", text: page.tr.t("screen.primary") }].concat(Application.screens.map(s => ({ value: s.name, text: s.name })))
    }
}
